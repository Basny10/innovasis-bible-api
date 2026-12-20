package topics

import (
	"bytes"
	"context"
	"log/slog"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// Tests of the per-version fallbacks, the attribution and retryAfter
// (docs/topics/plan.md §12.4.3, U-SVC-19…U-SVC-22). Those of several fallbacks
// for one version are in chain_test.go.

// nviOnly is the Supports function of the YouVersion client.
func nviOnly(v bible.Version) bool { return v == bible.NVI }

// failingPrimary is a Bible API source that always fails with invalid_payload,
// like the real host since 2026-12-09.
func failingPrimary() Source {
	return primary(&refStub{answer: failWith(provider.KindInvalidPayload, 0)}, time.Second)
}

// youVersionSource is a YouVersion source around p that only serves nvi,
// without the per-topic cache (CacheTTL 0), as app.NewTopicsService wires it.
func youVersionSource(p VerseProvider, timeout time.Duration) Source {
	return Source{Name: provider.NameYouVersion, Provider: p, Timeout: timeout, Supports: nviOnly}
}

// attribStub is a provider with an attribution, like YouVersion. It records
// its calls in order: "attribution" and one "passage" per reference.
type attribStub struct {
	attribution func(ctx context.Context) (string, error)
	mu          sync.Mutex
	events      []string
}

func (s *attribStub) record(e string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, e)
}

func (s *attribStub) Events() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.events...)
}

func (s *attribStub) Attribution(ctx context.Context, _ bible.Version) (string, error) {
	s.record("attribution")
	return s.attribution(ctx)
}

func (s *attribStub) Passage(_ context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	s.record("passage")
	return placeholder(v, book.Slug, chapter, from, to), nil
}

func attributionOK(context.Context) (string, error) { return "[NVI] Atribución A", nil }

// U-SVC-19: each version goes to a fallback that serves it.
func TestFallbackPerVersion(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	soul := refsOf(t, "soul")
	a, b := &refStub{prefix: "A"}, &refStub{prefix: "B"}
	svc := NewService(cat, failingPrimary(), fallbackSource(a, time.Second), youVersionSource(b, time.Second))

	res, err := svc.Verses(context.Background(), "soul", bible.RV1960)
	if err != nil || res.Provider != provider.NameBolls || !strings.HasPrefix(res.Verses[0].Text, "A ") {
		t.Fatalf("rv1960: provider %q, %v", res.Provider, err)
	}
	if len(a.calls()) != len(soul) || len(b.calls()) != 0 {
		t.Errorf("rv1960: calls A %d, B %d; want %d and 0", len(a.calls()), len(b.calls()), len(soul))
	}
	res, err = svc.Verses(context.Background(), "soul", bible.NVI)
	if err != nil || res.Provider != provider.NameYouVersion || !strings.HasPrefix(res.Verses[0].Text, "B ") {
		t.Fatalf("nvi: provider %q, %v", res.Provider, err)
	}
	if len(a.calls()) != len(soul) || len(b.calls()) != len(soul) {
		t.Errorf("nvi: calls A %d, B %d; want %d and %d", len(a.calls()), len(b.calls()), len(soul), len(soul))
	}

	onlyA := &refStub{prefix: "A"}
	_, err = NewService(cat, failingPrimary(), fallbackSource(onlyA, time.Second)).Verses(context.Background(), "soul", bible.NVI)
	want := map[string]any{"provider": provider.NameBolls, "reason": "unsupported_version"}
	if e := asAPIErr(t, err); e.Status != 502 || !reflect.DeepEqual(e.Details["fallback"], want) {
		t.Errorf("only [A], nvi: %+v", e)
	}
	if n := len(onlyA.calls()); n != 0 {
		t.Errorf("only [A], nvi: %d calls to A", n)
	}

	_, err = NewService(cat, failingPrimary()).Verses(context.Background(), "soul", bible.NVI)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["fallback"] != nil {
		t.Errorf("no fallbacks: %+v", e)
	}
}

// U-SVC-20: an Attributor gives its attribution once per attempt, before any
// passage (recorded events, R1); if it fails, no passage is asked for. Since
// 2026-12-18, the nvi of a healthy primary carries the fixed credit (D36).
func TestFallbackAttribution(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	soul := len(refsOf(t, "soul"))

	ok := &attribStub{attribution: attributionOK}
	svc := NewService(cat, failingPrimary(), youVersionSource(ok, time.Second))
	var want []string
	for i := 1; i <= 2; i++ {
		res, err := svc.Verses(context.Background(), "soul", bible.NVI)
		if err != nil || res.Provider != provider.NameYouVersion || res.Attribution != "[NVI] Atribución A" {
			t.Fatalf("attempt %d: %+v, %v", i, res, err)
		}
		want = append(want, "attribution")
		for range soul {
			want = append(want, "passage")
		}
	}
	if got := ok.Events(); !reflect.DeepEqual(got, want) {
		t.Errorf("events = %v, want %v", got, want)
	}

	forbidden := &attribStub{attribution: func(context.Context) (string, error) {
		return "", &provider.Error{Provider: provider.NameYouVersion, Kind: provider.KindUpstreamStatus, UpstreamStatus: 403}
	}}
	_, err := NewService(cat, failingPrimary(), youVersionSource(forbidden, time.Second)).Verses(context.Background(), "soul", bible.NVI)
	wantFB := map[string]any{"provider": provider.NameYouVersion, "reason": "upstream_status", "upstreamStatus": 403}
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "invalid_payload" || !reflect.DeepEqual(e.Details["fallback"], wantFB) {
		t.Errorf("403: %+v", e)
	}
	if got := forbidden.Events(); !reflect.DeepEqual(got, []string{"attribution"}) {
		t.Errorf("403: events = %v, want only the attribution", got)
	}

	blocking := &attribStub{attribution: func(ctx context.Context) (string, error) {
		<-ctx.Done()
		return "", &provider.Error{Provider: provider.NameYouVersion, Kind: provider.KindNetwork, Err: ctx.Err()}
	}}
	_, err = watchVerses(t, NewService(cat, failingPrimary(), youVersionSource(blocking, 50*time.Millisecond)), "soul", bible.NVI)
	wantFB = map[string]any{"provider": provider.NameYouVersion, "reason": "timeout", "timeout": "50ms"}
	if e := asAPIErr(t, err); e.Status != 502 || !reflect.DeepEqual(e.Details["fallback"], wantFB) {
		t.Errorf("blocking: %+v", e)
	}
	if got := blocking.Events(); !reflect.DeepEqual(got, []string{"attribution"}) {
		t.Errorf("blocking: events = %v", got)
	}

	res, err := NewService(cat, failingPrimary(), fallbackSource(&refStub{prefix: "F"}, time.Second)).Verses(context.Background(), "soul", bible.RV1960)
	if err != nil || res.Provider != provider.NameBolls || res.Attribution != "" {
		t.Errorf("without an Attributor: %q %q, %v", res.Provider, res.Attribution, err)
	}
	res, err = NewService(cat, primary(&refStub{prefix: "P"}, time.Second), youVersionSource(ok, time.Second)).Verses(context.Background(), "soul", bible.NVI)
	if err != nil || res.Provider != provider.NameBibleAPI || res.Attribution != bible.NVI.Credit() {
		t.Errorf("healthy primary: %q %q, %v", res.Provider, res.Attribution, err)
	}
}

// U-SVC-21: details.fallback.retryAfter is the fallback's Retry-After in whole
// seconds, rounded up, and only for upstream_status.
func TestFallbackRetryAfter(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	base := map[string]any{"provider": provider.NameYouVersion, "reason": "upstream_status", "upstreamStatus": 429}
	with := func(extra map[string]any) map[string]any {
		out := map[string]any{}
		for k, v := range base {
			out[k] = v
		}
		for k, v := range extra {
			out[k] = v
		}
		return out
	}
	cases := []struct {
		name string
		err  *provider.Error
		want map[string]any
	}{
		{"1.5s", &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 429, RetryAfter: 1500 * time.Millisecond}, with(map[string]any{"retryAfter": 2})},
		{"30s", &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 429, RetryAfter: 30 * time.Second}, with(map[string]any{"retryAfter": 30})},
		{"1ns", &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 429, RetryAfter: 1}, with(map[string]any{"retryAfter": 1})},
		{"none", &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 429}, base},
		{"invalid_payload", &provider.Error{Kind: provider.KindInvalidPayload, RetryAfter: 30 * time.Second},
			map[string]any{"provider": provider.NameYouVersion, "reason": "invalid_payload"}},
	}
	for _, tc := range cases {
		fb := &refStub{answer: func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error) { return nil, tc.err }}
		_, err := NewService(cat, failingPrimary(), youVersionSource(fb, time.Second)).Verses(context.Background(), "soul", bible.NVI)
		if e := asAPIErr(t, err); !reflect.DeepEqual(e.Details["fallback"], tc.want) {
			t.Errorf("%s: fallback = %v, want %v", tc.name, e.Details["fallback"], tc.want)
		}
	}
	// The primary's error never carries retryAfter.
	prim := &refStub{answer: func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 429, RetryAfter: 30 * time.Second}
	}}
	_, err := NewService(cat, primary(prim, time.Second)).Verses(context.Background(), "soul", bible.NVI)
	if e := asAPIErr(t, err); !reflect.DeepEqual(e.Details, map[string]any{"reason": "upstream_status", "upstreamStatus": 429}) {
		t.Errorf("primary: details = %v", e.Details)
	}
}

// syncBuffer is a log destination that the service may write from several
// goroutines.
type syncBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (s *syncBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.Write(p)
}

func (s *syncBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.b.String()
}

// captureLog swaps the default logger for one that writes to a buffer until
// the end of the test. Only for tests that do not call t.Parallel: parallel
// tests are paused while a sequential one runs.
func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	buf := &syncBuffer{}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, nil)))
	t.Cleanup(func() { slog.SetDefault(old) })
	return buf
}

// U-SVC-22: YouVersion has no per-topic cache (CacheTTL 0): every request
// makes a new attempt, and the log says cache=off. Not parallel: it captures
// the default logger.
func TestFallbackWithoutTopicCache(t *testing.T) {
	buf := captureLog(t)
	fb := &attribStub{attribution: attributionOK}
	svc := NewService(mustCatalog(t), failingPrimary(), youVersionSource(fb, time.Second))
	for i := 1; i <= 2; i++ {
		if res, err := svc.Verses(context.Background(), "soul", bible.NVI); err != nil || res.Provider != provider.NameYouVersion {
			t.Fatalf("request %d: %q, %v", i, res.Provider, err)
		}
	}
	attempts := 0
	for _, e := range fb.Events() {
		if e == "attribution" {
			attempts++
		}
	}
	if attempts != 2 {
		t.Errorf("attempts = %d, want 2", attempts)
	}
	log := buf.String()
	if n := strings.Count(log, `msg="provider fallback used"`); n != 2 {
		t.Errorf("%d fallback lines, want 2:\n%s", n, log)
	}
	if n := strings.Count(log, "fallback=youversion cache=off"); n != 2 {
		t.Errorf("%d lines with fallback=youversion cache=off, want 2:\n%s", n, log)
	}
	if strings.Contains(log, "cache=hit") || strings.Contains(log, "cache=miss") {
		t.Errorf("the per-topic cache must not be used:\n%s", log)
	}
}
