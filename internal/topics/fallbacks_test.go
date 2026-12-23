package topics

import (
	"bytes"
	"context"
	"log/slog"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// Tests of the per-version fallbacks and retryAfter (docs/topics/plan.md
// §12.4.3 and §16.3, U-SVC-19, U-SVC-21 and U-SVC-22). Those of several
// fallbacks for one version are in chain_test.go.

// Neutral names of the test fallbacks that only serve nvi (§16.3).
const (
	nviTestB = "nvi-test-b"
	nviTestC = "nvi-test-c"
)

// nviOnly is the Supports function of a fallback that only serves nvi, like
// the client of API Biblia en español.
func nviOnly(v bible.Version) bool { return v == bible.NVI }

// failingPrimary is a Bible API source that always fails with invalid_payload,
// like the real host since 2026-12-09.
func failingPrimary() Source {
	return primary(&refStub{answer: failWith(provider.KindInvalidPayload, 0)}, time.Second)
}

// nviSource is a test fallback called name around p that only serves nvi,
// without the per-topic cache (CacheTTL 0).
func nviSource(name string, p VerseProvider, timeout time.Duration) Source {
	return Source{Name: name, Provider: p, Timeout: timeout, Supports: nviOnly}
}

// U-SVC-19: each version goes to a fallback that serves it.
func TestFallbackPerVersion(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	soul := refsOf(t, "soul")
	a, b := &refStub{prefix: "A"}, &refStub{prefix: "B"}
	svc := NewService(cat, failingPrimary(), fallbackSource(a, time.Second), nviSource(nviTestB, b, time.Second))

	res, err := svc.Verses(context.Background(), "soul", bible.RV1960)
	if err != nil || res.Provider != provider.NameBolls || !strings.HasPrefix(res.Verses[0].Text, "A ") {
		t.Fatalf("rv1960: provider %q, %v", res.Provider, err)
	}
	if len(a.calls()) != len(soul) || len(b.calls()) != 0 {
		t.Errorf("rv1960: calls A %d, B %d; want %d and 0", len(a.calls()), len(b.calls()), len(soul))
	}
	res, err = svc.Verses(context.Background(), "soul", bible.NVI)
	if err != nil || res.Provider != nviTestB || !strings.HasPrefix(res.Verses[0].Text, "B ") {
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

// U-SVC-21: details.fallback.retryAfter is the fallback's Retry-After in whole
// seconds, rounded up, and only for upstream_status.
func TestFallbackRetryAfter(t *testing.T) {
	t.Parallel()
	cat := mustCatalog(t)
	base := map[string]any{"provider": nviTestB, "reason": "upstream_status", "upstreamStatus": 429}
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
			map[string]any{"provider": nviTestB, "reason": "invalid_payload"}},
	}
	for _, tc := range cases {
		fb := &refStub{answer: func(context.Context, bible.Book, int, int, int) ([]provider.Verse, error) { return nil, tc.err }}
		_, err := NewService(cat, failingPrimary(), nviSource(nviTestB, fb, time.Second)).Verses(context.Background(), "soul", bible.NVI)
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

// U-SVC-22: a fallback without per-topic cache (CacheTTL 0): every request
// makes a new attempt, and the log says cache=off with its name. Not parallel:
// it captures the default logger.
func TestFallbackWithoutTopicCache(t *testing.T) {
	buf := captureLog(t)
	fb := &refStub{prefix: "B"}
	svc := NewService(mustCatalog(t), failingPrimary(), nviSource(nviTestB, fb, time.Second))
	for i := 1; i <= 2; i++ {
		if res, err := svc.Verses(context.Background(), "soul", bible.NVI); err != nil || res.Provider != nviTestB {
			t.Fatalf("request %d: %q, %v", i, res.Provider, err)
		}
	}
	soul := refsOf(t, "soul")
	want := append(append([]string(nil), soul...), soul...)
	sort.Strings(want) // calls are sorted too
	if got := fb.calls(); !reflect.DeepEqual(got, want) {
		t.Errorf("calls = %v, want the whole topic twice: %v", got, want)
	}
	log := buf.String()
	if n := strings.Count(log, `msg="provider fallback used"`); n != 2 {
		t.Errorf("%d fallback lines, want 2:\n%s", n, log)
	}
	if n := strings.Count(log, "fallback="+nviTestB+" cache=off"); n != 2 {
		t.Errorf("%d lines with fallback=%s cache=off, want 2:\n%s", n, nviTestB, log)
	}
	if strings.Contains(log, "cache=hit") || strings.Contains(log, "cache=miss") {
		t.Errorf("the per-topic cache must not be used:\n%s", log)
	}
}
