package app

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"innovasis-bible-api/internal/fakeprovider"
	"innovasis-bible-api/internal/topics"
)

// Integration tests of API Biblia en español, the fallback of nvi that needs no
// key (docs/topics/plan.md §14.6.2): full router, the wiring of cmd/api
// (NewTopicsService) and the fake provider emulating the four providers. Every
// error goes through assertError, so it is also checked against the envelope
// schema (I-T-17).

// sbRequestsPerTopic is the cost of any topic in API Biblia en español requests
// without cache: one per reference, and every topic has four.
const sbRequestsPerTopic = 4

// sbText is the clean placeholder text of an API Biblia en español verse.
func sbText(book string, chapter, verse int) string {
	return fmt.Sprintf("[NVI] %s %d:%d — texto de prueba, API Biblia en español", book, chapter, verse)
}

// newSpanishServer is the full router against handler for every provider, with
// bolls.life, API Biblia en español and, if yv is not nil, YouVersion.
func newSpanishServer(t *testing.T, handler http.Handler, sb spanishConfig, yv *youVersionConfig) *topicsEnv {
	t.Helper()
	return newTopicsEnvFull(t, handler, time.Second, &fallbackConfig{timeout: time.Second, youversion: yv, spanish: &sb})
}

// spanishAdHoc serves the fake provider, except that edit changes the verses of
// every answer of API Biblia en español.
func spanishAdHoc(opts fakeprovider.Options, edit func([]map[string]any) []map[string]any) http.Handler {
	fake := fakeprovider.NewHandler(opts)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, spanishBibleRoute) {
			fake.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		fake.ServeHTTP(rec, r)
		var verses []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &verses); rec.Code != http.StatusOK || err != nil {
			http.Error(w, "the fake did not answer with verses", http.StatusInternalServerError)
			return
		}
		writeYV(w, http.StatusOK, edit(verses))
	})
}

// number is the verse number of a decoded verse.
func number(v map[string]any) int {
	n, _ := v["verseNumber"].(float64)
	return int(n)
}

// wantSpanishFailure checks a 502 whose details.fallback is fallback plus the
// name of API Biblia en español.
func wantSpanishFailure(t *testing.T, name string, rec *httptest.ResponseRecorder, fallback map[string]any) {
	t.Helper()
	fb := map[string]any{"provider": "spanish-bible-api"}
	for k, v := range fallback {
		fb[k] = v
	}
	d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
	if want := (map[string]any{"reason": "invalid_payload", "fallback": fb}); !reflect.DeepEqual(d, want) {
		t.Errorf("%s: details = %v, want %v", name, d, want)
	}
}

// I-T-42: the goal. Bible API has no data, YouVersion has no key, and nvi is
// served by API Biblia en español, in the five topics.
func TestIntegrationSpanishBibleServesNVI(t *testing.T) {
	t.Parallel()
	healthy := newTestServer(t, fakeprovider.Options{}, time.Second)
	for _, id := range topicIDs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			env := newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), spanishConfig{}, &youVersionConfig{noKey: true})
			rec := do(t, env.router, http.MethodGet, nviPath(id), "")
			want := `"version":"nvi","provider":"spanish-bible-api","attribution":"` + nviCredit + `","verses":[`
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), want) {
				t.Fatalf("%d %s; want %s", rec.Code, rec.Body.String(), want)
			}
			got := decode[versesBody](t, rec)
			ref := getVerses(t, healthy, id, "") // I-T-3
			if len(got.Verses) != topicTotals[id] || !reflect.DeepEqual(tuplesOf(got.Verses), tuplesOf(ref.Verses)) {
				t.Errorf("references differ from Bible API's:\n%v\n%v", tuplesOf(got.Verses), tuplesOf(ref.Verses))
			}
			for _, v := range got.Verses {
				if v.Version != "nvi" || v.Text != sbText(v.Book, v.Chapter, v.Verse) {
					t.Errorf("verse %+v", v)
				}
			}
			tp, _ := env.catalog.Get(id)
			if n := env.spy.count(spanishBibleRoute); n != len(tp.References) || n != sbRequestsPerTopic {
				t.Errorf("%d requests to /api/books/, want one per reference, %d", n, len(tp.References))
			}
			for _, r := range env.spy.Requests() {
				if strings.HasPrefix(r.path, spanishBibleRoute) && (r.query != "version=NVI" || !strings.HasPrefix(r.path, "/api/books/spa-NVI:")) {
					t.Errorf("request %s?%s does not ask for the NVI", r.path, r.query)
				}
			}
			if bolls, yv := env.spy.count(bollsRoute), env.spy.count(youVersionRoute); bolls != 0 || yv != 0 {
				t.Errorf("%d requests to bolls.life and %d to YouVersion, want none", bolls, yv)
			}
		})
	}
}

// I-T-43: with both fallbacks of nvi active, YouVersion goes first, and any
// failure of it, a key without a license included, goes on to the next one.
func TestIntegrationSpanishBibleAfterYouVersion(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name    string
		opts    fakeprovider.Options
		timeout time.Duration
		healthy bool
	}{
		{"healthy", fakeprovider.Options{}, 0, true},
		{"401", fakeprovider.Options{YVFailStatus: 401}, 0, false},
		{"403", fakeprovider.Options{YVFailStatus: 403}, 0, false},
		{"429", fakeprovider.Options{YVFailStatus: 429}, 0, false},
		{"500", fakeprovider.Options{YVFailStatus: 500}, 0, false},
		{"timeout", fakeprovider.Options{YVDelay: 10 * time.Second}, 50 * time.Millisecond, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			tc.opts.Empty = true
			env := newSpanishServer(t, fakeprovider.NewHandler(tc.opts), spanishConfig{}, &youVersionConfig{timeout: tc.timeout})
			got := getVerses(t, env, "soul", "?version=nvi")
			text, asked := sbText, sbRequestsPerTopic
			if tc.healthy {
				text, asked = yvText, 0
			}
			for _, v := range got.Verses {
				if v.Text != text(v.Book, v.Chapter, v.Verse) {
					t.Errorf("verse %+v", v)
				}
			}
			if n := env.spy.count(spanishBibleRoute); len(got.Verses) != topicTotals["soul"] || n != asked {
				t.Errorf("%d verses and %d requests to /api/books/, want %d and %d", len(got.Verses), n, topicTotals["soul"], asked)
			}
			if tc.healthy {
				if got.Provider != "youversion" || got.Attribution == "" || got.Attribution == nviCredit {
					t.Errorf("provider %q, attribution %q; want YouVersion with its own", got.Provider, got.Attribution)
				}
				return
			}
			if got.Provider != "spanish-bible-api" || got.Attribution != nviCredit {
				t.Errorf("provider %q, attribution %q", got.Provider, got.Attribution)
			}
			if tc.name == "403" {
				getVerses(t, env, "soul", "?version=nvi")
				if n := env.spy.count(youVersionRoute); n != 2 {
					t.Errorf("%d requests to /v1/ in 2 requests, want 1 in each", n)
				}
			}
		})
	}
}

// I-T-44: when both fail, details.fallback describes the last one tried, and
// the failure of YouVersion is only in the log. Not parallel: it captures the
// default logger.
func TestIntegrationSpanishBibleBothFail(t *testing.T) {
	buf := captureLog(t)
	env := newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, YVFailStatus: 403, SBFailStatus: 503}), spanishConfig{}, &youVersionConfig{})
	rec := do(t, env.router, http.MethodGet, nviPath("soul"), "")
	wantSpanishFailure(t, "both fail", rec, map[string]any{"reason": "upstream_status", "upstreamStatus": float64(503)})
	for _, s := range []string{"youversion", "403"} {
		if strings.Contains(rec.Body.String(), s) {
			t.Errorf("the response mentions %s: %s", s, rec.Body.String())
		}
	}
	log := buf.String()
	if n := strings.Count(log, `msg="provider fallback failed"`); n != 2 {
		t.Errorf("%d lines of failed fallbacks, want one for each:\n%s", n, log)
	}
	for _, s := range []string{"fallback=youversion fallbackKind=upstream_status", "fallback=spanish-bible-api fallbackKind=upstream_status", "upstream status 403", "upstream status 503"} {
		if !strings.Contains(log, s) {
			t.Errorf("the log lacks %s:\n%s", s, log)
		}
	}
}

// I-T-45: another translation, a notice in every verse, a missing verse or the
// number of another one: 502 in the five topics, never a 200.
func TestIntegrationSpanishBibleInvalid(t *testing.T) {
	t.Parallel()
	empty := fakeprovider.Options{Empty: true}
	const notice = "Aviso de marcador: traducción retirada"
	for name, handler := range map[string]http.Handler{
		"another translation": fakeprovider.NewHandler(fakeprovider.Options{Empty: true, SBOtherTranslation: true}),
		"the same notice in every verse": spanishAdHoc(empty, func(verses []map[string]any) []map[string]any {
			for _, v := range verses {
				v["cleanText"] = fmt.Sprintf("%d%s", number(v), notice)
			}
			return verses
		}),
		"without the last verse": spanishAdHoc(empty, func(verses []map[string]any) []map[string]any { return verses[:len(verses)-1] }),
		"the number of the next verse": spanishAdHoc(empty, func(verses []map[string]any) []map[string]any {
			for _, v := range verses {
				old := fmt.Sprint(number(v))
				v["cleanText"] = fmt.Sprintf("%d%s", number(v)+1, strings.TrimPrefix(fmt.Sprint(v["cleanText"]), old))
			}
			return verses
		}),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			env := newSpanishServer(t, handler, spanishConfig{}, nil)
			for _, id := range topicIDs {
				rec := do(t, env.router, http.MethodGet, nviPath(id), "")
				wantSpanishFailure(t, id, rec, map[string]any{"reason": "invalid_payload"})
				if body := rec.Body.String(); strings.Contains(body, "RVR1960") || strings.Contains(body, notice) {
					t.Errorf("%s: the response quotes the answer: %s", id, body)
				}
			}
		})
	}
}

// I-T-46: the day the API stops sticking the number to the text, nothing
// changes: the bodies are the same.
func TestIntegrationSpanishBibleWithoutNumber(t *testing.T) {
	t.Parallel()
	with := newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), spanishConfig{}, nil)
	without := newSpanishServer(t, spanishAdHoc(fakeprovider.Options{Empty: true}, func(verses []map[string]any) []map[string]any {
		for _, v := range verses {
			v["cleanText"] = strings.TrimPrefix(fmt.Sprint(v["cleanText"]), fmt.Sprint(number(v)))
		}
		return verses
	}), spanishConfig{}, nil)
	for _, id := range topicIDs {
		want, got := do(t, with.router, http.MethodGet, nviPath(id), ""), do(t, without.router, http.MethodGet, nviPath(id), "")
		if want.Code != http.StatusOK || got.Code != http.StatusOK || got.Body.String() != want.Body.String() {
			t.Errorf("%s: %d %s\nwant %d %s", id, got.Code, got.Body.String(), want.Code, want.Body.String())
		}
	}
}

// I-T-47: error statuses, Retry-After, deadline and network of API Biblia en
// español, with YouVersion inactive.
func TestIntegrationSpanishBibleFailures(t *testing.T) {
	t.Parallel()
	for _, status := range []int{404, 422, 429, 500, 503} {
		env := newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, SBFailStatus: status}), spanishConfig{}, nil)
		wantSpanishFailure(t, fmt.Sprint(status), do(t, env.router, http.MethodGet, nviPath("soul"), ""),
			map[string]any{"reason": "upstream_status", "upstreamStatus": float64(status)})
		if n := env.spy.count(spanishBibleRoute); n < 1 || n > sbRequestsPerTopic {
			t.Errorf("%d: %d requests to /api/books/, want one per reference at most: no retries", status, n)
		}
	}

	// A 429 with Retry-After. The server answers once the four requests of the
	// topic are in, so none of them can arrive later and be taken for one sent
	// during the pause (R1).
	var arrived atomic.Int32
	all := make(chan struct{})
	fake := fakeprovider.NewHandler(fakeprovider.Options{Empty: true})
	env := newSpanishServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, spanishBibleRoute) {
			fake.ServeHTTP(w, r)
			return
		}
		if arrived.Add(1) == sbRequestsPerTopic {
			close(all)
		}
		select {
		case <-all:
		case <-r.Context().Done():
		}
		w.Header().Set("Retry-After", "30")
		// With a body, another test that closes its server cannot break the answer
		// (see TestMain in internal/bibleapi).
		writeYV(w, http.StatusTooManyRequests, map[string]any{"title": "Texto", "status": 429})
	}), spanishConfig{}, nil)
	for i := 1; i <= 2; i++ {
		d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
		fb, _ := d["fallback"].(map[string]any)
		ra, _ := fb["retryAfter"].(float64)
		delete(fb, "retryAfter")
		want := map[string]any{"provider": "spanish-bible-api", "reason": "upstream_status", "upstreamStatus": float64(429)}
		if !reflect.DeepEqual(fb, want) || ra < 1 || ra > 30 {
			t.Errorf("429, request %d: fallback = %v, retryAfter %v", i, fb, ra)
		}
		if n := env.spy.count(spanishBibleRoute); n != sbRequestsPerTopic {
			t.Errorf("429, request %d: %d requests to /api/books/ in all, want %d: none during the pause", i, n, sbRequestsPerTopic)
		}
	}

	// The slow side blocks for 10 s or until the request is cancelled (R2).
	env = newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, SBDelay: 10 * time.Second}), spanishConfig{timeout: 50 * time.Millisecond}, nil)
	start := time.Now()
	wantSpanishFailure(t, "timeout", do(t, env.router, http.MethodGet, nviPath("soul"), ""), map[string]any{"reason": "timeout", "timeout": "50ms"})
	if el := time.Since(start); el >= 2*time.Second {
		t.Errorf("timeout: took %v, want < 2s", el)
	}

	env = newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true}), spanishConfig{baseURL: hangUpServer(t).URL}, nil)
	wantSpanishFailure(t, "network", do(t, env.router, http.MethodGet, nviPath("soul"), ""), map[string]any{"reason": "network"})
}

// I-T-50: a notice while the ranges are still in a cache (T-15). The server
// answers well to the ten references of the catalog that are ranges, and puts
// the same notice in every verse of any other request, as a CDN that still had
// the ranges of a withdrawn NVI would. Every answer allows 4 h of cache. The
// ranges are told by their reference and not by their length: a single verse
// also goes out with two verses (D43).
func TestIntegrationSpanishBibleNoticeWithCachedRanges(t *testing.T) {
	t.Parallel()
	const notice = "Aviso de marcador: traducción retirada"
	const cacheControl = "public, max-age=14400"
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	ranges := map[string]bool{} // the paths of the ranges of the catalog
	for _, id := range topicIDs {
		tp, _ := catalog.Get(id)
		for _, r := range tp.References {
			if r.From != r.To {
				ranges[fmt.Sprintf("%sspa-NVI:%s/verses/%d:%d-%d", spanishBibleRoute, r.Book.OSIS, r.Chapter, r.From, r.To)] = true
			}
		}
	}
	if len(ranges) != 10 {
		t.Fatalf("%d ranges in the catalog, want 10", len(ranges))
	}
	var healed atomic.Bool // the API has put the NVI back
	fake := fakeprovider.NewHandler(fakeprovider.Options{Empty: true, SBCacheControl: cacheControl})
	env := newSpanishServer(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.HasPrefix(r.URL.Path, spanishBibleRoute) || ranges[r.URL.Path] || healed.Load() {
			fake.ServeHTTP(w, r)
			return
		}
		rec := httptest.NewRecorder()
		fake.ServeHTTP(rec, r)
		var verses []map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &verses); rec.Code != http.StatusOK || err != nil {
			http.Error(w, "the fake did not answer with verses", http.StatusInternalServerError)
			return
		}
		for _, v := range verses {
			v["cleanText"] = fmt.Sprintf("%d%s", number(v), notice)
		}
		w.Header().Set("Cache-Control", cacheControl)
		writeYV(w, http.StatusOK, verses)
	}), spanishConfig{}, nil)

	for _, id := range topicIDs {
		rec := do(t, env.router, http.MethodGet, nviPath(id), "")
		if strings.Contains(rec.Body.String(), notice) {
			t.Errorf("%s: the notice is in the response: %s", id, rec.Body.String())
		}
		if id == "holy-supper" { // all its references are ranges
			if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"provider":"spanish-bible-api"`) {
				t.Errorf("%s: %d %s; want 200 from spanish-bible-api", id, rec.Code, rec.Body.String())
			}
			continue
		}
		wantSpanishFailure(t, id, rec, map[string]any{"reason": "invalid_payload"})
	}

	// No notice was stored, so the four topics are back at the next request.
	healed.Store(true)
	for _, id := range []string{"soul", "election", "baptism", "clothing"} {
		got := getVerses(t, env, id, "?version=nvi")
		if got.Provider != "spanish-bible-api" || len(got.Verses) != topicTotals[id] {
			t.Errorf("%s: provider %q, %d verses; want spanish-bible-api and %d", id, got.Provider, len(got.Verses), topicTotals[id])
		}
		for _, v := range got.Verses {
			if v.Text != sbText(v.Book, v.Chapter, v.Verse) {
				t.Errorf("%s: verse %+v", id, v)
			}
		}
	}
}

// I-T-48: the response cache follows the Cache-Control of each answer. Bible
// API is still asked first in every request. FALLBACK_CACHE_TTL, the per-topic
// cache of bolls.life, is set and must change nothing here.
func TestIntegrationSpanishBibleCache(t *testing.T) {
	t.Parallel()
	whole := len(topicIDs) * sbRequestsPerTopic // 20
	for _, tc := range []struct {
		cacheControl string
		second       int
	}{{"public, max-age=14400", 0}, {"", whole}} {
		t.Run(tc.cacheControl, func(t *testing.T) {
			t.Parallel()
			env := newTopicsEnvFull(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, SBCacheControl: tc.cacheControl}),
				time.Second, &fallbackConfig{timeout: time.Second, cacheTTL: time.Hour, spanish: &spanishConfig{}})
			bodies := map[string]string{}
			for pass, want := range []int{whole, tc.second} {
				sbBefore, apiBefore := env.spy.count(spanishBibleRoute), env.spy.count(bibleAPIRoute)
				for _, id := range topicIDs {
					rec := do(t, env.router, http.MethodGet, nviPath(id), "")
					if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"provider":"spanish-bible-api"`) {
						t.Fatalf("pass %d, %s: %d %s", pass+1, id, rec.Code, rec.Body.String())
					}
					if pass > 0 && rec.Body.String() != bodies[id] {
						t.Errorf("%s: the second body differs:\n%s\n%s", id, bodies[id], rec.Body.String())
					}
					bodies[id] = rec.Body.String()
				}
				if n := env.spy.count(spanishBibleRoute) - sbBefore; n != want {
					t.Errorf("pass %d: %d requests to /api/books/, want %d", pass+1, n, want)
				}
				if n := env.spy.count(bibleAPIRoute) - apiBefore; n < len(topicIDs) {
					t.Errorf("pass %d: %d requests to Bible API, want at least one per topic", pass+1, n)
				}
			}
		})
	}
}

// I-T-49: the switches, and rv1960, whose only fallback is still bolls.life.
func TestIntegrationSpanishBibleSwitchesAndScope(t *testing.T) {
	t.Parallel()
	empty := fakeprovider.Options{Empty: true}
	for name, tc := range map[string]struct {
		fb   *fallbackConfig
		want map[string]any
	}{
		"FALLBACK_ENABLED=false": {
			&fallbackConfig{off: true, timeout: time.Second, youversion: &youVersionConfig{}, spanish: &spanishConfig{}},
			map[string]any{"reason": "invalid_payload"},
		},
		"SPANISH_BIBLE_ENABLED=false, no key": {
			&fallbackConfig{timeout: time.Second, youversion: &youVersionConfig{noKey: true}, spanish: &spanishConfig{disabled: true}},
			map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "unsupported_version"}},
		},
	} {
		env := newTopicsEnvFull(t, fakeprovider.NewHandler(empty), time.Second, tc.fb)
		d := assertError(t, do(t, env.router, http.MethodGet, nviPath("soul"), ""), http.StatusBadGateway, "PROVIDER_ERROR")
		if !reflect.DeepEqual(d, tc.want) {
			t.Errorf("%s: details = %v, want %v", name, d, tc.want)
		}
		for _, route := range []string{bollsRoute, youVersionRoute, spanishBibleRoute} {
			if n := env.spy.count(route); n != 0 {
				t.Errorf("%s: %d requests to %s", name, n, route)
			}
		}
	}

	env := newSpanishServer(t, fakeprovider.NewHandler(empty), spanishConfig{}, nil)
	for _, query := range []string{"", "?version=rv1960"} {
		rec := do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses"+query, "")
		if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), `"version":"rv1960","provider":"bolls.life","verses":[`) {
			t.Errorf("rv1960 (%q): %d %s", query, rec.Code, rec.Body.String())
		}
	}
	failing := newSpanishServer(t, fakeprovider.NewHandler(fakeprovider.Options{Empty: true, BollsFailStatus: 503}), spanishConfig{}, nil)
	d := assertError(t, do(t, failing.router, http.MethodGet, "/api/v1/topics/soul/verses", ""), http.StatusBadGateway, "PROVIDER_ERROR")
	want := map[string]any{"reason": "invalid_payload", "fallback": map[string]any{"provider": "bolls.life", "reason": "upstream_status", "upstreamStatus": float64(503)}}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("rv1960 without bolls.life: details = %v, want %v", d, want)
	}
	if a, b := env.spy.count(spanishBibleRoute), failing.spy.count(spanishBibleRoute); a != 0 || b != 0 {
		t.Errorf("rv1960: %d and %d requests to /api/books/, want none", a, b)
	}
}
