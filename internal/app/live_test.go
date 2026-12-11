//go:build live

// Opt-in end-to-end check against the real providers (docs/topics/plan.md
// §10.7.3, LT-4). It uses the network, so it only builds with the "live" tag
// and never runs with go test ./...:
//
//	go test -tags live -run Live -count=1 -v ./...
//
// The configuration comes from config.Load(), as in cmd/api, so the provider
// variables are honoured. Topics are requested one at a time, 250 ms apart.
// Only statuses, providers and verse counts are printed, never Bible text.
package app

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/topics"
)

const livePause = 250 * time.Millisecond

// LT-4: the 5 topics without version → 200 with the totals of §4.2 and a
// known provider; with nvi → 200 from Bible API, or 502 whose
// details.fallback says that bolls.life does not serve that version.
func TestLiveTopicsEndToEnd(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	t.Logf("Bible API %s (plazo %s); respaldo activo=%v %s (plazo %s)",
		cfg.BibleAPIBaseURL, cfg.BibleAPITimeout, cfg.FallbackEnabled, cfg.FallbackBaseURL, cfg.FallbackTimeout)
	catalog, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	router := NewRouter(Deps{Catalog: catalog, Topics: NewTopicsService(catalog, cfg)})

	providers := map[string]int{}
	for i, id := range topicIDs {
		if i > 0 {
			time.Sleep(livePause)
		}
		start := time.Now()
		rec := do(t, router, http.MethodGet, "/api/v1/topics/"+id+"/verses", "")
		el := time.Since(start).Round(time.Millisecond)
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

	nviOK, nviUnsupported := 0, 0
	for _, id := range topicIDs {
		time.Sleep(livePause)
		start := time.Now()
		rec := do(t, router, http.MethodGet, "/api/v1/topics/"+id+"/verses?version=nvi", "")
		el := time.Since(start).Round(time.Millisecond)
		switch rec.Code {
		case http.StatusOK:
			body := decode[versesBody](t, rec)
			if body.Provider != "bible-api" || len(body.Verses) != topicTotals[id] {
				t.Errorf("%-11s nvi: provider %q, %d versículos", id, body.Provider, len(body.Verses))
			}
			nviOK++
			t.Logf("%-11s nvi:    200 provider=%s versículos=%d en %v", id, body.Provider, len(body.Verses), el)
		case http.StatusBadGateway:
			d := assertError(t, rec, http.StatusBadGateway, "PROVIDER_ERROR")
			fb, hasFallback := d["fallback"].(map[string]any)
			switch {
			case cfg.FallbackEnabled && (!hasFallback || fb["provider"] != "bolls.life" || fb["reason"] != "unsupported_version"):
				t.Errorf("%-11s nvi: details %v", id, d)
			case !cfg.FallbackEnabled && hasFallback:
				t.Errorf("%-11s nvi: details.fallback con el respaldo desactivado: %v", id, d)
			default:
				nviUnsupported++
			}
			t.Logf("%-11s nvi:    502 reason=%v fallback=%v en %v", id, d["reason"], d["fallback"], el)
		default:
			t.Errorf("%-11s nvi: estado %d en %v: %s", id, rec.Code, el, rec.Body.String())
		}
	}
	t.Logf("LT-4: rv1960 por proveedor %v; nvi: %d con 200, %d con 502 documentado", providers, nviOK, nviUnsupported)
}
