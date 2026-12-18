//go:build live

// Opt-in check against the real YouVersion Platform (docs/topics/plan.md
// §12.6.3, LT-5, decision D30). It uses the network and the operator's App
// Key, so it only builds with the "live" tag and never runs with
// go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// The configuration comes from config.Load(), as in cmd/api: without
// YOUVERSION_APP_KEY, or with YOUVERSION_ENABLED or FALLBACK_ENABLED false, it
// skips. It makes 2 requests, 1 s apart: the metadata of the configured edition
// (Attribution) and Juan 15:16 (Passage). A 403 (the license of the edition is
// not accepted yet) or a 429 skips; a 401 fails. It only prints statuses,
// latencies, cache headers and lengths: never Bible text, the attribution or
// the key.
package youversion

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
)

// livePause separates the two requests (D30).
const livePause = time.Second

// keyRejected is the failure of a 401: it never shows the key.
const keyRejected = "YouVersion rechaza la clave (401)"

// licenseNotice is the reason of the skip after a 403; LT-4 uses the same text.
func licenseNotice(bibleID int) string {
	return fmt.Sprintf("licencia de la edición %d no aceptada en el Platform Portal (403)", bibleID)
}

// rateLimitNotice is the reason of the skip after a 429; LT-4 uses the same text.
func rateLimitNotice(retryAfter int) string {
	if retryAfter <= 0 {
		return "YouVersion limita la tasa (429), sin Retry-After"
	}
	return fmt.Sprintf("YouVersion limita la tasa (429): retryAfter %d s", retryAfter)
}

// entityPattern and cleanProblem say what clean means (L5–L7), with the same
// expression as the live tests of bolls and bibleapi.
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

// attributionField says which field of the metadata gave the attribution
// (D22), from the body that the observe hook kept.
func attributionField(body []byte) string {
	var raw rawBible
	if json.Unmarshal(body, &raw) != nil {
		return "desconocido"
	}
	if raw.Copyright != nil && strings.TrimSpace(*raw.Copyright) != "" {
		return "copyright"
	}
	return "promotional_content"
}

// stopOn ends the test on a failure of YouVersion: a 403 or a 429 skips, a
// 401 or anything else fails. The error never carries text or the key
// (U-YV-10).
func stopOn(t *testing.T, bibleID int, what string, err error) {
	t.Helper()
	var perr *provider.Error
	if errors.As(err, &perr) && perr.Kind == provider.KindUpstreamStatus {
		switch perr.UpstreamStatus {
		case http.StatusForbidden:
			t.Skip(licenseNotice(bibleID))
		case http.StatusTooManyRequests:
			t.Skip(rateLimitNotice(int((perr.RetryAfter + time.Second - 1) / time.Second)))
		case http.StatusUnauthorized:
			t.Fatal(keyRejected)
		}
	}
	t.Fatalf("%s: %v", what, err)
}

// LT-5: the metadata and one verse of the configured edition, with the real
// client: a usable attribution, and a clean text that does not start with the
// verse number (if it did, the text format would mark verses and D21 would
// need a review). It notes the status, the latency and the cache headers of
// each response, through the observe hook of the client.
func TestLiveYouVersion(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err) // config errors never show the key
	}
	if !cfg.YouVersionActive() {
		t.Skipf("YouVersion inactivo: %s", cfg.YouVersionOffReason())
	}
	t.Logf("YouVersion %s, edición %d, plazo %s", cfg.YouVersionBaseURL, cfg.YouVersionBibleID, cfg.YouVersionTimeout)

	c := NewClient(Options{BaseURL: cfg.YouVersionBaseURL, BibleID: cfg.YouVersionBibleID, Key: cfg.YouVersionAppKey})
	metadataPath := "/v1/bibles/" + strconv.Itoa(cfg.YouVersionBibleID)
	var metadata []byte
	c.observe = func(o observed) {
		t.Logf("%s → %d en %v; Cache-Control=%q Age=%q Vary=%q", o.path, o.status, o.latency.Round(time.Millisecond),
			o.header.Get("Cache-Control"), o.header.Get("Age"), o.header.Get("Vary"))
		if o.path == metadataPath {
			metadata = o.body
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.YouVersionTimeout)
	attribution, err := c.Attribution(ctx, bible.NVI)
	cancel()
	if err != nil {
		stopOn(t, cfg.YouVersionBibleID, "metadatos", err)
	}
	t.Logf("atribución: campo %s, %d caracteres", attributionField(metadata), utf8.RuneCountInString(attribution))
	if p := cleanProblem(attribution); p != "" {
		t.Errorf("la atribución no es utilizable: %s", p)
	}

	time.Sleep(livePause)
	juan, ok := bible.BookBySlug("juan")
	if !ok {
		t.Fatal("no está el libro juan")
	}
	ctx, cancel = context.WithTimeout(context.Background(), cfg.YouVersionTimeout)
	verses, err := c.Passage(ctx, bible.NVI, juan, 15, 16, 16)
	cancel()
	if err != nil {
		stopOn(t, cfg.YouVersionBibleID, "Juan 15:16", err)
	}
	if len(verses) != 1 || verses[0].Number != 16 {
		t.Fatalf("Juan 15:16: %d versículos", len(verses))
	}
	text := verses[0].Text
	if p := cleanProblem(text); p != "" {
		t.Errorf("Juan 15:16: %s", p)
	}
	if strings.HasPrefix(text, "16 ") {
		t.Error("Juan 15:16 empieza por el número del versículo: el formato texto marca versículos; revisar D21")
	}
	t.Logf("Juan 15:16: texto limpio, %d caracteres", utf8.RuneCountInString(text))
}
