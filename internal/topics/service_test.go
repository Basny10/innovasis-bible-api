package topics

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"reflect"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type providerFunc func(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)

func (f providerFunc) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	return f(ctx, v, book, chapter, from, to)
}

func placeholder(v bible.Version, slug string, chapter, from, to int) []provider.Verse {
	var out []provider.Verse
	for n := from; n <= to; n++ {
		out = append(out, provider.Verse{Number: n, Text: fmt.Sprintf("[%s] %s %d:%d", v, slug, chapter, n)})
	}
	return out
}

func mustCatalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func asAPIErr(t *testing.T, err error) *apierr.Error {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *apierr.Error, got %T %v", err, err)
	}
	return e
}

// primary is a Bible API source around p.
func primary(p VerseProvider, timeout time.Duration) Source {
	return Source{Name: provider.NameBibleAPI, Provider: p, Timeout: timeout}
}

// rv1960Only is the Supports function of the bolls.life client.
func rv1960Only(v bible.Version) bool { return v == bible.RV1960 }

// fallbackSource is a bolls.life source around p that only serves rv1960.
func fallbackSource(p VerseProvider, timeout time.Duration) *Source {
	return &Source{Name: provider.NameBolls, Provider: p, Timeout: timeout, Supports: rv1960Only}
}

// newPrimaryOnly is the service without fallback (FALLBACK_ENABLED=false).
func newPrimaryOnly(t *testing.T, p VerseProvider, timeout time.Duration) *Service {
	t.Helper()
	return NewService(mustCatalog(t), primary(p, timeout), nil)
}

// refStub is a provider that records every reference it is asked for and
// answers with answer (placeholder text prefixed by prefix when answer is nil).
type refStub struct {
	prefix string
	answer func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
	mu     sync.Mutex
	refs   []string
}

func (s *refStub) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	s.mu.Lock()
	s.refs = append(s.refs, fmt.Sprintf("%s %d:%d-%d", book.Slug, chapter, from, to))
	s.mu.Unlock()
	if s.answer != nil {
		return s.answer(ctx, book, chapter, from, to)
	}
	var out []provider.Verse
	for n := from; n <= to; n++ {
		out = append(out, provider.Verse{Number: n, Text: fmt.Sprintf("%s %s %d:%d", s.prefix, book.Slug, chapter, n)})
	}
	return out, nil
}

func (s *refStub) calls() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := append([]string(nil), s.refs...)
	sort.Strings(out)
	return out
}

// refsOf lists the references of a topic like refStub records them.
func refsOf(t *testing.T, id string) []string {
	t.Helper()
	topic, ok := mustCatalog(t).Get(id)
	if !ok {
		t.Fatalf("unknown topic %s", id)
	}
	var out []string
	for _, r := range topic.References {
		out = append(out, fmt.Sprintf("%s %d:%d-%d", r.Book.Slug, r.Chapter, r.From, r.To))
	}
	sort.Strings(out)
	return out
}

func failWith(kind provider.Kind, status int) func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error) {
	return func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, &provider.Error{Kind: kind, UpstreamStatus: status}
	}
}

// blockUntilDone is a provider that hangs until its context ends.
func blockUntilDone(ctx context.Context, _ bible.Book, _, _, _ int) ([]provider.Verse, error) {
	<-ctx.Done()
	return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
}

// watchdogLimit ends a test whose call would hang if the code under test were
// wrong (R3 of docs/topics/plan.md §11.2). It is longer than the 5 s attempt
// deadlines that some tests use on purpose, so that when such a deadline is
// what fails, it is the failure reported.
const watchdogLimit = 10 * time.Second

// watchVerses runs s.Verses(context.Background(), id, v) under the watchdog.
func watchVerses(t *testing.T, s *Service, id string, v bible.Version) (Result, error) {
	t.Helper()
	type outcome struct {
		res Result
		err error
	}
	done := make(chan outcome, 1)
	go func() {
		res, err := s.Verses(context.Background(), id, v)
		done <- outcome{res, err}
	}()
	select {
	case o := <-done:
		return o.res, o.err
	case <-time.After(watchdogLimit):
		t.Fatalf("Verses(%q, %s) still running after %v", id, v, watchdogLimit)
		return Result{}, nil
	}
}

// U-SVC-1: references answered in reverse order still come back in catalog
// order. Each reference answers only after the next one has answered, so the
// reverse order comes from synchronization, not from delays (R1).
func TestVersesOrderAndFlatten(t *testing.T) {
	t.Parallel()
	c := mustCatalog(t)
	topic, _ := c.Get("holy-supper")
	key := func(slug string, ch int) string { return fmt.Sprintf("%s/%d", slug, ch) }
	answered := map[string]chan struct{}{}
	for _, r := range topic.References {
		answered[key(r.Book.Slug, r.Chapter)] = make(chan struct{})
	}
	waitFor := map[string]chan struct{}{} // the reference each one waits for
	for i, r := range topic.References[:len(topic.References)-1] {
		next := topic.References[i+1]
		waitFor[key(r.Book.Slug, r.Chapter)] = answered[key(next.Book.Slug, next.Chapter)]
	}
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		k := key(book.Slug, ch)
		if next, ok := waitFor[k]; ok {
			select {
			case <-next:
			case <-ctx.Done():
				return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
			}
		}
		defer close(answered[k])
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	res, err := watchVerses(t, NewService(c, primary(p, 5*time.Second), nil), "holy-supper", bible.NVI)
	if err != nil {
		t.Fatal(err)
	}
	verses := res.Verses
	if res.Topic.ID != "holy-supper" || len(verses) != 11 || res.Provider != provider.NameBibleAPI {
		t.Fatalf("topic %s, %d verses, provider %q", res.Topic.ID, len(verses), res.Provider)
	}
	want := []struct {
		book       string
		ch, verse  int
		textPrefix string
	}{
		{"1 Corintios", 11, 23, "[nvi] 1-corintios 11:23"},
		{"1 Corintios", 11, 24, ""}, {"1 Corintios", 11, 25, ""}, {"1 Corintios", 11, 26, ""},
		{"Lucas", 22, 19, ""}, {"Lucas", 22, 20, ""},
		{"Mateo", 26, 26, ""}, {"Mateo", 26, 27, ""}, {"Mateo", 26, 28, ""},
		{"1 Corintios", 10, 16, ""}, {"1 Corintios", 10, 17, "[nvi] 1-corintios 10:17"},
	}
	for i, w := range want {
		v := verses[i]
		if v.Book != w.book || v.Chapter != w.ch || v.Verse != w.verse || v.Version != bible.NVI {
			t.Errorf("verse %d = %+v, want %s %d:%d", i, v, w.book, w.ch, w.verse)
		}
		if w.textPrefix != "" && v.Text != w.textPrefix {
			t.Errorf("verse %d text = %q", i, v.Text)
		}
	}
}

// U-SVC-2: one failing reference fails the whole request, no partial list.
func TestVersesAllOrNothing(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		if book.Slug == "lucas" {
			return nil, &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 500, Ref: book.Slug}
		}
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	res, err := newPrimaryOnly(t, p, time.Second).Verses(context.Background(), "holy-supper", bible.RV1960)
	if res.Verses != nil {
		t.Errorf("expected no verses, got %d", len(res.Verses))
	}
	e := asAPIErr(t, err)
	if e.Status != 502 || e.Code != apierr.CodeProviderError || e.Details["reason"] != "upstream_status" || e.Details["upstreamStatus"] != 500 {
		t.Errorf("unexpected error %+v", e)
	}
}

func TestVersesErrorKinds(t *testing.T) {
	t.Parallel()
	for _, kind := range []provider.Kind{provider.KindInvalidPayload, provider.KindNetwork} {
		p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
			return nil, &provider.Error{Kind: kind}
		})
		_, err := newPrimaryOnly(t, p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
		e := asAPIErr(t, err)
		if e.Status != 502 || e.Details["reason"] != string(kind) {
			t.Errorf("%s: %+v", kind, e)
		}
		if _, ok := e.Details["upstreamStatus"]; ok {
			t.Errorf("%s: upstreamStatus must be omitted", kind)
		}
	}
	p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, &provider.Error{Kind: provider.KindTimeout}
	})
	_, err := newPrimaryOnly(t, p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 504 || e.Details["timeout"] != "1s" {
		t.Errorf("timeout kind: %+v", e)
	}
}

// U-SVC-3: references are fetched concurrently. Each call waits, with its
// context, until all of them have started (R1): called one after another, the
// first call would wait alone until the 5 s attempt deadline and the request
// would end in a 504, so the check does not depend on the clock.
func TestVersesConcurrent(t *testing.T) {
	t.Parallel()
	refs := len(refsOf(t, "soul"))
	var started atomic.Int32
	all := make(chan struct{})
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		if int(started.Add(1)) == refs {
			close(all)
		}
		select {
		case <-all:
			return placeholder(v, book.Slug, ch, from, to), nil
		case <-ctx.Done():
			return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
		}
	})
	res, err := watchVerses(t, newPrimaryOnly(t, p, 5*time.Second), "soul", bible.RV1960)
	if err != nil || len(res.Verses) != 5 {
		t.Fatalf("%v, %d verses: the %d references were not fetched at the same time", err, len(res.Verses), refs)
	}
}

// U-SVC-4: the first failure cancels the remaining calls. The failing call
// (genesis 2:7) waits until the other ones have started; they block until
// their context ends and record why (R1): context.Canceled means the first
// failure cancelled them, context.DeadlineExceeded would mean they only
// stopped at the 5 s attempt deadline.
func TestVersesFirstFailureCancels(t *testing.T) {
	t.Parallel()
	others := len(refsOf(t, "soul")) - 1
	var (
		started atomic.Int32
		mu      sync.Mutex
		causes  []error
	)
	allStarted := make(chan struct{})
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		if book.Slug == "genesis" {
			select {
			case <-allStarted:
			case <-ctx.Done():
			}
			return nil, &provider.Error{Kind: provider.KindNetwork}
		}
		if int(started.Add(1)) == others {
			close(allStarted)
		}
		<-ctx.Done()
		mu.Lock()
		causes = append(causes, ctx.Err())
		mu.Unlock()
		return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
	})
	_, err := watchVerses(t, newPrimaryOnly(t, p, 5*time.Second), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "network" {
		t.Errorf("unexpected error %+v", e)
	}
	mu.Lock()
	defer mu.Unlock()
	if len(causes) != others {
		t.Fatalf("%d of the %d other calls ended", len(causes), others)
	}
	for _, c := range causes {
		if !errors.Is(c, context.Canceled) {
			t.Errorf("a call ended with %v, want context.Canceled by the first failure", c)
		}
	}
}

// U-SVC-5: a provider that blocks until ctx.Done() yields 504 with
// details.timeout. The clock only shows that the 50 ms deadline, and nothing
// longer, ended the wait (R2); the watchdog ends the test if it is ignored.
func TestVersesTimeout(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		<-ctx.Done()
		// a provider that misclassifies the deadline must still produce a 504
		return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
	})
	start := time.Now()
	_, err := watchVerses(t, newPrimaryOnly(t, p, 50*time.Millisecond), "baptism", bible.NVI)
	el := time.Since(start)
	e := asAPIErr(t, err)
	if e.Status != 504 || e.Code != apierr.CodeProviderTimeout || e.Details["timeout"] != "50ms" {
		t.Errorf("unexpected error %+v", e)
	}
	if el < 50*time.Millisecond || el >= 2*time.Second {
		t.Errorf("took %v, want at least the 50ms deadline and less than 2s", el)
	}
}

func TestVersesUnknownTopic(t *testing.T) {
	t.Parallel()
	prim, fb := &refStub{prefix: "P"}, &refStub{prefix: "F"}
	_, err := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second)).
		Verses(context.Background(), "love", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 404 || e.Code != apierr.CodeTopicNotFound {
		t.Errorf("unexpected %+v", e)
	}
	if len(prim.calls()) != 0 || len(fb.calls()) != 0 {
		t.Error("no provider may be called")
	}
}

func TestVersesNonProviderErrorIsNetwork(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, errors.New("boom")
	})
	_, err := newPrimaryOnly(t, p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "network" {
		t.Errorf("unexpected %+v", e)
	}
}

// U-SVC-6: a healthy primary is used and the fallback is never called.
func TestFallbackNotUsedWhenPrimaryWorks(t *testing.T) {
	t.Parallel()
	prim, fb := &refStub{prefix: "P"}, &refStub{prefix: "F"}
	svc := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second))
	for _, id := range []string{"soul", "holy-supper"} {
		res, err := svc.Verses(context.Background(), id, bible.RV1960)
		if err != nil || res.Provider != provider.NameBibleAPI {
			t.Fatalf("%s: provider %q, %v", id, res.Provider, err)
		}
		for _, v := range res.Verses {
			if !strings.HasPrefix(v.Text, "P ") {
				t.Errorf("%s: verse from the wrong provider: %+v", id, v)
			}
		}
	}
	if n := len(fb.calls()); n != 0 {
		t.Errorf("fallback called %d times", n)
	}
}

// U-SVC-7: every kind of primary failure triggers the fallback, which is
// asked for every reference of the topic.
func TestFallbackTrigger(t *testing.T) {
	t.Parallel()
	kinds := []struct {
		kind   provider.Kind
		status int
	}{
		{provider.KindNetwork, 0},
		{provider.KindUpstreamStatus, 500},
		{provider.KindInvalidPayload, 0},
		{provider.KindTimeout, 0},
	}
	for _, k := range kinds {
		t.Run(string(k.kind), func(t *testing.T) {
			t.Parallel()
			prim := &refStub{answer: failWith(k.kind, k.status)}
			fb := &refStub{prefix: "F"}
			res, err := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second)).
				Verses(context.Background(), "holy-supper", bible.RV1960)
			if err != nil {
				t.Fatalf("unexpected error %v", err)
			}
			if res.Provider != provider.NameBolls || len(res.Verses) != 11 {
				t.Errorf("provider %q, %d verses", res.Provider, len(res.Verses))
			}
			if got, want := fb.calls(), refsOf(t, "holy-supper"); !reflect.DeepEqual(got, want) {
				t.Errorf("fallback asked for %v, want every reference %v", got, want)
			}
		})
	}
}

// U-SVC-8: a response never mixes providers, even if the primary only
// failed one reference.
func TestFallbackNeverMixes(t *testing.T) {
	t.Parallel()
	prim := &refStub{prefix: "P", answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		if book.Slug == "lucas" {
			return nil, &provider.Error{Kind: provider.KindInvalidPayload}
		}
		var out []provider.Verse
		for n := from; n <= to; n++ {
			out = append(out, provider.Verse{Number: n, Text: fmt.Sprintf("P %s %d:%d", book.Slug, chapter, n)})
		}
		return out, nil
	}}
	fb := &refStub{prefix: "F"}
	res, err := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second)).
		Verses(context.Background(), "holy-supper", bible.RV1960)
	if err != nil {
		t.Fatal(err)
	}
	wantOrder := []string{
		"1-corintios 11:23", "1-corintios 11:24", "1-corintios 11:25", "1-corintios 11:26",
		"lucas 22:19", "lucas 22:20", "mateo 26:26", "mateo 26:27", "mateo 26:28",
		"1-corintios 10:16", "1-corintios 10:17",
	}
	if len(res.Verses) != len(wantOrder) {
		t.Fatalf("%d verses", len(res.Verses))
	}
	for i, v := range res.Verses {
		if v.Text != "F "+wantOrder[i] {
			t.Errorf("verse %d text = %q, want %q (fallback only, catalog order)", i, v.Text, "F "+wantOrder[i])
		}
	}
}

// U-SVC-9: when both fail, the primary error wins and details.fallback
// describes the fallback failure.
func TestFallbackBothFail(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name           string
		prim, fb       func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error)
		status         int
		code           apierr.Code
		details        map[string]any
		primaryTimeout time.Duration
		fbTimeout      time.Duration
	}{
		{
			name: "invalid_payload then timeout", prim: failWith(provider.KindInvalidPayload, 0), fb: blockUntilDone,
			status: 502, code: apierr.CodeProviderError, primaryTimeout: time.Second, fbTimeout: 30 * time.Millisecond,
			details: map[string]any{"reason": "invalid_payload",
				"fallback": map[string]any{"provider": "bolls.life", "reason": "timeout", "timeout": "30ms"}},
		},
		{
			name: "timeout then upstream_status", prim: blockUntilDone, fb: failWith(provider.KindUpstreamStatus, 503),
			status: 504, code: apierr.CodeProviderTimeout, primaryTimeout: 30 * time.Millisecond, fbTimeout: time.Second,
			details: map[string]any{"timeout": "30ms",
				"fallback": map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": 503}},
		},
		{
			name: "network then invalid_payload", prim: failWith(provider.KindNetwork, 0), fb: failWith(provider.KindInvalidPayload, 0),
			status: 502, code: apierr.CodeProviderError, primaryTimeout: time.Second, fbTimeout: time.Second,
			details: map[string]any{"reason": "network",
				"fallback": map[string]any{"provider": "bolls.life", "reason": "invalid_payload"}},
		},
		{
			name: "upstream_status then network", prim: failWith(provider.KindUpstreamStatus, 500), fb: failWith(provider.KindNetwork, 0),
			status: 502, code: apierr.CodeProviderError, primaryTimeout: time.Second, fbTimeout: time.Second,
			details: map[string]any{"reason": "upstream_status", "upstreamStatus": 500,
				"fallback": map[string]any{"provider": "bolls.life", "reason": "network"}},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			svc := NewService(mustCatalog(t), primary(&refStub{answer: tc.prim}, tc.primaryTimeout),
				fallbackSource(&refStub{answer: tc.fb}, tc.fbTimeout))
			res, err := svc.Verses(context.Background(), "soul", bible.RV1960)
			if res.Verses != nil {
				t.Errorf("no verses expected, got %d", len(res.Verses))
			}
			e := asAPIErr(t, err)
			if e.Status != tc.status || e.Code != tc.code || !reflect.DeepEqual(e.Details, tc.details) {
				t.Errorf("got %d %s %v\nwant %d %s %v", e.Status, e.Code, e.Details, tc.status, tc.code, tc.details)
			}
		})
	}
}

// U-SVC-10: nvi is not served by the fallback: it is not called and the
// error says why.
func TestFallbackUnsupportedVersion(t *testing.T) {
	t.Parallel()
	prim := &refStub{answer: failWith(provider.KindInvalidPayload, 0)}
	fb := &refStub{prefix: "F"}
	_, err := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second)).
		Verses(context.Background(), "soul", bible.NVI)
	e := asAPIErr(t, err)
	want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "unsupported_version"}}
	if e.Status != 502 || e.Code != apierr.CodeProviderError || !reflect.DeepEqual(e.Details, want) {
		t.Errorf("got %d %s %v", e.Status, e.Code, e.Details)
	}
	if n := len(fb.calls()); n != 0 {
		t.Errorf("fallback called %d times for nvi", n)
	}
}

// U-SVC-11: with the fallback disabled the error is exactly the one from
// before the fallback existed, without details.fallback.
func TestFallbackDisabled(t *testing.T) {
	t.Parallel()
	prim := &refStub{answer: failWith(provider.KindInvalidPayload, 0)}
	_, err := newPrimaryOnly(t, prim, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); !reflect.DeepEqual(e, apierr.ProviderError("invalid_payload", 0)) {
		t.Errorf("got %+v", e)
	}
	_, err = newPrimaryOnly(t, &refStub{answer: blockUntilDone}, 20*time.Millisecond).Verses(context.Background(), "soul", bible.NVI)
	if e := asAPIErr(t, err); !reflect.DeepEqual(e, apierr.ProviderTimeout("20ms")) {
		t.Errorf("got %+v", e)
	}
}

// U-SVC-12: each attempt has its own deadline, derived from the request
// context; the fallback does not inherit the expired deadline of the primary.
// Part 1 compares the deadlines that the stubs see (R1): the fallback starts
// after the primary's deadline has passed, so with a deadline of its own it
// ends at least 5 s after it, and never more than 5 s after the call. Part 2
// uses the clock only to show that the two deadlines run one after the other
// and that nothing longer was waited for (R2).
func TestFallbackSeparateDeadlines(t *testing.T) {
	t.Parallel()
	var (
		mu                   sync.Mutex
		primDeadlines        []time.Time
		fbDeadlines, fbCalls []time.Time
	)
	deadlineOf := func(ctx context.Context) time.Time {
		d, ok := ctx.Deadline()
		if !ok {
			return time.Time{} // checked below
		}
		return d
	}
	prim := &refStub{answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		mu.Lock()
		primDeadlines = append(primDeadlines, deadlineOf(ctx))
		mu.Unlock()
		return blockUntilDone(ctx, book, chapter, from, to)
	}}
	fb := &refStub{answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		called := time.Now()
		mu.Lock()
		fbDeadlines, fbCalls = append(fbDeadlines, deadlineOf(ctx)), append(fbCalls, called)
		mu.Unlock()
		return placeholder(bible.RV1960, book.Slug, chapter, from, to), nil
	}}
	res, err := watchVerses(t, NewService(mustCatalog(t), primary(prim, 50*time.Millisecond), fallbackSource(fb, 5*time.Second)), "soul", bible.RV1960)
	if err != nil || res.Provider != provider.NameBolls || len(res.Verses) != 5 {
		t.Fatalf("provider %q, %d verses, %v", res.Provider, len(res.Verses), err)
	}
	mu.Lock()
	if len(primDeadlines) == 0 || len(fbDeadlines) == 0 {
		t.Fatalf("%d primary and %d fallback calls", len(primDeadlines), len(fbDeadlines))
	}
	var primLatest time.Time
	for _, d := range primDeadlines {
		if d.IsZero() {
			t.Fatal("a primary call had no deadline")
		}
		if d.After(primLatest) {
			primLatest = d
		}
	}
	for i, d := range fbDeadlines {
		if d.IsZero() {
			t.Fatal("a fallback call had no deadline")
		}
		if gap := d.Sub(primLatest); gap < 5*time.Second {
			t.Errorf("the fallback deadline is only %v after the primary's: it is not a new 5s deadline", gap)
		}
		if left := d.Sub(fbCalls[i]); left > 5*time.Second {
			t.Errorf("the fallback deadline is %v after its call, more than FALLBACK_TIMEOUT (5s)", left)
		}
	}
	mu.Unlock()

	start := time.Now()
	_, err = watchVerses(t, NewService(mustCatalog(t), primary(&refStub{answer: blockUntilDone}, 50*time.Millisecond),
		fallbackSource(&refStub{answer: blockUntilDone}, 50*time.Millisecond)), "soul", bible.RV1960)
	el := time.Since(start)
	e := asAPIErr(t, err)
	want := map[string]any{"timeout": "50ms", "fallback": map[string]any{"provider": "bolls.life", "reason": "timeout", "timeout": "50ms"}}
	if e.Status != 504 || !reflect.DeepEqual(e.Details, want) {
		t.Errorf("got %+v", e)
	}
	if el < 100*time.Millisecond || el >= 2*time.Second {
		t.Errorf("took %v, want at least both deadlines in sequence (100ms) and less than 2s", el)
	}
}

// U-SVC-13: no fallback once the client is gone; and the fallback is
// all-or-nothing too.
func TestFallbackCancellationAndAllOrNothing(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(context.Background())
	prim := &refStub{answer: func(c context.Context, _ bible.Book, _, _, _ int) ([]provider.Verse, error) {
		cancel() // the client goes away while Bible API is being asked
		<-c.Done()
		return nil, &provider.Error{Kind: provider.KindNetwork, Err: c.Err()}
	}}
	fb := &refStub{prefix: "F"}
	_, err := NewService(mustCatalog(t), primary(prim, time.Second), fallbackSource(fb, time.Second)).
		Verses(ctx, "soul", bible.RV1960)
	e := asAPIErr(t, err)
	if e.Status != 502 || e.Details["reason"] != "network" {
		t.Errorf("got %+v", e)
	}
	if _, ok := e.Details["fallback"]; ok {
		t.Errorf("no fallback was tried, so no details.fallback: %v", e.Details)
	}
	if n := len(fb.calls()); n != 0 {
		t.Errorf("fallback called %d times after the client left", n)
	}

	partial := &refStub{prefix: "F", answer: func(ctx context.Context, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
		if book.Slug == "salmos" {
			return nil, &provider.Error{Kind: provider.KindInvalidPayload}
		}
		return placeholder(bible.RV1960, book.Slug, chapter, from, to), nil
	}}
	res, err := NewService(mustCatalog(t), primary(&refStub{answer: failWith(provider.KindInvalidPayload, 0)}, time.Second), fallbackSource(partial, time.Second)).
		Verses(context.Background(), "soul", bible.RV1960)
	if res.Verses != nil {
		t.Errorf("partial list returned: %d verses", len(res.Verses))
	}
	e = asAPIErr(t, err)
	want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "invalid_payload"}}
	if e.Status != 502 || !reflect.DeepEqual(e.Details, want) {
		t.Errorf("got %d %v", e.Status, e.Details)
	}
}

// batchStub is a BatchProvider, like the bolls.life client: it records every
// batch and answers placeholder text, or what answer returns. Its Passage
// must never be used.
type batchStub struct {
	answer   func(refs []provider.Ref) ([][]provider.Verse, error)
	mu       sync.Mutex
	batches  [][]provider.Ref
	passages int
}

func (s *batchStub) Passage(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
	s.mu.Lock()
	s.passages++
	s.mu.Unlock()
	return nil, errors.New("Passage must not be called on a batch provider")
}

func (s *batchStub) Passages(ctx context.Context, v bible.Version, refs []provider.Ref) ([][]provider.Verse, error) {
	s.mu.Lock()
	s.batches = append(s.batches, append([]provider.Ref(nil), refs...))
	s.mu.Unlock()
	if s.answer != nil {
		return s.answer(refs)
	}
	out := make([][]provider.Verse, len(refs))
	for i, r := range refs {
		out[i] = placeholder(v, r.Book.Slug, r.Chapter, r.From, r.To)
	}
	return out, nil
}

func (s *batchStub) counts() (batches, passages int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.batches), s.passages
}

// U-SVC-14: a BatchProvider gets one call per attempt with every reference in
// catalog order, and none to Passage; the output is flattened in order; a
// result with another length is invalid_payload. A provider without batches
// still gets one call per reference.
func TestBatchProvider(t *testing.T) {
	t.Parallel()
	c := mustCatalog(t)
	topic, _ := c.Get("holy-supper")
	var want []provider.Ref
	for _, r := range topic.References {
		want = append(want, provider.Ref(r))
	}

	fb := &batchStub{}
	res, err := NewService(c, primary(&refStub{answer: failWith(provider.KindInvalidPayload, 0)}, time.Second), fallbackSource(fb, time.Second)).
		Verses(context.Background(), "holy-supper", bible.RV1960)
	if err != nil || res.Provider != provider.NameBolls || len(res.Verses) != 11 {
		t.Fatalf("provider %q, %d verses, %v", res.Provider, len(res.Verses), err)
	}
	if b, p := fb.counts(); b != 1 || p != 0 {
		t.Errorf("%d batches and %d Passage calls, want 1 and 0", b, p)
	}
	if !reflect.DeepEqual(fb.batches[0], want) {
		t.Errorf("batch = %+v, want the references in catalog order", fb.batches[0])
	}
	first, last := res.Verses[0], res.Verses[len(res.Verses)-1]
	if first.Book != "1 Corintios" || first.Chapter != 11 || first.Verse != 23 || first.Text != "[rv1960] 1-corintios 11:23" ||
		last.Book != "1 Corintios" || last.Chapter != 10 || last.Verse != 17 {
		t.Errorf("not flattened in catalog order: first %+v, last %+v", first, last)
	}

	short := &batchStub{answer: func(refs []provider.Ref) ([][]provider.Verse, error) {
		return make([][]provider.Verse, len(refs)-1), nil
	}}
	_, err = newPrimaryOnly(t, short, time.Second).Verses(context.Background(), "holy-supper", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "invalid_payload" {
		t.Errorf("a result per reference is required: %+v", e)
	}

	single := &refStub{prefix: "P"}
	if _, err := newPrimaryOnly(t, single, time.Second).Verses(context.Background(), "holy-supper", bible.RV1960); err != nil {
		t.Fatal(err)
	}
	if got := single.calls(); !reflect.DeepEqual(got, refsOf(t, "holy-supper")) {
		t.Errorf("without batches, one call per reference: %v", got)
	}
}
