package app

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/fakeprovider"
	"innovasis-bible-api/internal/secret"
	"innovasis-bible-api/internal/topics"
)

// providerSpy counts and records every request that reaches the provider,
// how many elements each bolls.life batch carries and, for every request, its
// query and its headers.
type providerSpy struct {
	calls      atomic.Int32
	mu         sync.Mutex
	paths      []string
	batchSizes []int
	reqs       []spiedRequest
}

// spiedRequest is what the spy keeps of a request.
type spiedRequest struct {
	path, query string
	key         string // X-YVP-App-Key ("" if absent)
	header      http.Header
}

// Requests lists every request, in order of arrival.
func (s *providerSpy) Requests() []spiedRequest {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]spiedRequest(nil), s.reqs...)
}

func (s *providerSpy) record(r *http.Request) {
	s.mu.Lock()
	s.reqs = append(s.reqs, spiedRequest{path: r.URL.Path, query: r.URL.RawQuery, key: r.Header.Get(fakeprovider.YVKeyHeader), header: r.Header.Clone()})
	s.mu.Unlock()
	s.calls.Add(1)
	size := -1
	if strings.HasPrefix(r.URL.Path, bollsRoute) && r.Body != nil {
		b, _ := io.ReadAll(r.Body)
		r.Body = io.NopCloser(bytes.NewReader(b))
		var items []json.RawMessage
		if json.Unmarshal(b, &items) == nil {
			size = len(items)
		}
	}
	s.mu.Lock()
	s.paths = append(s.paths, r.URL.Path)
	if size >= 0 {
		s.batchSizes = append(s.batchSizes, size)
	}
	s.mu.Unlock()
}

// BatchSizes lists the number of elements of every bolls.life request.
func (s *providerSpy) BatchSizes() []int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]int(nil), s.batchSizes...)
}

func (s *providerSpy) Paths() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return append([]string(nil), s.paths...)
}

// Route prefixes of the four emulated providers.
const (
	bibleAPIRoute     = "/api/read/"
	bollsRoute        = "/get-verses/"
	youVersionRoute   = "/v1/"
	spanishBibleRoute = "/api/books/"
)

// count returns how many requests had a path starting with prefix.
func (s *providerSpy) count(prefix string) int {
	n := 0
	for _, p := range s.Paths() {
		if strings.HasPrefix(p, prefix) {
			n++
		}
	}
	return n
}

func (s *providerSpy) wrap(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		s.record(r)
		h.ServeHTTP(w, r)
	})
}

type topicsEnv struct {
	router  *gin.Engine
	spy     *providerSpy
	catalog *topics.Catalog
	baseURL string
}

// fallbackConfig turns the bolls.life fallback on in a test environment
// (docs/topics/plan.md §10.7.2). A nil *fallbackConfig leaves it off, so the
// tests written before the fallback keep their expectations.
type fallbackConfig struct {
	// off is FALLBACK_ENABLED=false with the other settings kept (I-T-41).
	off bool
	// youversion, when set, gives YouVersion its settings (§12.6.2). nil leaves
	// it inactive, as without a key, so the tests written before it keep
	// their expectations, I-T-22 included.
	youversion *youVersionConfig
	// spanish, when set, gives API Biblia en español its settings (§14.6.2). nil
	// leaves it inactive, so the tests written before it keep their
	// expectations, I-T-22 and I-T-41 included.
	spanish *spanishConfig
	timeout time.Duration
	baseURL string // "" = the same server as Bible API (the fake serves both)
	// cacheTTL is FALLBACK_CACHE_TTL. It is 0 (no cache) unless a test asks
	// for one, so the request counts of the other tests do not change.
	cacheTTL time.Duration
}

// canaryKey is the YouVersion key of every test (docs/topics/plan.md §12.6):
// never a real key.
const canaryKey = "canario-clave-0123456789"

// youVersionConfig gives YouVersion its settings in a test environment
// (§12.6.2). By default it is active: the same fake provider, the canary key,
// a deadline of 5 s and edition 128.
type youVersionConfig struct {
	baseURL  string        // "" = the same server as Bible API
	timeout  time.Duration // 0 = 5 s
	noKey    bool          // YOUVERSION_APP_KEY empty (I-T-41)
	disabled bool          // YOUVERSION_ENABLED=false (I-T-41)
}

// spanishConfig gives API Biblia en español its settings in a test environment
// (§14.6.2). By default it is active: the same fake provider and a deadline of
// 5 s.
type spanishConfig struct {
	baseURL  string        // "" = the same server as Bible API
	timeout  time.Duration // 0 = 5 s
	disabled bool          // SPANISH_BIBLE_ENABLED=false (I-T-49)
}

// newTopicsEnvWithProvider wires the full router against an arbitrary provider
// handler, with the fallback disabled.
func newTopicsEnvWithProvider(t *testing.T, handler http.Handler, timeout time.Duration) *topicsEnv {
	t.Helper()
	return newTopicsEnvFull(t, handler, timeout, nil)
}

// newTopicsEnvFull serves handler (spied) for Bible API and, when fb is set,
// for the fallbacks too: bolls.life and, with fb.youversion and fb.spanish,
// YouVersion and API Biblia en español.
func newTopicsEnvFull(t *testing.T, handler http.Handler, timeout time.Duration, fb *fallbackConfig) *topicsEnv {
	t.Helper()
	spy := &providerSpy{}
	srv := httptest.NewServer(spy.wrap(handler))
	t.Cleanup(srv.Close)
	return newTopicsEnvAt(t, srv.URL, spy, timeout, fb)
}

// newTopicsEnvAt builds the service through NewTopicsService, the wiring
// cmd/api uses, from a Config pointing at test servers (never config.Load()
// nor the real providers).
func newTopicsEnvAt(t *testing.T, baseURL string, spy *providerSpy, timeout time.Duration, fb *fallbackConfig) *topicsEnv {
	t.Helper()
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{BibleAPIBaseURL: baseURL, BibleAPITimeout: timeout}
	if fb != nil {
		cfg.FallbackEnabled, cfg.FallbackTimeout, cfg.FallbackBaseURL = !fb.off, fb.timeout, fb.baseURL
		cfg.FallbackCacheTTL = fb.cacheTTL
		if cfg.FallbackBaseURL == "" {
			cfg.FallbackBaseURL = baseURL
		}
		if yv := fb.youversion; yv != nil {
			cfg.YouVersionEnabled, cfg.YouVersionBibleID = !yv.disabled, 128
			cfg.YouVersionBaseURL, cfg.YouVersionTimeout = yv.baseURL, yv.timeout
			if cfg.YouVersionBaseURL == "" {
				cfg.YouVersionBaseURL = baseURL
			}
			if cfg.YouVersionTimeout == 0 {
				cfg.YouVersionTimeout = 5 * time.Second
			}
			if !yv.noKey {
				cfg.YouVersionAppKey = secret.New(canaryKey)
			}
		}
		if sb := fb.spanish; sb != nil {
			cfg.SpanishBibleEnabled = !sb.disabled
			cfg.SpanishBibleBaseURL, cfg.SpanishBibleTimeout = sb.baseURL, sb.timeout
			if cfg.SpanishBibleBaseURL == "" {
				cfg.SpanishBibleBaseURL = baseURL
			}
			if cfg.SpanishBibleTimeout == 0 {
				cfg.SpanishBibleTimeout = 5 * time.Second
			}
		}
	}
	return &topicsEnv{
		router:  NewRouter(Deps{Catalog: catalog, Topics: NewTopicsService(catalog, cfg)}),
		spy:     spy,
		catalog: catalog,
		baseURL: baseURL,
	}
}

// newTestServer is the helper of docs/topics/plan.md §7.2: full router + fake
// provider, fallback disabled.
func newTestServer(t *testing.T, opts fakeprovider.Options, timeout time.Duration) *topicsEnv {
	t.Helper()
	return newTopicsEnvWithProvider(t, fakeprovider.NewHandler(opts), timeout)
}

// newFallbackServer is newTestServer with the fallback enabled and pointing at
// the same fake provider (§10.7.2).
func newFallbackServer(t *testing.T, opts fakeprovider.Options, timeout, fallbackTimeout time.Duration) *topicsEnv {
	t.Helper()
	return newTopicsEnvFull(t, fakeprovider.NewHandler(opts), timeout, &fallbackConfig{timeout: fallbackTimeout})
}

var topicIDs = []string{"soul", "election", "baptism", "holy-supper", "clothing"}
var topicTotals = map[string]int{"soul": 5, "election": 6, "baptism": 5, "holy-supper": 11, "clothing": 6}

// nviCredit is the attribution of the nvi of every provider but YouVersion,
// which has its own (docs/contract.md §2.3, D36). It is written out here, and
// not taken from package bible, because the contract fixes it.
const nviCredit = "Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc."

type verseJSON struct {
	Book    string `json:"book"`
	Chapter int    `json:"chapter"`
	Verse   int    `json:"verse"`
	Text    string `json:"text"`
	Version string `json:"version"`
}

type versesBody struct {
	Topic       map[string]string `json:"topic"`
	Version     string            `json:"version"`
	Provider    string            `json:"provider"`
	Attribution string            `json:"attribution"`
	Verses      []verseJSON       `json:"verses"`
}

func getVerses(t *testing.T, env *topicsEnv, topic, query string) versesBody {
	t.Helper()
	rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+topic+"/verses"+query, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("%s%s: status %d: %s", topic, query, rec.Code, rec.Body.String())
	}
	return decode[versesBody](t, rec)
}

// I-T-1
func TestIntegrationHealthDoesNotCallProvider(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	rec := do(t, env.router, http.MethodGet, "/health", "")
	if rec.Code != 200 || rec.Body.String() != `{"status":"ok"}` {
		t.Fatalf("health: %d %s", rec.Code, rec.Body.String())
	}
	if env.spy.calls.Load() != 0 {
		t.Error("health must not call the provider")
	}
}

// I-T-2
func TestIntegrationListTopics(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	rec := do(t, env.router, http.MethodGet, "/api/v1/topics", "")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	body := decode[struct {
		Topics []struct {
			ID         string `json:"id"`
			Name       string `json:"name"`
			References []struct {
				Label string `json:"label"`
			} `json:"references"`
		} `json:"topics"`
	}](t, rec)
	if len(body.Topics) != 5 {
		t.Fatalf("got %d topics", len(body.Topics))
	}
	for i, tp := range body.Topics {
		if tp.ID != topicIDs[i] || tp.Name == "" {
			t.Errorf("topic %d = %+v", i, tp)
		}
		if n := len(tp.References); n < 2 || n > 4 {
			t.Errorf("%s has %d references", tp.ID, n)
		}
		for _, r := range tp.References {
			if r.Label == "" {
				t.Errorf("%s: empty label", tp.ID)
			}
		}
	}
	if env.spy.calls.Load() != 0 {
		t.Error("listing topics must not call the provider")
	}
}

// I-T-3, I-T-4, I-T-5, I-T-6. Since 2026-12-09 the fallback is enabled and
// points at the same fake: with a healthy Bible API it is never asked. Since
// 2026-12-18, nvi carries the credit of D36, and rv1960 no attribution key.
func TestIntegrationVersesAllTopicsBothVersions(t *testing.T) {
	t.Parallel()
	for _, id := range topicIDs {
		t.Run(id, func(t *testing.T) {
			t.Parallel()
			env := newFallbackServer(t, fakeprovider.Options{}, 2*time.Second, 2*time.Second)

			def := getVerses(t, env, id, "")               // I-T-3
			rv := getVerses(t, env, id, "?version=rv1960") // I-T-4
			// I-T-5
			nviRec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses?version=nvi", "")
			nvi := decode[versesBody](t, nviRec)

			if def.Version != "rv1960" || rv.Version != "rv1960" || nvi.Version != "nvi" {
				t.Fatalf("versions: %s %s %s", def.Version, rv.Version, nvi.Version)
			}
			if def.Provider != "bible-api" || rv.Provider != "bible-api" || nvi.Provider != "bible-api" {
				t.Errorf("providers: %s %s %s", def.Provider, rv.Provider, nvi.Provider)
			}
			// The attribution follows the provider. rv1960 has no such key: I-T-6.
			if want := `"version":"nvi","provider":"bible-api","attribution":"` + nviCredit + `","verses":[`; nviRec.Code != http.StatusOK || !strings.Contains(nviRec.Body.String(), want) {
				t.Errorf("nvi: %d %s; want %s", nviRec.Code, nviRec.Body.String(), want)
			}
			if n := env.spy.count(bollsRoute); n != 0 {
				t.Errorf("the fallback was asked %d times with a healthy Bible API", n)
			}
			if !reflect.DeepEqual(def, rv) {
				t.Errorf("default and ?version=rv1960 differ")
			}
			if def.Topic["id"] != id || def.Topic["name"] == "" || len(def.Topic) != 2 {
				t.Errorf("topic = %v", def.Topic)
			}
			if len(def.Verses) < 1 || len(def.Verses) != topicTotals[id] {
				t.Fatalf("got %d verses, want %d", len(def.Verses), topicTotals[id])
			}
			if len(nvi.Verses) != len(def.Verses) {
				t.Fatalf("nvi has %d verses, rv1960 %d", len(nvi.Verses), len(def.Verses))
			}
			for i := range def.Verses {
				r, n := def.Verses[i], nvi.Verses[i]
				if r.Book != n.Book || r.Chapter != n.Chapter || r.Verse != n.Verse {
					t.Errorf("reference %d differs: %+v vs %+v", i, r, n)
				}
				if r.Version != "rv1960" || !strings.HasPrefix(r.Text, "[rv1960]") {
					t.Errorf("rv1960 verse %+v", r)
				}
				if n.Version != "nvi" || !strings.HasPrefix(n.Text, "[nvi]") || n.Text == r.Text {
					t.Errorf("nvi verse %+v", n)
				}
			}
			nviCalls := 0
			for _, p := range env.spy.Paths() {
				if strings.HasPrefix(p, "/api/read/nvi/") {
					nviCalls++
				} else if !strings.HasPrefix(p, "/api/read/rv1960/") {
					t.Errorf("unexpected provider path %s", p)
				}
			}
			tp, _ := env.catalog.Get(id)
			if nviCalls != len(tp.References) {
				t.Errorf("nvi provider calls = %d, want %d", nviCalls, len(tp.References))
			}

			// I-T-6: exact field set of the response and of each verse
			rec := do(t, env.router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
			if top := decode[map[string]any](t, rec); len(top) != 4 || top["topic"] == nil || top["version"] == nil ||
				top["provider"] == nil || top["verses"] == nil {
				t.Errorf("top-level fields: %v", top)
			}
			raw := decode[struct {
				Verses []map[string]any `json:"verses"`
			}](t, rec)
			for _, v := range raw.Verses {
				if len(v) != 5 {
					t.Errorf("verse has fields %v", v)
				}
				for _, k := range []string{"book", "chapter", "verse", "text", "version"} {
					if _, ok := v[k]; !ok {
						t.Errorf("missing %s in %v", k, v)
					}
				}
			}
		})
	}
}

func TestIntegrationCanonicalBookNames(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	body := getVerses(t, env, "holy-supper", "?version=nvi")
	first := body.Verses[0]
	if first.Book != "1 Corintios" || first.Chapter != 11 || first.Verse != 23 ||
		first.Text != "[nvi] 1 Corintios 11:23 — texto de prueba" {
		t.Errorf("first verse = %+v", first)
	}
	paths := env.spy.Paths()
	foundRange := false
	for _, p := range paths {
		if p == "/api/read/nvi/1-corintios/11/23-26" {
			foundRange = true
		}
		if strings.HasSuffix(p, "-") || strings.Contains(p, "/7-7") {
			t.Errorf("bad provider path %s", p)
		}
	}
	if !foundRange {
		t.Errorf("range path not requested: %v", paths)
	}
}

// I-T-7
func TestIntegrationInvalidVersion(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	for _, q := range []string{"?version=kjv", "?version=", "?version=NVI"} {
		rec := do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses"+q, "")
		d := assertError(t, rec, http.StatusBadRequest, "INVALID_VERSION")
		allowed, _ := d["allowed"].([]any)
		if len(allowed) != 2 || allowed[0] != "rv1960" || allowed[1] != "nvi" {
			t.Errorf("%s: allowed = %v", q, d["allowed"])
		}
		if _, ok := d["received"].(string); !ok {
			t.Errorf("%s: received missing", q)
		}
	}
	if env.spy.calls.Load() != 0 {
		t.Error("provider must not be called")
	}
}

// I-T-8, I-T-9
func TestIntegrationUnknownTopic(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	for _, q := range []string{"", "?version=kjv"} {
		d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/love/verses"+q, ""), 404, "TOPIC_NOT_FOUND")
		if d["topicId"] != "love" {
			t.Errorf("details = %v", d)
		}
	}
	if env.spy.calls.Load() != 0 {
		t.Error("provider must not be called")
	}
}

// I-T-10
func TestIntegrationProviderUpstreamStatus(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{FailStatus: 500}, time.Second)
	d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses", ""), 502, "PROVIDER_ERROR")
	if d["reason"] != "upstream_status" || d["upstreamStatus"] != float64(500) {
		t.Errorf("details = %v", d)
	}
}

// I-T-11
func TestIntegrationProviderEmptyBody(t *testing.T) {
	t.Parallel()
	env := newTopicsEnvWithProvider(t, http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		// Flushed, the empty body has no Content-Length, so its connection is not
		// idle until the client has read it, and another test that closes its
		// server cannot break it (see TestMain in internal/bibleapi).
		_ = http.NewResponseController(w).Flush()
	}), time.Second)
	d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/baptism/verses", ""), 502, "PROVIDER_ERROR")
	if d["reason"] != "invalid_payload" {
		t.Errorf("details = %v", d)
	}
	if _, ok := d["upstreamStatus"]; ok {
		t.Errorf("upstreamStatus must be absent: %v", d)
	}
}

// I-T-12
func TestIntegrationAllOrNothing(t *testing.T) {
	t.Parallel()
	fake := fakeprovider.NewHandler(fakeprovider.Options{})
	env := newTopicsEnvWithProvider(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/lucas/") {
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("[]"))
			return
		}
		fake.ServeHTTP(w, r)
	}), time.Second)
	rec := do(t, env.router, http.MethodGet, "/api/v1/topics/holy-supper/verses", "")
	d := assertError(t, rec, 502, "PROVIDER_ERROR")
	if d["reason"] != "invalid_payload" {
		t.Errorf("details = %v", d)
	}
	if strings.Contains(rec.Body.String(), "verses") {
		t.Errorf("partial list leaked: %s", rec.Body.String())
	}
}

// I-T-13
func TestIntegrationProviderNetworkError(t *testing.T) {
	t.Parallel()
	env := newTopicsEnvAt(t, hangUpServer(t).URL, &providerSpy{}, time.Second, nil)
	d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/soul/verses", ""), 502, "PROVIDER_ERROR")
	if d["reason"] != "network" {
		t.Errorf("details = %v", d)
	}
}

// I-T-14: the fake Bible API waits 10 s, or until the request is cancelled,
// and the 50 ms deadline cuts it. The clock only shows that the deadline, and
// nothing longer, ended the wait (R2 of docs/topics/plan.md §11.2).
func TestIntegrationProviderTimeout(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{Delay: 10 * time.Second}, 50*time.Millisecond)
	start := time.Now()
	rec := do(t, env.router, http.MethodGet, "/api/v1/topics/election/verses?version=nvi", "")
	el := time.Since(start)
	d := assertError(t, rec, 504, "PROVIDER_TIMEOUT")
	if d["timeout"] != "50ms" {
		t.Errorf("details = %v", d)
	}
	if el < 50*time.Millisecond || el >= 2*time.Second {
		t.Errorf("took %v, want at least the 50ms deadline and less than 2s", el)
	}
}

// I-T-15, I-T-16 (I-T-17 is enforced by assertError in every error test)
func TestIntegrationRouteFallbacks(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	assertError(t, do(t, env.router, http.MethodGet, "/api/v1/nope", ""), 404, "ROUTE_NOT_FOUND")
	assertError(t, do(t, env.router, http.MethodPost, "/api/v1/topics", ""), 405, "METHOD_NOT_ALLOWED")
	assertError(t, do(t, env.router, http.MethodDelete, "/api/v1/topics/soul/verses", ""), 405, "METHOD_NOT_ALLOWED")
}

// assertNoRedirect checks a 404 ROUTE_NOT_FOUND envelope with no redirect
// status and no Location header (T-02, contract §1 and E14).
func assertNoRedirect(t *testing.T, rec *httptest.ResponseRecorder, what string) {
	t.Helper()
	if rec.Code >= 300 && rec.Code < 400 {
		t.Fatalf("%s: redirect %d to %q", what, rec.Code, rec.Header().Get("Location"))
	}
	if loc := rec.Header().Get("Location"); loc != "" {
		t.Errorf("%s: unexpected Location header %q", what, loc)
	}
	assertError(t, rec, http.StatusNotFound, "ROUTE_NOT_FOUND")
}

// I-T-20 (T-02): no trailing-slash or fixed-path redirects.
func TestIntegrationNoRedirects(t *testing.T) {
	t.Parallel()
	env := newTestServer(t, fakeprovider.Options{}, time.Second)
	cases := []struct{ method, path string }{
		{http.MethodGet, "/api/v1/topics/"},
		{http.MethodGet, "/api/v1/topics/soul/verses/"},
		{http.MethodGet, "/api/v1/topics/soul/verses/?version=nvi"},
		{http.MethodGet, "/health/"},
		{http.MethodGet, "/API/v1/topics"},
		{http.MethodGet, "/api/v1/Topics/soul/verses"},
		{http.MethodGet, "/Health"},
		{http.MethodHead, "/api/v1/topics/"},
		{http.MethodPost, "/api/v1/topics/"},
	}
	for _, tc := range cases {
		assertNoRedirect(t, do(t, env.router, tc.method, tc.path, ""), tc.method+" "+tc.path)
	}
	if n := env.spy.calls.Load(); n != 0 {
		t.Errorf("provider called %d times", n)
	}
	// Parameter values are not part of the route: this matches the route and
	// is an unknown topic (E6), not an unknown route.
	d := assertError(t, do(t, env.router, http.MethodGet, "/api/v1/topics/SOUL/verses", ""), 404, "TOPIC_NOT_FOUND")
	if d["topicId"] != "SOUL" {
		t.Errorf("details = %v", d)
	}
}
