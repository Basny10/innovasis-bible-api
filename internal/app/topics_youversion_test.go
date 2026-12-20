package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/fakeprovider"
)

// Integration tests of the YouVersion fallback of nvi (docs/topics/plan.md
// §12.6.2): full router, the wiring of cmd/api (NewTopicsService) and the fake
// provider emulating the providers. Every error goes through
// assertError, so it is also checked against the envelope schema (I-T-17).

// yvRequestsPerTopic is the cost of each topic in YouVersion requests without
// cache: the metadata and one per verse (D21).
var yvRequestsPerTopic = map[string]int{"soul": 6, "election": 7, "baptism": 6, "holy-supper": 12, "clothing": 7}

// yvText is the clean placeholder text of a YouVersion verse.
func yvText(book string, chapter, verse int) string {
	return fmt.Sprintf("[NVI] %s %d:%d — texto de prueba, YouVersion", book, chapter, verse)
}

// newYouVersionServer is the full router against handler for the three
// providers, with the bolls.life fallback and YouVersion active.
func newYouVersionServer(t *testing.T, handler http.Handler, yv youVersionConfig) *topicsEnv {
	t.Helper()
	return newTopicsEnvFull(t, handler, time.Second, &fallbackConfig{timeout: time.Second, youversion: &yv})
}

func nviPath(topic string) string { return "/api/v1/topics/" + topic + "/verses?version=nvi" }

// youVersionAdHoc serves the fake provider, except the YouVersion requests
// that answer handles itself (it returns true then).
func youVersionAdHoc(opts fakeprovider.Options, answer func(w http.ResponseWriter, r *http.Request) bool) http.Handler {
	fake := fakeprovider.NewHandler(opts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, youVersionRoute) && answer(w, r) {
			return
		}
		fake.ServeHTTP(w, r)
	})
}

func writeYV(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// adHocCase is a YouVersion that breaks one thing (I-T-37).
type adHocCase struct {
	name string
	// answer answers the passages of the last verse of "soul" or the metadata.
	answer func(w http.ResponseWriter, r *http.Request, target string) bool
	// versesAsked: whether any verse may be asked for.
	versesAsked bool
}

// soulTarget is the USFM id of the last verse of the last reference of soul.
func soulTarget(t *testing.T, env *topicsEnv) string {
	t.Helper()
	tp, ok := env.catalog.Get("soul")
	if !ok {
		t.Fatal("no soul")
	}
	last := tp.References[len(tp.References)-1]
	return fmt.Sprintf("%s.%d.%d", last.Book.USFM, last.Chapter, last.To)
}

func passageIs(r *http.Request, target string) bool {
	return strings.HasSuffix(r.URL.Path, "/passages/"+target)
}

var adHocInvalid = []adHocCase{
	{"italics", func(w http.ResponseWriter, r *http.Request, target string) bool {
		if !passageIs(r, target) {
			return false
		}
		writeYV(w, http.StatusOK, map[string]string{"id": target, "content": "[NVI] <i>texto</i> de prueba"})
		return true
	}, true},
	{"entity", func(w http.ResponseWriter, r *http.Request, target string) bool {
		if !passageIs(r, target) {
			return false
		}
		writeYV(w, http.StatusOK, map[string]string{"id": target, "content": "[NVI] texto &amp; prueba"})
		return true
	}, true},
	{"another id", func(w http.ResponseWriter, r *http.Request, target string) bool {
		if !passageIs(r, target) {
			return false
		}
		writeYV(w, http.StatusOK, map[string]string{"id": target + "1", "content": "[NVI] texto de prueba"})
		return true
	}, true},
	{"empty content", func(w http.ResponseWriter, r *http.Request, target string) bool {
		if !passageIs(r, target) {
			return false
		}
		writeYV(w, http.StatusOK, map[string]string{"id": target, "content": ""})
		return true
	}, true},
	{"204", func(w http.ResponseWriter, r *http.Request, target string) bool {
		if !passageIs(r, target) {
			return false
		}
		w.WriteHeader(http.StatusNoContent)
		return true
	}, true},
	{"no attribution", func(w http.ResponseWriter, r *http.Request, _ string) bool {
		if r.URL.Path != "/v1/bibles/128" {
			return false
		}
		writeYV(w, http.StatusOK, map[string]any{"id": 128, "copyright": "", "promotional_content": ""})
		return true
	}, false},
}

// I-T-32: Bible API without data and YouVersion active: the five topics in
// nvi come from YouVersion, with its attribution, the references of Bible
// API, and the cost of D21.
func TestIntegrationYouVersionServesNVI(t *testing.T) {
	t.Parallel()
	healthy := newTestServer(t, fakeprovider.Options{}, 2*time.Second)
	for _, id := range topicIDs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			env := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), youVersionConfig{})
			rec := do(t, env.router, http.MethodGet, nviPath(id), "")
			if rec.Code != http.StatusOK {
				t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
			}
			if want := `"version":"nvi","provider":"youversion","attribution":"` + fakeprovider.YVAttribution + `","verses":[`; !strings.Contains(rec.Body.String(), want) {
				t.Errorf("body lacks %s", want)
			}
			got := decode[versesBody](t, rec)
			if got.Provider != "youversion" || got.Version != "nvi" || got.Attribution != fakeprovider.YVAttribution {
				t.Errorf("provider %q, version %q, attribution %q", got.Provider, got.Version, got.Attribution)
			}
			want := getVerses(t, healthy, id, "?version=nvi")
			if len(got.Verses) != topicTotals[id] || !reflect.DeepEqual(tuplesOf(got.Verses), tuplesOf(want.Verses)) {
				t.Errorf("references differ from Bible API's:\n%v\n%v", tuplesOf(got.Verses), tuplesOf(want.Verses))
			}
			for _, v := range got.Verses {
				if v.Version != "nvi" || v.Text != yvText(v.Book, v.Chapter, v.Verse) {
					t.Errorf("verse %+v", v)
				}
			}
			if n := env.spy.count(youVersionRoute); n != yvRequestsPerTopic[id] || n != topicTotals[id]+1 {
				t.Errorf("%d requests to /v1/, want %d", n, yvRequestsPerTopic[id])
			}
			if n := env.spy.count(bollsRoute); n != 0 {
				t.Errorf("%d requests to bolls.life", n)
			}
			for _, r := range env.spy.Requests() {
				switch {
				case r.path == "/v1/bibles/128":
					if r.query != "" {
						t.Errorf("metadata with query %q", r.query)
					}
				case strings.HasPrefix(r.path, "/v1/bibles/128/passages/"):
					if r.query != "format=text" {
						t.Errorf("%s with query %q, want format=text", r.path, r.query)
					}
				case strings.HasPrefix(r.path, youVersionRoute):
					t.Errorf("unexpected YouVersion request %s", r.path)
				}
			}
		})
	}
}

// I-T-33: with YouVersion active, rv1960 still goes to bolls.life, without an
// attribution key, and a healthy Bible API still serves nvi, with the credit of
// D36 (since 2026-12-18) and no request to any fallback.
func TestIntegrationYouVersionOnlyForNVIFallback(t *testing.T) {
	t.Parallel()
	empty := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), youVersionConfig{})
	healthy := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{}), youVersionConfig{})
	for _, tc := range []struct {
		env   *topicsEnv
		query string
		want  string
		bolls int
	}{
		{empty, "", `"version":"rv1960","provider":"bolls.life","verses":[`, 1},
		{healthy, "?version=nvi", `"version":"nvi","provider":"bible-api","attribution":"` + nviCredit + `","verses":[`, 0},
	} {
		rec := do(t, tc.env.router, http.MethodGet, "/api/v1/topics/soul/verses"+tc.query, "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), tc.want) {
			t.Errorf("%q: %d %s; want %s", tc.query, rec.Code, rec.Body.String(), tc.want)
		}
		if yv, bolls := tc.env.spy.count(youVersionRoute), tc.env.spy.count(bollsRoute); yv != 0 || bolls != tc.bolls {
			t.Errorf("%q: %d requests to /v1/ and %d to bolls.life, want 0 and %d", tc.query, yv, bolls, tc.bolls)
		}
	}
}

// I-T-34: YouVersion answers an error status: it lands in details.fallback,
// after a single request (the metadata fails, no verse is asked for).
func TestIntegrationYouVersionStatuses(t *testing.T) {
	t.Parallel()
	for _, status := range []int{401, 403, 404, 422, 500, 503} {
		env := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: status}), youVersionConfig{})
		d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
		want := map[string]any{"reason": "invalid_payload",
			"fallback": map[string]any{"provider": "youversion", "reason": "upstream_status", "upstreamStatus": float64(status)}}
		if !reflect.DeepEqual(d, want) {
			t.Errorf("%d: details = %v", status, d)
		}
		if n := env.spy.count(youVersionRoute); n != 1 {
			t.Errorf("%d: %d requests to /v1/, want 1", status, n)
		}
	}
}

// I-T-35: a 429 with Retry-After: 30 opens a pause: the next nvi requests
// fail at once, with the seconds left, and without requests; rv1960 is not
// affected.
func TestIntegrationYouVersionRateLimited(t *testing.T) {
	t.Parallel()
	env := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: http.StatusTooManyRequests}), youVersionConfig{})
	d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	want := map[string]any{"provider": "youversion", "reason": "upstream_status", "upstreamStatus": float64(429), "retryAfter": float64(30)}
	if !reflect.DeepEqual(d["fallback"], want) {
		t.Errorf("first: fallback = %v", d["fallback"])
	}
	for _, id := range []string{"soul", "election"} {
		d := assertError(t, do(t, env.router, http.MethodGet, nviPath(id), ""), http.StatusBadGateway, "PROVIDER_ERROR")
		fb, _ := d["fallback"].(map[string]any)
		ra, _ := fb["retryAfter"].(float64)
		if fb["provider"] != "youversion" || fb["reason"] != "upstream_status" || fb["upstreamStatus"] != float64(429) || ra < 1 || ra > 30 {
			t.Errorf("%s during the pause: fallback = %v", id, fb)
		}
	}
	if n := env.spy.count(youVersionRoute); n != 1 {
		t.Errorf("%d requests to /v1/, want 1 (none during the pause)", n)
	}
	if got := getVerses(t, env, "soul", ""); got.Provider != "bolls.life" {
		t.Errorf("rv1960: provider %q", got.Provider)
	}
}

// I-T-36: YouVersion's deadline and a network failure. The slow side blocks
// for 10 s or until the request is cancelled (R2).
func TestIntegrationYouVersionTimeoutAndNetwork(t *testing.T) {
	t.Parallel()
	env := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVDelay: 10 * time.Second}),
		youVersionConfig{timeout: 50 * time.Millisecond})
	start := time.Now()
	d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	if el := time.Since(start); el >= 2*time.Second {
		t.Errorf("took %v, want < 2s", el)
	}
	want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "youversion", "reason": "timeout", "timeout": "50ms"}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("timeout: details = %v", d)
	}

	env = newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), youVersionConfig{baseURL: hangUpServer(t).URL})
	d = assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	want = map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "youversion", "reason": "network"}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("network: details = %v", d)
	}
}

// I-T-37: an invalid answer of YouVersion is never served: 502 with
// invalid_payload. Without an attribution, no verse is asked for. With only
// promotional_content, that is the attribution.
func TestIntegrationYouVersionInvalid(t *testing.T) {
	t.Parallel()
	for _, tc := range adHocInvalid {
		var target string
		env := newYouVersionServer(t, youVersionAdHoc(fakeprovider.Options{Empty: true}, func(w http.ResponseWriter, r *http.Request) bool {
			return tc.answer(w, r, target)
		}), youVersionConfig{})
		target = soulTarget(t, env)
		d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
		want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "youversion", "reason": "invalid_payload"}}
		if !reflect.DeepEqual(d, want) {
			t.Errorf("%s: details = %v", tc.name, d)
		}
		if n := env.spy.count("/v1/bibles/128/passages/"); !tc.versesAsked && n != 0 {
			t.Errorf("%s: %d verses asked for", tc.name, n)
		}
	}

	env := newYouVersionServer(t, youVersionAdHoc(fakeprovider.Options{Empty: true}, func(w http.ResponseWriter, r *http.Request) bool {
		if r.URL.Path != "/v1/bibles/128" {
			return false
		}
		writeYV(w, http.StatusOK, map[string]any{"id": 128, "copyright": "", "promotional_content": "https://example.invalid/"})
		return true
	}), youVersionConfig{})
	if got := getVerses(t, env, "soul", "?version=nvi"); got.Provider != "youversion" || got.Attribution != "https://example.invalid/" {
		t.Errorf("promotional_content: provider %q, attribution %q", got.Provider, got.Attribution)
	}
}

// I-T-38: the response cache follows FAKE_YV_CACHE_CONTROL. With
// public, max-age=60, the first pass over the five topics costs 34 requests
// (the metadata only once) and the second none, with the same bodies; Bible
// API is still asked first. Otherwise every pass costs 38. FALLBACK_CACHE_TTL,
// the per-topic cache of bolls.life, is set and must change nothing here.
func TestIntegrationYouVersionCache(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		cacheControl  string
		first, second int
	}{
		{"public, max-age=60", 34, 0},
		{"", 38, 38},
		{"no-store", 38, 38},
		{"no-cache", 38, 38},
		{"private, max-age=60", 38, 38},
		{"max-age=0", 38, 38},
	} {
		t.Run(tc.cacheControl, func(t *testing.T) {
			t.Parallel()
			env := newTopicsEnvFull(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVCacheControl: tc.cacheControl}),
				time.Second, &fallbackConfig{timeout: time.Second, cacheTTL: time.Hour, youversion: &youVersionConfig{}})
			first := map[string]string{}
			for _, id := range topicIDs {
				rec := do(t, env.router, http.MethodGet, nviPath(id), "")
				if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"provider":"youversion"`) {
					t.Fatalf("%s: %d %s", id, rec.Code, rec.Body.String())
				}
				first[id] = rec.Body.String()
			}
			yvFirst, apiFirst := env.spy.count(youVersionRoute), env.spy.count(bibleAPIRoute)
			for _, id := range topicIDs {
				if rec := do(t, env.router, http.MethodGet, nviPath(id), ""); rec.Code != http.StatusOK || rec.Body.String() != first[id] {
					t.Errorf("%s: second pass %d, same body %v", id, rec.Code, rec.Body.String() == first[id])
				}
			}
			if yvFirst != tc.first {
				t.Errorf("first pass: %d requests to /v1/, want %d", yvFirst, tc.first)
			}
			if n := env.spy.count(youVersionRoute) - yvFirst; n != tc.second {
				t.Errorf("second pass: %d requests to /v1/, want %d", n, tc.second)
			}
			if n := env.spy.count(bibleAPIRoute) - apiFirst; n < len(topicIDs) {
				t.Errorf("second pass: %d requests to Bible API, want at least one per topic", n)
			}
		})
	}
}

// syncBuffer is a log destination for several goroutines.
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

// captureLog swaps the default logger for one that writes everything to a
// buffer until the end of the test. Only for tests that do not call t.Parallel:
// parallel tests are paused while a sequential one runs.
func captureLog(t *testing.T) *syncBuffer {
	t.Helper()
	buf := &syncBuffer{}
	old := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(buf, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(old) })
	return buf
}

// I-T-39: the key only travels in X-YVP-App-Key, only to /v1/, and never
// reaches a response body or the log, in the scenarios of I-T-32 and
// I-T-34…I-T-37 and, since 2026-12-18, when API Biblia en español answers after
// a 403 of YouVersion. Not parallel: it captures the default logger.
func TestIntegrationYouVersionKeyNeverLeaks(t *testing.T) {
	buf := captureLog(t)

	var bodies []string
	var spies []*providerSpy
	run := func(env *topicsEnv, paths ...string) {
		t.Helper()
		spies = append(spies, env.spy)
		for _, p := range paths {
			bodies = append(bodies, do(t, env.router, http.MethodGet, p, "").Body.String())
		}
	}
	empty := fakeprovider.Options{Empty: true}

	// I-T-32
	var all []string
	for _, id := range topicIDs {
		all = append(all, nviPath(id))
	}
	run(newYouVersionServer(t, fakeprovider.NewHandler(empty), youVersionConfig{}), all...)
	// I-T-34
	for _, status := range []int{401, 403, 404, 422, 500, 503} {
		run(newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: status}), youVersionConfig{}), nviPath("soul"))
	}
	// I-T-35, with rv1960 through bolls.life
	run(newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: 429}), youVersionConfig{}),
		nviPath("soul"), nviPath("soul"), nviPath("election"), "/api/v1/topics/soul/verses")
	// I-T-36
	run(newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVDelay: 10 * time.Second}),
		youVersionConfig{timeout: 50 * time.Millisecond}), nviPath("soul"))
	run(newYouVersionServer(t, fakeprovider.NewHandler(empty), youVersionConfig{baseURL: hangUpServer(t).URL}), nviPath("soul"))
	// I-T-37
	for _, tc := range adHocInvalid {
		var target string
		env := newYouVersionServer(t, youVersionAdHoc(empty, func(w http.ResponseWriter, r *http.Request) bool {
			return tc.answer(w, r, target)
		}), youVersionConfig{})
		target = soulTarget(t, env)
		run(env, nviPath("soul"))
	}
	// A key without a license, with API Biblia en español next.
	run(newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: 403}), spanishConfig{}, &youVersionConfig{}), nviPath("soul"))

	for i, b := range bodies {
		if strings.Contains(b, canaryKey) {
			t.Errorf("response %d contains the key", i)
		}
	}
	log := buf.String()
	if !strings.Contains(log, "provider fallback used") || !strings.Contains(log, "provider fallback failed") {
		t.Fatalf("the log was not captured:\n%s", log)
	}
	if strings.Contains(log, canaryKey) {
		t.Error("the log contains the key")
	}
	yv, sb := 0, 0
	for _, spy := range spies {
		for _, r := range spy.Requests() {
			switch {
			case strings.HasPrefix(r.path, youVersionRoute):
				yv++
				if r.key != canaryKey {
					t.Errorf("%s: X-YVP-App-Key is not the key", r.path)
				}
			case r.key != "" || strings.Contains(fmt.Sprint(r.header), canaryKey):
				t.Errorf("%s carries the key", r.path)
			case strings.HasPrefix(r.path, spanishBibleRoute):
				sb++
			}
			if strings.Contains(r.path, canaryKey) || strings.Contains(r.query, canaryKey) {
				t.Errorf("%s?%s: the key is in the URL", r.path, r.query)
			}
		}
	}
	if yv == 0 || sb == 0 {
		t.Errorf("%d requests to /v1/ and %d to /api/books/, want some to both", yv, sb)
	}
}

// I-T-40: YouVersion answers 302 towards another server: the redirect is
// never followed (the key would go with it).
func TestIntegrationYouVersionRedirect(t *testing.T) {
	t.Parallel()
	target := &providerSpy{}
	targetSrv := httptest.NewServer(target.wrap(fakeprovider.NewHandler(fakeprovider.Options{})))
	t.Cleanup(targetSrv.Close)
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, targetSrv.URL+r.URL.RequestURI(), http.StatusFound)
	}))
	t.Cleanup(redirect.Close)
	env := newYouVersionServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), youVersionConfig{baseURL: redirect.URL})
	d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	want := map[string]any{"reason": "invalid_payload",
		"fallback": map[string]any{"provider": "youversion", "reason": "upstream_status", "upstreamStatus": float64(302)}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("details = %v", d)
	}
	if n := target.calls.Load(); n != 0 {
		t.Errorf("the redirect target got %d requests", n)
	}
}

// I-T-41: YouVersion inactive. Without a key, or with YOUVERSION_ENABLED=false,
// nvi gives exactly the 502 of I-T-22; with FALLBACK_ENABLED=false, that of
// I-T-26. Never a request to /v1/.
func TestIntegrationYouVersionInactive(t *testing.T) {
	t.Parallel()
	handler := func() http.Handler { return fakeprovider.NewHandler(fakeprovider.Options{Empty: true}) }
	itt22 := newFallbackServer(t, fakeprovider.Options{Empty: true}, time.Second, time.Second)
	itt26 := newTestServer(t, fakeprovider.Options{Empty: true}, time.Second)
	for _, tc := range []struct {
		name string
		fb   *fallbackConfig
		ref  *topicsEnv
	}{
		{"no key", &fallbackConfig{timeout: time.Second, youversion: &youVersionConfig{noKey: true}}, itt22},
		{"YOUVERSION_ENABLED=false", &fallbackConfig{timeout: time.Second, youversion: &youVersionConfig{disabled: true}}, itt22},
		{"FALLBACK_ENABLED=false", &fallbackConfig{off: true, timeout: time.Second, youversion: &youVersionConfig{}}, itt26},
	} {
		env := newTopicsEnvFull(t, handler(), time.Second, tc.fb)
		for _, id := range topicIDs {
			rec := do(t, env.router, http.MethodGet, nviPath(id), "")
			assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
			ref := do(t, tc.ref.router, http.MethodGet, nviPath(id), "")
			if rec.Body.String() != ref.Body.String() {
				t.Errorf("%s, %s: body %s, want %s", tc.name, id, rec.Body.String(), ref.Body.String())
			}
		}
		if n := env.spy.count(youVersionRoute); n != 0 {
			t.Errorf("%s: %d requests to /v1/", tc.name, n)
		}
		if n := env.spy.count(bollsRoute); n != 0 {
			t.Errorf("%s: %d requests to bolls.life", tc.name, n)
		}
	}
	// The references themselves: I-T-22 and I-T-26.
	d := assertError(t, do(t, itt22.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	if !reflect.DeepEqual(d, map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "unsupported_version"}}) {
		t.Errorf("I-T-22: details = %v", d)
	}
	d = assertError(t, do(t, itt26.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
	if !reflect.DeepEqual(d, map[string]any{"reason": "invalid_payload"}) {
		t.Errorf("I-T-26: details = %v", d)
	}
}
