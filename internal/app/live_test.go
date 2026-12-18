//go:build live

// Opt-in end-to-end check against the real providers (docs/topics/plan.md
// §10.7.3, LT-4). It uses the network, so it only builds with the "live" tag
// and never runs with go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// The configuration comes from config.Load(), as in cmd/api, so the provider
// variables are honoured. Topics are requested one at a time. bolls.life
// limits the rate (decision D16 of docs/topics/plan.md §11.3.3): every rv1960
// request, which may reach it, comes after a pause of 5 s, so it gets at most
// 5 requests; the nvi ones never reach it. A 502 whose details.fallback
// carries upstreamStatus 429 skips the test. Without YouVersion the nvi
// requests only reach Bible API and go 250 ms apart. With the operator's
// YOUVERSION_APP_KEY (§12.6.3, D30) they go 1 s apart and may reach
// YouVersion, at most 38 times; a 403 or a 429 of YouVersion skips the nvi
// half, and a 401 fails it. Only statuses, providers, verse counts and
// lengths are printed: never Bible text, the attribution or the key.
package app

import (
	"net/http"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/topics"
)

// livePause separates the nvi requests when they only reach Bible API.
const livePause = 250 * time.Millisecond

// yvPause separates the nvi requests when YouVersion is active (D30).
const yvPause = time.Second

// yvBudget is the most requests to YouVersion that LT-4 may make: the
// metadata and one per verse for each of the 5 topics (D21), without cache.
const yvBudget = 38

// yvKeyRejected, yvLicenseNotice and yvRateLimitNotice are the texts of LT-5
// (internal/youversion/live_test.go).
const yvKeyRejected = "YouVersion rechaza la clave (401)"

func yvLicenseNotice(bibleID int) string {
	return "licencia de la edición " + strconv.Itoa(bibleID) + " no aceptada en el Platform Portal (403)"
}

func yvRateLimitNotice(retryAfter int) string {
	if retryAfter <= 0 {
		return "YouVersion limita la tasa (429), sin Retry-After"
	}
	return "YouVersion limita la tasa (429): retryAfter " + strconv.Itoa(retryAfter) + " s"
}

// entityPattern and cleanProblem say what clean means (L5–L7), with the same
// expression as the live tests of bolls, bibleapi and youversion.
var entityPattern = regexp.MustCompile(`&[A-Za-z#]`)

func cleanProblem(s string) string {
	switch {
	case s == "":
		return "texto vacío"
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

// bollsPause comes before every request that may reach bolls.life (D16).
const bollsPause = 5 * time.Second

// rateLimitNotice is the reason of the skip after a 429 (D16).
const rateLimitNotice = "bolls.life limita la tasa (429): espere unos 5 minutos y repita"

// rateLimited is set by the first 429: the later tests skip without requests.
var rateLimited bool

// LT-4: the 5 topics without version → 200 with the totals of §4.2 and a
// known provider; with nvi, the subtest "nvi" (liveNVI).
func TestLiveTopicsEndToEnd(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err) // config errors never show the key
	}
	t.Logf("Bible API %s (plazo %s); respaldo activo=%v %s (plazo %s)",
		cfg.BibleAPIBaseURL, cfg.BibleAPITimeout, cfg.FallbackEnabled, cfg.FallbackBaseURL, cfg.FallbackTimeout)
	if cfg.YouVersionActive() {
		t.Logf("YouVersion activo: %s, edición %d (plazo %s)", cfg.YouVersionBaseURL, cfg.YouVersionBibleID, cfg.YouVersionTimeout)
	} else {
		t.Logf("YouVersion inactivo: %s", cfg.YouVersionOffReason())
	}
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Deps{Catalog: catalog, Topics: NewTopicsService(catalog, cfg)})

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
		for _, v := range body.Verses {
			if strings.TrimSpace(v.Text) == "" || strings.ContainsAny(v.Text, "<>") {
				t.Errorf("%-11s rv1960: %s %d:%d sin texto limpio", id, v.Book, v.Chapter, v.Verse)
			}
		}
		providers[body.Provider]++
		t.Logf("%-11s rv1960: 200 provider=%s versículos=%d en %v", id, body.Provider, len(body.Verses), el)
	}

	t.Logf("LT-4: rv1960 por proveedor %v", providers)

	t.Run("nvi", func(t *testing.T) { liveNVI(t, cfg, catalog, router) })
}

// liveNVI is the nvi half of LT-4, a subtest so that a skip of YouVersion
// does not hide the rv1960 half.
//
// Without YouVersion (no key, YOUVERSION_ENABLED=false or
// FALLBACK_ENABLED=false), as before: 200 from Bible API, or the documented
// 502 (fallback.reason unsupported_version, or no fallback at all).
//
// With YouVersion active (§12.6.3, D30): the topics 1 s apart; 200 from
// youversion with a non-empty attribution, the verses of the catalog and clean
// text, or 200 from bible-api if Bible API has data again. A 403 or a 429 of
// YouVersion skips the topics left, without requests; a 401 fails. The
// requests to YouVersion are at most the metadata and one per verse of each
// topic, 38, fewer with its cache: the test checks that before the first one.
func liveNVI(t *testing.T, cfg config.Config, catalog *topics.Catalog, router http.Handler) {
	yv := cfg.YouVersionActive()
	pause := livePause
	if yv {
		pause = yvPause
		cost := 0
		for _, id := range topicIDs {
			cost += 1 + len(catalogTuples(t, catalog, id))
		}
		if cost > yvBudget {
			t.Fatalf("los 5 temas costarían %d peticiones a YouVersion; el presupuesto es %d (D30)", cost, yvBudget)
		}
	}

	counts := map[string]int{}
	for _, id := range topicIDs {
		time.Sleep(pause)
		start := time.Now()
		rec := do(t, router, http.MethodGet, "/api/v1/topics/"+id+"/verses?version=nvi", "")
		el := time.Since(start).Round(time.Millisecond)
		switch rec.Code {
		case http.StatusOK:
			body := decode[versesBody](t, rec)
			switch {
			case body.Provider == "bible-api":
				if len(body.Verses) != topicTotals[id] || body.Attribution != "" {
					t.Errorf("%-11s nvi: %d versículos, atribución de %d caracteres", id, len(body.Verses), len(body.Attribution))
				}
			case yv && body.Provider == "youversion":
				if body.Attribution == "" {
					t.Errorf("%-11s nvi: sin atribución", id)
				}
				if got, want := tuplesOf(body.Verses), catalogTuples(t, catalog, id); !reflect.DeepEqual(got, want) {
					t.Errorf("%-11s nvi: los versículos %v no son los del catálogo %v", id, got, want)
				}
				for _, v := range body.Verses {
					if p := cleanProblem(v.Text); p != "" || v.Version != "nvi" {
						t.Errorf("%-11s nvi: %s %d:%d: %s (versión %q)", id, v.Book, v.Chapter, v.Verse, p, v.Version)
					}
				}
			default:
				t.Errorf("%-11s nvi: provider %q", id, body.Provider)
			}
			counts["200 "+body.Provider]++
			t.Logf("%-11s nvi:    200 provider=%s versículos=%d atribución=%d caracteres en %v",
				id, body.Provider, len(body.Verses), utf8.RuneCountInString(body.Attribution), el)
		case http.StatusBadGateway:
			d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
			t.Logf("%-11s nvi:    502 reason=%v fallback=%v en %v", id, d["reason"], d["fallback"], el)
			fb, hasFallback := d["fallback"].(map[string]any)
			switch {
			case yv && hasFallback && fb["provider"] == "youversion":
				switch fb["upstreamStatus"] {
				case float64(http.StatusForbidden):
					t.Skip(yvLicenseNotice(cfg.YouVersionBibleID))
				case float64(http.StatusTooManyRequests):
					ra, _ := fb["retryAfter"].(float64)
					t.Skip(yvRateLimitNotice(int(ra)))
				case float64(http.StatusUnauthorized):
					t.Fatal(yvKeyRejected)
				}
				// A verse that the edition does not have on its own gives 404,
				// and one joined to another gives invalid_payload: the remedy
				// is to adjust the catalog (§4.2, §5.3).
				t.Errorf("%-11s nvi: falla YouVersion: %v", id, fb)
			case yv:
				t.Errorf("%-11s nvi: details %v, se esperaba el respaldo youversion", id, d)
			case cfg.FallbackEnabled && (!hasFallback || fb["provider"] != "bolls.life" || fb["reason"] != "unsupported_version"):
				t.Errorf("%-11s nvi: details %v", id, d)
			case !cfg.FallbackEnabled && hasFallback:
				t.Errorf("%-11s nvi: details.fallback con el respaldo desactivado: %v", id, d)
			default:
				counts["502 documentado"]++
			}
		default:
			t.Errorf("%-11s nvi: estado %d en %v: %s", id, rec.Code, el, rec.Body.String())
		}
	}
	t.Logf("LT-4: nvi %v", counts)
}
