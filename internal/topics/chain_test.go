package topics

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// Tests of several fallbacks for one version and of the credit of the NVI
// (docs/topics/plan.md §14.4.3, U-SVC-23…U-SVC-26).

// spanishSource is an API Biblia en español source around p that only serves
// nvi, without the per-topic cache, as app.NewTopicsService wires it.
func spanishSource(p VerseProvider, timeout time.Duration) Source {
	return Source{Name: provider.NameSpanishBible, Provider: p, Timeout: timeout, Supports: nviOnly}
}

// answerFunc is the answer of a refStub.
type answerFunc func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error)

// failingIn serves every reference with text prefixed by prefix, except those
// of one book, which fail as fail says.
func failingIn(slug, prefix string, fail answerFunc) *refStub {
	return &refStub{answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		if book.Slug == slug {
			return fail(ctx, book, chapter, from, to)
		}
		return (&refStub{prefix: prefix}).Passage(ctx, bible.NVI, book, chapter, from, to)
	}}
}

// checkAllFrom checks that every verse of res comes from the provider name,
// whose texts start with prefix.
func checkAllFrom(t *testing.T, what string, res Result, name, prefix string, verses int) {
	t.Helper()
	if res.Provider != name || len(res.Verses) != verses {
		t.Errorf("%s: provider %q, %d verses; want %q and %d", what, res.Provider, len(res.Verses), name, verses)
	}
	for _, v := range res.Verses {
		if !strings.HasPrefix(v.Text, prefix+" ") {
			t.Errorf("%s: %+v does not come from %s", what, v, name)
		}
	}
}

// U-SVC-23: every fallback that serves the version is tried, in order, until
// one answers, and the answer comes whole from that one.
func TestFallbackChain(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	soul := refsOf(t, "soul")
	build := func(b *refStub, bTimeout time.Duration) (svc *Service, a, c *refStub) {
		a, c = &refStub{prefix: "A"}, &refStub{prefix: "C"}
		return NewService(cat, failingPrimary(), fallbackSource(a, time.Second), youVersionSource(b, bTimeout), spanishSource(c, time.Second)), a, c
	}

	b := &refStub{prefix: "B"}
	svc, a, c := build(b, time.Second)
	res, err := svc.Verses(context.Background(), "soul", bible.NVI)
	if err != nil {
		t.Fatalf("healthy B: %v", err)
	}
	checkAllFrom(t, "healthy B", res, provider.NameYouVersion, "B", 5)
	if len(a.calls()) != 0 || !reflect.DeepEqual(b.calls(), soul) || len(c.calls()) != 0 {
		t.Errorf("healthy B: calls A %v, B %v, C %v; want only B", a.calls(), b.calls(), c.calls())
	}

	for name, tc := range map[string]struct {
		fail    answerFunc
		timeout time.Duration
	}{
		"403":             {failWith(provider.KindUpstreamStatus, 403), time.Second},
		"invalid_payload": {failWith(provider.KindInvalidPayload, 0), time.Second},
		"network":         {failWith(provider.KindNetwork, 0), time.Second},
		"timeout":         {blockUntilDone, 50 * time.Millisecond},
	} {
		svc, a, c := build(failingIn("salmos", "B", tc.fail), tc.timeout)
		res, err := watchVerses(t, svc, "soul", bible.NVI)
		if err != nil {
			t.Errorf("B fails with %s: %v", name, err)
			continue
		}
		checkAllFrom(t, "B fails with "+name, res, provider.NameSpanishBible, "C", 5)
		if len(a.calls()) != 0 || !reflect.DeepEqual(c.calls(), soul) {
			t.Errorf("B fails with %s: calls A %v, C %v; want none and the whole topic", name, a.calls(), c.calls())
		}
	}

	b = &refStub{prefix: "B"}
	svc, a, c = build(b, time.Second)
	res, err = svc.Verses(context.Background(), "soul", bible.RV1960)
	if err != nil {
		t.Fatalf("rv1960: %v", err)
	}
	checkAllFrom(t, "rv1960", res, provider.NameBolls, "A", 5)
	if len(b.calls()) != 0 || len(c.calls()) != 0 {
		t.Errorf("rv1960: calls B %v, C %v; want none", b.calls(), c.calls())
	}
}

// Beyond the plan: with CacheTTL, what one fallback served is never served
// again under the name of another one of the same version.
func TestFallbackChainCache(t *testing.T) {
	t.Parallel()
	b, c := &refStub{answer: failWith(provider.KindNetwork, 0)}, &refStub{prefix: "C"}
	first, second := youVersionSource(b, time.Second), spanishSource(c, time.Second)
	first.CacheTTL, second.CacheTTL = time.Hour, time.Hour
	svc := NewService(mustCatalog(t), failingPrimary(), first, second)
	for i := 1; i <= 2; i++ {
		res, err := svc.Verses(context.Background(), "soul", bible.NVI)
		if err != nil {
			t.Fatalf("request %d: %v", i, err)
		}
		checkAllFrom(t, fmt.Sprintf("request %d", i), res, provider.NameSpanishBible, "C", 5)
	}
	if n, want := len(c.calls()), len(refsOf(t, "soul")); n != want {
		t.Errorf("C: %d calls, want %d: the second request is a hit", n, want)
	}
}

// U-SVC-24: if all of them fail, the error is the primary's and
// details.fallback describes the last one tried; the log has a line for each.
// Not parallel: it captures the default logger.
func TestFallbackChainAllFail(t *testing.T) {
	buf := captureLog(t)
	status := func(status int) *refStub { return &refStub{answer: failWith(provider.KindUpstreamStatus, status)} }
	svc := NewService(mustCatalog(t), failingPrimary(), fallbackSource(&refStub{prefix: "A"}, time.Second),
		youVersionSource(status(403), time.Second), spanishSource(status(503), time.Second))
	_, err := svc.Verses(context.Background(), "soul", bible.NVI)
	e := asAPIErr(t, err)
	want := map[string]any{"reason": "invalid_payload",
		"fallback": map[string]any{"provider": "spanish-bible-api", "reason": "upstream_status", "upstreamStatus": 503}}
	if e.Status != 502 || e.Code != "PROVIDER_ERROR" || !reflect.DeepEqual(e.Details, want) {
		t.Errorf("got %+v, want %v", e, want)
	}

	var lines []string
	for _, line := range strings.Split(strings.TrimSpace(buf.String()), "\n") {
		if strings.Contains(line, "provider fallback") {
			lines = append(lines, line)
		}
	}
	if len(lines) != 2 {
		t.Fatalf("%d lines about fallbacks, want 2:\n%s", len(lines), buf.String())
	}
	for i, w := range [][]string{
		{`msg="provider fallback failed"`, "provider=bible-api kind=invalid_payload", "fallback=youversion fallbackKind=upstream_status", "upstream status 403"},
		{`msg="provider fallback failed"`, "provider=bible-api kind=invalid_payload", "fallback=spanish-bible-api fallbackKind=upstream_status", "upstream status 503"},
	} {
		for _, s := range w {
			if !strings.Contains(lines[i], s) {
				t.Errorf("line %d lacks %s: %s", i+1, s, lines[i])
			}
		}
	}
}

// U-SVC-25: the second fallback has a deadline of its own, counted from its
// own attempt (like U-SVC-12); if the client leaves during the first one, the
// second is not asked.
func TestFallbackChainDeadlinesAndCancellation(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	var (
		mu         sync.Mutex
		bLatest    time.Time // the latest deadline that B saw
		cLeft      []time.Duration
		cDeadlines []time.Time
		noDeadline bool
	)
	b := &refStub{answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		d, ok := ctx.Deadline()
		mu.Lock()
		noDeadline = noDeadline || !ok
		if d.After(bLatest) {
			bLatest = d
		}
		mu.Unlock()
		return blockUntilDone(ctx, book, chapter, from, to)
	}}
	c := &refStub{answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		d, ok := ctx.Deadline()
		mu.Lock()
		noDeadline = noDeadline || !ok
		cDeadlines, cLeft = append(cDeadlines, d), append(cLeft, time.Until(d))
		mu.Unlock()
		return placeholder(bible.NVI, book.Slug, chapter, from, to), nil
	}}
	res, err := watchVerses(t, NewService(cat, failingPrimary(), youVersionSource(b, 50*time.Millisecond), spanishSource(c, 5*time.Second)), "soul", bible.NVI)
	if err != nil || res.Provider != provider.NameSpanishBible || len(res.Verses) != 5 {
		t.Fatalf("provider %q, %d verses, %v", res.Provider, len(res.Verses), err)
	}
	mu.Lock()
	if noDeadline || bLatest.IsZero() || len(cDeadlines) == 0 {
		t.Fatalf("a call had no deadline, or there was none: B %v, C %v", bLatest, cDeadlines)
	}
	for i, d := range cDeadlines {
		if gap := d.Sub(bLatest); gap < 5*time.Second {
			t.Errorf("the deadline of C is only %v after the one of B: it is not a new one of 5s", gap)
		}
		if cLeft[i] > 5*time.Second {
			t.Errorf("C had %v left, more than its 5s", cLeft[i])
		}
	}
	mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	leaving := &refStub{answer: func(c context.Context, _ bible.Book, _, _, _ int) ([]provider.Verse, error) {
		cancel() // the client goes away while B is being asked
		<-c.Done()
		return nil, &provider.Error{Kind: provider.KindNetwork, Err: c.Err()}
	}}
	unused := &refStub{prefix: "C"}
	_, err = NewService(cat, failingPrimary(), youVersionSource(leaving, 5*time.Second), spanishSource(unused, 5*time.Second)).Verses(ctx, "soul", bible.NVI)
	e := asAPIErr(t, err)
	want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "youversion", "reason": "network"}}
	if e.Status != 502 || !reflect.DeepEqual(e.Details, want) {
		t.Errorf("cancelled during B: %d %v; want %v", e.Status, e.Details, want)
	}
	if n := len(unused.calls()); n != 0 {
		t.Errorf("C got %d calls after the client left", n)
	}
}

// U-SVC-26: the credit of the NVI goes in every nvi result, whoever serves it,
// and in no rv1960 one (D36). Only an Attributor has its own.
func TestCredit(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	healthy := func() Source { return primary(&refStub{prefix: "P"}, time.Second) }
	plain := func() *refStub { return &refStub{prefix: "F"} }
	rvCached := fallbackSource(&batchStub{}, time.Second)
	rvCached.CacheTTL = time.Hour
	credit := bible.NVI.Credit()
	if credit == "" {
		t.Fatal("no credit for nvi")
	}
	for _, tc := range []struct {
		name     string
		svc      *Service
		version  bible.Version
		provider string
		want     string
		requests int
	}{
		{"nvi, healthy primary", NewService(cat, healthy()), bible.NVI, provider.NameBibleAPI, credit, 1},
		{"nvi, fallback without an Attributor", NewService(cat, failingPrimary(), spanishSource(plain(), time.Second)), bible.NVI, provider.NameSpanishBible, credit, 1},
		{"nvi, an Attributor", NewService(cat, failingPrimary(), youVersionSource(&attribStub{attribution: attributionOK}, time.Second), spanishSource(plain(), time.Second)),
			bible.NVI, provider.NameYouVersion, "[NVI] Atribución A", 1},
		{"rv1960, healthy primary", NewService(cat, healthy()), bible.RV1960, provider.NameBibleAPI, "", 1},
		{"rv1960, fallback", NewService(cat, failingPrimary(), fallbackSource(plain(), time.Second)), bible.RV1960, provider.NameBolls, "", 1},
		{"rv1960, fallback and then its cache", NewService(cat, failingPrimary(), rvCached), bible.RV1960, provider.NameBolls, "", 2},
	} {
		for i := 1; i <= tc.requests; i++ {
			res, err := tc.svc.Verses(context.Background(), "soul", tc.version)
			if err != nil || res.Provider != tc.provider || res.Attribution != tc.want {
				t.Errorf("%s, request %d: provider %q, attribution %q, %v; want %q and %q", tc.name, i, res.Provider, res.Attribution, err, tc.provider, tc.want)
			}
		}
	}
	if batches, _ := rvCached.Provider.(*batchStub).counts(); batches != 1 {
		t.Errorf("the cached rv1960 fallback got %d calls, want 1", batches)
	}
}
