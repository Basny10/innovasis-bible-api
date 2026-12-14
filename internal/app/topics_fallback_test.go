package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"innovasis-bible-api/internal/fakeprovider"
)

// Integration tests of the bolls.life fallback (docs/topics/plan.md §10.7.2):
// full router, the wiring of cmd/api (NewTopicsService) and the fake provider
// emulating both providers. Every error goes through assertError, so it is
// also checked against the envelope schema (I-T-17).

// bollsRewriter serves the fake provider, but passes every inner array of a
// bolls.life answer through rewrite.
func bollsRewriter(opts fakeprovider.Options, rewrite func([]map[string]any) []map[string]any) http.Handler {
	fake := fakeprovider.NewHandler(opts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, bollsRoute) {
			fake.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		fake.ServeHTTP(rec, r)
		var out [][]map[string]any
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
			http.Error(w, "test helper: unexpected fake answer", http.StatusTeapot)
			return
		}
		for i := range out {
			out[i] = rewrite(out[i])
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(out)
	})
}

// fallbackText is the clean placeholder of a bolls.life verse.
func fallbackText(book string, chapter, verse int) string {
	return fmt.Sprintf("[RV1960] %s %d:%d — texto de prueba, respaldo bolls", book, chapter, verse)
}

// I-T-21: Bible API without data (like the real host since 2026-12-09) →
// every topic is served by bolls.life, with the same references.
func TestIntegrationFallbackServesEveryTopic(t *testing.T) {
	t.Parallel()
	healthy := newTestServer(t, fakeprovider.Options{}, 2*time.Second)
	for _, id := range topicIDs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			env := newFallbackServer(t, fakeprovider.Options{Empty: true}, 2*time.Second, 2*time.Second)
			got := getVerses(t, env, id, "")
			if got.Provider != "bolls.life" || got.Version != "rv1960" || got.Topic["id"] != id {
				t.Errorf("provider %q, version %q, topic %v", got.Provider, got.Version, got.Topic)
			}
			if len(got.Verses) != topicTotals[id] {
				t.Fatalf("%d verses, want %d", len(got.Verses), topicTotals[id])
			}
			want := getVerses(t, healthy, id, "")
			if !reflect.DeepEqual(tuplesOf(got.Verses), tuplesOf(want.Verses)) {
				t.Errorf("references differ from Bible API's:\n%v\n%v", tuplesOf(got.Verses), tuplesOf(want.Verses))
			}
			for _, v := range got.Verses {
				if v.Version != "rv1960" || v.Text != fallbackText(v.Book, v.Chapter, v.Verse) {
					t.Errorf("verse %+v", v)
				}
				if strings.Contains(v.Text, "<") || strings.Contains(v.Text, "  ") {
					t.Errorf("text not clean: %q", v.Text)
				}
			}
			// bolls.life gets exactly one request, with one element per
			// reference (D13). Bible API gets at most one request per
			// reference: its first failure cancels the calls that have not
			// been sent yet (U-SVC-4), so fewer may reach the server.
			tp, _ := env.catalog.Get(id)
			refs := len(tp.References)
			if a, b := env.spy.count(bibleAPIRoute), env.spy.count(bollsRoute); a < 1 || a > refs || b != 1 {
				t.Errorf("requests: Bible API %d (want 1..%d), bolls.life %d (want 1)", a, refs, b)
			}
			if sizes := env.spy.BatchSizes(); !reflect.DeepEqual(sizes, []int{refs}) {
				t.Errorf("bolls.life batches %v, want one with %d elements", sizes, refs)
			}
		})
	}
}

// I-T-22: nvi is not served by the fallback: documented error, bolls.life untouched.
func TestIntegrationFallbackNVI(t *testing.T) {
	t.Parallel()
	env := newFallbackServer(t, fakeprovider.Options{Empty: true}, time.Second, time.Second)
	for _, id := range topicIDs {
		rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses?version=nvi", "")
		d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
		want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "unsupported_version"}}
		if !reflect.DeepEqual(d, want) {
			t.Errorf("%s: details = %v", id, d)
		}
	}
	if n := env.spy.count(bollsRoute); n != 0 {
		t.Errorf("bolls.life asked %d times for nvi", n)
	}
}

// I-T-23: both providers answer an error status.
func TestIntegrationFallbackBothUpstreamStatus(t *testing.T) {
	t.Parallel()
	env := newFallbackServer(t, fakeprovider.Options{FailStatus: 500, BollsFailStatus: 503}, time.Second, time.Second)
	d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses", ""), http.StatusBadGateway, "PROVIDER_ERROR")
	want := map[string]any{"reason": "upstream_status", "upstreamStatus": float64(500),
		"fallback": map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": float64(503)}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("details = %v", d)
	}
}

// I-T-24: Bible API waits 10 s, or until the request is cancelled, so it can
// only fail by its 50 ms deadline; bolls.life answers within its own 5 s
// deadline. The clock only shows that nobody waited for the 10 s (R2 of
// docs/topics/plan.md §11.2).
func TestIntegrationFallbackAfterTimeout(t *testing.T) {
	t.Parallel()
	env := newFallbackServer(t, fakeprovider.Options{Delay: 10 * time.Second}, 50*time.Millisecond, 5*time.Second)
	for _, id := range topicIDs {
		start := time.Now()
		got := getVerses(t, env, id, "")
		if el := time.Since(start); el >= 2*time.Second {
			t.Errorf("%s took %v", id, el)
		}
		if got.Provider != "bolls.life" || len(got.Verses) != topicTotals[id] {
			t.Errorf("%s: provider %q, %d verses", id, got.Provider, len(got.Verses))
		}
	}
}

// I-T-25: both providers wait 10 s, or until the request is cancelled: 504
// with both deadlines. Each attempt has a deadline of its own, one after the
// other, so the request takes at least their sum (100 ms; with the primary's
// deadline inherited it would take about 50 ms); the 2 s bound only shows
// that nobody waited for the 10 s (R2).
func TestIntegrationFallbackBothTimeout(t *testing.T) {
	t.Parallel()
	env := newFallbackServer(t, fakeprovider.Options{Delay: 10 * time.Second, BollsDelay: 10 * time.Second},
		50*time.Millisecond, 50*time.Millisecond)
	start := time.Now()
	rec := do(t, env.router, http.MethodGet, "/api/v1/topics/election/verses", "")
	el := time.Since(start)
	d := assertError(t, rec, http.StatusGatewayTimeout, "PROVIDER_TIMEOUT")
	want := map[string]any{"timeout": "50ms", "fallback": map[string]any{"provider": "bolls.life", "reason": "timeout", "timeout": "50ms"}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("details = %v", d)
	}
	if el < 100*time.Millisecond || el >= 2*time.Second {
		t.Errorf("took %v, want at least both deadlines in sequence (100ms) and less than 2s", el)
	}
}

// I-T-26: fallback disabled: the strict behaviour of the challenge.
func TestIntegrationFallbackDisabled(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{Empty: true}, time.Second)
	for _, q := range []string{"", "?version=nvi"} {
		d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/baptism/verses"+q, ""), http.StatusBadGateway, "PROVIDER_ERROR")
		if !reflect.DeepEqual(d, map[string]any{"reason": "invalid_payload"}) {
			t.Errorf("%q: details = %v", q, d)
		}
	}
	if n := env.spy.count(bollsRoute); n != 0 {
		t.Errorf("bolls.life asked %d times with the fallback disabled", n)
	}
}

// I-T-27: if bolls.life ever answered its withdrawal notice for RV1960 too,
// the notice would be rejected, never served.
func TestIntegrationFallbackRejectsNotice(t *testing.T) {
	t.Parallel()
	notice := bollsRewriter(fakeprovider.Options{Empty: true}, func(items []map[string]any) []map[string]any {
		for _, it := range items {
			it["text"] = fakeprovider.BollsNotice
		}
		return items
	})
	env := newTopicsEnvFull(t, notice, time.Second, &fallbackConfig{timeout: time.Second})
	for _, id := range topicIDs {
		rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
		d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
		fb, _ := d["fallback"].(map[string]any)
		if d["reason"] != "invalid_payload" || fb["reason"] != "invalid_payload" || fb["provider"] != "bolls.life" {
			t.Errorf("%s: details = %v", id, d)
		}
		if strings.Contains(rec.Body.String(), "Aviso") {
			t.Errorf("%s: the notice leaked: %s", id, rec.Body.String())
		}
	}
}

// I-T-28 (T-01 in the fallback): bolls.life omits the last verse of each
// range. Every topic has a range, so every topic fails as a whole.
func TestIntegrationFallbackExactRange(t *testing.T) {
	t.Parallel()
	short := bollsRewriter(fakeprovider.Options{Empty: true}, func(items []map[string]any) []map[string]any {
		if len(items) > 1 {
			return items[:len(items)-1]
		}
		return items
	})
	env := newTopicsEnvFull(t, short, time.Second, &fallbackConfig{timeout: time.Second})
	for _, id := range topicIDs {
		rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
		d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
		fb, _ := d["fallback"].(map[string]any)
		if fb["reason"] != "invalid_payload" {
			t.Errorf("%s: details = %v", id, d)
		}
		if strings.Contains(rec.Body.String(), `"verses"`) {
			t.Errorf("%s: partial list leaked", id)
		}
	}
}

// I-T-29 (T-08, T-11): leftover markup in the fallback's text (an unclosed
// <br, an escaped tag that decoding would turn into one, or a double encoding
// without ";" that decoding turns into the reference &lt) fails the topic; it
// never reaches a 200.
func TestIntegrationFallbackRejectsLeftoverMarkup(t *testing.T) {
	t.Parallel()
	texts := map[string]string{
		"unclosed br":                       "[RV1960] Texto de prueba, respaldo bolls<br",
		"escaped script":                    "[RV1960] Texto de prueba &lt;script&gt; respaldo bolls",
		"double encoding without semicolon": "[RV1960] Texto de prueba &amp;lt respaldo bolls",
	}
	for name, text := range texts {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			marked := bollsRewriter(fakeprovider.Options{Empty: true}, func(items []map[string]any) []map[string]any {
				if len(items) > 0 {
					items[0]["text"] = text
				}
				return items
			})
			env := newTopicsEnvFull(t, marked, time.Second, &fallbackConfig{timeout: time.Second})
			for _, id := range topicIDs {
				rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
				d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
				fb, _ := d["fallback"].(map[string]any)
				if d["reason"] != "invalid_payload" || fb["provider"] != "bolls.life" || fb["reason"] != "invalid_payload" {
					t.Errorf("%s: details = %v", id, d)
				}
				if strings.Contains(rec.Body.String(), "<") {
					t.Errorf("%s: markup in the response: %s", id, rec.Body.String())
				}
			}
		})
	}
}

// The rewriting fallback must be faithful when nothing is rewritten,
// otherwise I-T-27, I-T-28 and I-T-29 would prove nothing.
func TestBollsRewriterIdentity(t *testing.T) {
	t.Parallel()
	same := bollsRewriter(fakeprovider.Options{Empty: true}, func(items []map[string]any) []map[string]any { return items })
	env := newTopicsEnvFull(t, same, time.Second, &fallbackConfig{timeout: time.Second})
	for _, id := range topicIDs {
		if got := getVerses(t, env, id, ""); got.Provider != "bolls.life" || len(got.Verses) != topicTotals[id] {
			t.Errorf("%s: provider %q, %d verses", id, got.Provider, len(got.Verses))
		}
	}
}

// NewTopicsService (the wiring of cmd/api) honours FallbackEnabled and
// FallbackBaseURL: here the fallback lives on a server of its own.
func TestNewTopicsServiceWiring(t *testing.T) {
	t.Parallel()
	bollsSpy := &providerSpy{}
	bollsSrv := httptest.NewServer(bollsSpy.wrap(fakeprovider.NewHandler(fakeprovider.Options{})))
	t.Cleanup(bollsSrv.Close)
	env := newTopicsEnvFull(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), time.Second,
		&fallbackConfig{timeout: time.Second, baseURL: bollsSrv.URL + "/"})
	if got := getVerses(t, env, "soul", ""); got.Provider != "bolls.life" {
		t.Errorf("provider %q", got.Provider)
	}
	if a, b := env.spy.count(bollsRoute), bollsSpy.count(bollsRoute); a != 0 || b != 1 {
		t.Errorf("bolls.life requests: %d to the Bible API server, %d to FALLBACK_BASE_URL; want 0 and 1", a, b)
	}
}

// I-T-30 (T-10): with FALLBACK_CACHE_TTL=1h the five topics, asked twice, cost
// bolls.life one request each, and the second pass is the same; Bible API is
// still asked first on every request. Without the cache, one per request.
func TestIntegrationFallbackCache(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		ttl   time.Duration
		bolls int
	}{{time.Hour, 5}, {0, 10}} {
		t.Run("ttl "+tc.ttl.String(), func(t *testing.T) {
			t.Parallel()
			env := newTopicsEnvFull(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), time.Second,
				&fallbackConfig{timeout: time.Second, cacheTTL: tc.ttl})
			first := map[string]string{}
			for _, id := range topicIDs {
				rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"provider":"bolls.life"`) {
					t.Fatalf("%s: %d %s", id, rec.Code, rec.Body.String())
				}
				first[id] = rec.Body.String()
			}
			apiFirstPass := env.spy.count(bibleAPIRoute)
			for _, id := range topicIDs {
				rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
				if rec.Code != http.StatusOK || rec.Body.String() != first[id] {
					t.Errorf("%s: second pass %d, same body %v", id, rec.Code, rec.Body.String() == first[id])
				}
			}
			if n := env.spy.count(bollsRoute); n != tc.bolls {
				t.Errorf("%d requests to bolls.life, want %d", n, tc.bolls)
			}
			if n := env.spy.count(bibleAPIRoute) - apiFirstPass; n < len(topicIDs) {
				t.Errorf("%d requests to Bible API in the second pass, want at least one per topic", n)
			}
		})
	}
}

// I-T-31 (T-10): bolls.life limits the rate. 502 with the 429 in
// details.fallback, after exactly one request (no retry); the error is not
// cached, so a repeat makes another request.
func TestIntegrationFallbackRateLimited(t *testing.T) {
	t.Parallel()
	env := newTopicsEnvFull(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, BollsFailStatus: http.StatusTooManyRequests}),
		time.Second, &fallbackConfig{timeout: time.Second, cacheTTL: time.Hour})
	want := map[string]any{"reason": "invalid_payload",
		"fallback": map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": float64(429)}}
	for i := 1; i <= 2; i++ {
		d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses", ""), http.StatusBadGateway, "PROVIDER_ERROR")
		if !reflect.DeepEqual(d, want) {
			t.Errorf("request %d: details = %v", i, d)
		}
		if n := env.spy.count(bollsRoute); n != i {
			t.Errorf("after request %d: %d requests to bolls.life, want %d", i, n, i)
		}
	}
}
