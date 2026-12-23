//go:build live

// Opt-in end-to-end check against the real providers (docs/topics/plan.md
// §10.7.3 and §14.6.3, LT-4). It uses the network, but needs no key. It only
// builds with the "live" tag and never runs with go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// The configuration comes from config.Load(), as in cmd/api, so the provider
// variables are honoured. Topics are requested one at a time, in two subtests,
// so that a skip of one version does not hide the other:
//
//   - rv1960: bolls.life limits the rate (decision D16 of §11.3.3), so every
//     request, which may reach it, comes after a pause of 5 s: at most 5
//     requests. A 429 skips the topics left.
//   - nvi: the requests go 1 s apart and never reach bolls.life. They may reach
//     API Biblia en español, at most 20 times (D40). An error whose
//     details.fallback says 429, 5xx, network or timeout skips the topics left,
//     because none of them is a regression; any other error fails.
//
// Only statuses, providers, numbers of requests and verses, and lengths are
// printed: never Bible text or the attribution.
package app

import (
	"net/http"
	"reflect"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/topics"
)

// bollsPause comes before every request that may reach bolls.life (D16).
const bollsPause = 5 * time.Second

// nviPause comes before every nvi request (D30, D40).
const nviPause = time.Second

// spanishBudget is the most requests that the nvi half may make to API Biblia
// en español, without cache: one per reference of the catalog (D40).
const spanishBudget = 20

// entityPattern and cleanProblem say what clean means (L5–L7 and no number at
// the start, D35), with the same expression as the live tests of the clients.
var entityPattern = regexp.MustCompile(`&[A-Za-z#]`)

func cleanProblem(s string) string {
	switch {
	case s == "":
		return "texto vacío"
	case s[0] >= '0' && s[0] <= '9':
		return "empieza por una cifra"
	case strings.ContainsAny(s, "<>"):
		return "contiene < o >"
	case entityPattern.MatchString(s):
		return "contiene una referencia de carácter HTML"
	case strings.Join(strings.Fields(s), " ") != s:
		return "espacios sin normalizar"
	}
	return ""
}

// catalogTuples are the verses of a topic in catalog order (§4.2).
func catalogTuples(t *testing.T, catalog *topics.Catalog, id string) []verseTuple {
	t.Helper()
	topic, ok := catalog.Get(id)
	if !ok {
		t.Fatalf("no está el tema %s", id)
	}
	var out []verseTuple
	for _, r := range topic.References {
		for v := r.From; v <= r.To; v++ {
			out = append(out, verseTuple{r.Book.Name, r.Chapter, v})
		}
	}
	return out
}

// requestCounter counts the requests of the provider clients, which all use
// the default transport.
type requestCounter struct {
	next  http.RoundTripper
	mu    sync.Mutex
	paths []string
}

func (c *requestCounter) RoundTrip(r *http.Request) (*http.Response, error) {
	c.mu.Lock()
	c.paths = append(c.paths, r.URL.Path)
	c.mu.Unlock()
	return c.next.RoundTrip(r)
}

// count returns how many requests went to a route. The base URL of a provider
// may have a path, so the route can come after it.
func (c *requestCounter) count(route string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	n := 0
	for _, p := range c.paths {
		if strings.Contains(p, route) {
			n++
		}
	}
	return n
}

// countRequests puts a requestCounter in the default transport until the end of
// the test.
func countRequests(t *testing.T) *requestCounter {
	t.Helper()
	old := http.DefaultTransport
	c := &requestCounter{next: old}
	http.DefaultTransport = c
	t.Cleanup(func() { http.DefaultTransport = old })
	return c
}

// rateLimitNotice is the reason of the skip after a 429 (D16).
const rateLimitNotice = "bolls.life limita la tasa (429): espere unos 5 minutos y repita"

// rateLimited is set by the first 429: the later tests skip without requests.
var rateLimited bool

// LT-4: the 5 topics in each version, through the router and the wiring of
// cmd/api.
func TestLiveTopicsEndToEnd(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err) // config errors never show the key
	}
	t.Logf("Bible API %s (plazo %s); respaldos activos=%v, bolls.life %s (plazo %s)",
		cfg.BibleAPIBaseURL, cfg.BibleAPITimeout, cfg.FallbackEnabled, cfg.FallbackBaseURL, cfg.FallbackTimeout)
	t.Logf("API Biblia en español activa=%v: %s (plazo %s)", cfg.SpanishBibleActive(), cfg.SpanishBibleBaseURL, cfg.SpanishBibleTimeout)
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Deps{Catalog: catalog, Topics: NewTopicsService(catalog, cfg)})
	requests := countRequests(t)

	t.Run("rv1960", func(t *testing.T) { liveRV1960(t, router, requests) })
	t.Run("nvi", func(t *testing.T) { liveNVI(t, cfg, catalog, router, requests) })
}

// liveRV1960 is the rv1960 half of LT-4: the topics without version → 200 with
// the totals of §4.2, a known provider and no attribution (D36).
func liveRV1960(t *testing.T, router http.Handler, requests *requestCounter) {
	providers := map[string]int{}
	for _, id := range topicIDs {
		if rateLimited {
			t.Skip(rateLimitNotice)
		}
		time.Sleep(bollsPause)
		start := time.Now()
		rec := do(t, router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
		el := time.Since(start).Round(time.Millisecond)
		if rec.Code == http.StatusBadGateway {
			d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
			if fb, _ := d["fallback"].(map[string]any); fb["upstreamStatus"] == float64(http.StatusTooManyRequests) {
				rateLimited = true
				t.Skip(rateLimitNotice)
			}
		}
		if rec.Code != http.StatusOK {
			t.Errorf("%-11s rv1960: estado %d en %v: %s", id, rec.Code, el, rec.Body.String())
			continue
		}
		body := decode[versesBody](t, rec)
		if body.Provider != "bible-api" && body.Provider != "bolls.life" {
			t.Errorf("%-11s rv1960: provider %q", id, body.Provider)
		}
		if body.Version != "rv1960" || len(body.Verses) != topicTotals[id] {
			t.Errorf("%-11s rv1960: versión %q, %d versículos, se esperaban %d", id, body.Version, len(body.Verses), topicTotals[id])
		}
		if body.Attribution != "" {
			t.Errorf("%-11s rv1960: lleva atribución", id)
		}
		for _, v := range body.Verses {
			if strings.TrimSpace(v.Text) == "" || strings.ContainsAny(v.Text, "<>") {
				t.Errorf("%-11s rv1960: %s %d:%d sin texto limpio", id, v.Book, v.Chapter, v.Verse)
			}
		}
		providers[body.Provider]++
		t.Logf("%-11s rv1960: 200 provider=%s versículos=%d en %v", id, body.Provider, len(body.Verses), el)
	}
	t.Logf("LT-4: rv1960 por proveedor %v; %d peticiones a bolls.life", providers, requests.count(bollsRoute))
}

// liveNVI is the nvi half of LT-4 (§14.6.3, D40), which needs no key: every
// topic → 200 from any provider of nvi, with the attribution, the verses of the
// catalog and clean texts that do not start with a number. The provider is
// spanish-bible-api, or bible-api if it has data again, and the attribution is
// always the line of D36. The requests to API Biblia en español have a limit,
// which the test checks before the first one and at the end.
func liveNVI(t *testing.T, cfg config.Config, catalog *topics.Catalog, router http.Handler, requests *requestCounter) {
	if !cfg.SpanishBibleActive() {
		t.Skip("nvi no tiene ningún respaldo activo con esta configuración")
	}
	spanishCost := 0
	for _, id := range topicIDs {
		topic, _ := catalog.Get(id)
		spanishCost += len(topic.References)
	}
	if spanishCost > spanishBudget {
		t.Fatalf("los 5 temas costarían %d peticiones a API Biblia en español; el presupuesto es %d", spanishCost, spanishBudget)
	}

	providers := map[string]int{}
	for _, id := range topicIDs {
		time.Sleep(nviPause)
		start := time.Now()
		rec := do(t, router, http.MethodGet, nviPath(id), "")
		el := time.Since(start).Round(time.Millisecond)
		if rec.Code == http.StatusBadGateway || rec.Code == http.StatusGatewayTimeout {
			code := "PROVIDER_ERROR"
			if rec.Code == http.StatusGatewayTimeout {
				code = "PROVIDER_TIMEOUT"
			}
			d := assertError(t, rec, rec.Code, code)
			fb, _ := d["fallback"].(map[string]any)
			if transientFallback(fb) {
				t.Skipf("%s: %d con el respaldo %v: no es una regresión; repita más tarde", id, rec.Code, fb)
			}
			t.Errorf("%-11s nvi:    %d en %v: %v", id, rec.Code, el, d)
			continue
		}
		if rec.Code != http.StatusOK {
			t.Errorf("%-11s nvi:    estado %d en %v: %s", id, rec.Code, el, rec.Body.String())
			continue
		}
		body := decode[versesBody](t, rec)
		switch body.Provider {
		case "bible-api", "spanish-bible-api":
		default:
			t.Errorf("%-11s nvi:    provider %q", id, body.Provider)
		}
		if body.Attribution != nviCredit {
			t.Errorf("%-11s nvi:    la atribución no es la línea fija de D36", id)
		}
		if got, want := tuplesOf(body.Verses), catalogTuples(t, catalog, id); body.Version != "nvi" || !reflect.DeepEqual(got, want) {
			t.Errorf("%-11s nvi:    versión %q, versículos %v; los del catálogo son %v", id, body.Version, got, want)
		}
		for _, v := range body.Verses {
			if problem := cleanProblem(v.Text); problem != "" || v.Version != "nvi" {
				t.Errorf("%-11s nvi:    %s %d:%d: %s (versión %q)", id, v.Book, v.Chapter, v.Verse, problem, v.Version)
			}
		}
		providers[body.Provider]++
		t.Logf("%-11s nvi:    200 provider=%s versículos=%d atribución=%d caracteres en %v",
			id, body.Provider, len(body.Verses), utf8.RuneCountInString(body.Attribution), el)
	}

	n := requests.count(spanishBibleRoute)
	if n > spanishBudget {
		t.Errorf("%d peticiones a API Biblia en español; el presupuesto es %d (D40)", n, spanishBudget)
	}
	t.Logf("LT-4: nvi por proveedor %v; %d peticiones a API Biblia en español", providers, n)
}

// transientFallback reports whether details.fallback is a failure that is not a
// regression (D40): 429, 5xx, network or timeout.
func transientFallback(fb map[string]any) bool {
	switch fb["reason"] {
	case "network", "timeout":
		return true
	case "upstream_status":
		status, _ := fb["upstreamStatus"].(float64)
		return status == http.StatusTooManyRequests || status >= 500
	}
	return false
}
