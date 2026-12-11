//go:build live

// Opt-in checks against the real bolls.life (docs/topics/plan.md §10.7.3,
// LT-1 and LT-2). They use the network, so they only build with the "live"
// tag and never run with go test ./...:
//
//	go test -tags live -run Live -count=1 -v ./...
//
// FALLBACK_BASE_URL is honoured (config.Load). Requests go one at a time,
// 250 ms apart. Only references, verse counts and lengths are printed, never
// the text of a verse.
package bolls

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/topics"
)

// livePause separates two requests to the real provider.
const livePause = 250 * time.Millisecond

// liveCallTimeout bounds one request (the client has no timeout of its own).
const liveCallTimeout = 20 * time.Second

type liveRef struct {
	topic string
	ref   topics.Reference
}

func (r liveRef) String() string {
	return fmt.Sprintf("%-11s %s %d:%d-%d", r.topic, r.ref.Book.Slug, r.ref.Chapter, r.ref.From, r.ref.To)
}

// liveRefs lists the 20 references of the catalog, in catalog order.
func liveRefs(t *testing.T) []liveRef {
	t.Helper()
	cat, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var out []liveRef
	for _, tp := range cat.All() {
		for _, r := range tp.References {
			out = append(out, liveRef{topic: tp.ID, ref: r})
		}
	}
	return out
}

func liveClient(t *testing.T) *Client {
	t.Helper()
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	t.Logf("bolls.life en %s", cfg.FallbackBaseURL)
	return NewClient(cfg.FallbackBaseURL, nil)
}

var entityPattern = regexp.MustCompile(`&[#A-Za-z0-9]+;`)

// cleanProblem says why a returned text is not clean, without quoting it.
func cleanProblem(s string) string {
	switch {
	case s == "":
		return "texto vacío"
	case strings.ContainsAny(s, "<>"):
		return "contiene < o >"
	case entityPattern.MatchString(s):
		return "contiene una entidad HTML"
	case strings.Join(strings.Fields(s), " ") != s:
		return "espacios sin normalizar"
	}
	return ""
}

// LT-1: the 20 references in rv1960 with the real client: no error, exact
// range and clean, non-empty text in every verse.
func TestLiveBollsRV1960(t *testing.T) {
	c := liveClient(t)
	refs := liveRefs(t)
	good, verses := 0, 0
	for i, lr := range refs {
		if i > 0 {
			time.Sleep(livePause)
		}
		r := lr.ref
		ctx, cancel := context.WithTimeout(context.Background(), liveCallTimeout)
		got, err := c.Passage(ctx, bible.RV1960, r.Book, r.Chapter, r.From, r.To)
		cancel()
		if err != nil {
			t.Errorf("%s: %v", lr, err)
			continue
		}
		ok := len(got) == r.To-r.From+1
		if !ok {
			t.Errorf("%s: %d versículos, se esperaban %d", lr, len(got), r.To-r.From+1)
		}
		lengths := make([]int, len(got))
		for j, v := range got {
			lengths[j] = utf8.RuneCountInString(v.Text)
			if v.Number != r.From+j {
				t.Errorf("%s: posición %d con el versículo %d", lr, j, v.Number)
				ok = false
			}
			if p := cleanProblem(v.Text); p != "" {
				t.Errorf("%s: versículo %d: %s", lr, v.Number, p)
				ok = false
			}
		}
		t.Logf("%s: %d versículos, longitudes %v", lr, len(got), lengths)
		if ok {
			good++
			verses += len(got)
		}
	}
	t.Logf("LT-1: %d/%d referencias correctas en rv1960, %d versículos", good, len(refs), verses)
}

// LT-2: witness of the withdrawn NVI (§10.2, finding 6). The 20 references
// are asked with the code "NVI" through the internal passage function, so
// the version map of D4 is bypassed; every one must be rejected because of
// the <a> tag of the withdrawal notice.
func TestLiveBollsNVIWithdrawn(t *testing.T) {
	c := liveClient(t)
	refs := liveRefs(t)
	rejected := 0
	for i, lr := range refs {
		if i > 0 {
			time.Sleep(livePause)
		}
		r := lr.ref
		ctx, cancel := context.WithTimeout(context.Background(), liveCallTimeout)
		got, err := c.passage(ctx, "NVI", r.Book, r.Chapter, r.From, r.To)
		cancel()
		var perr *provider.Error
		var tag *tagError
		switch {
		case err == nil:
			t.Errorf("%s: %d versículos aceptados. bolls.life vuelve a servir NVI: revisar D4 de docs/topics/plan.md §10.3", lr, len(got))
		case errors.As(err, &perr) && perr.Kind == provider.KindInvalidPayload && errors.As(err, &tag) && tag.Tag == "a":
			rejected++
			t.Logf("%s: invalid_payload (etiqueta <a> del aviso)", lr)
		default:
			t.Errorf("%s: %v; se esperaba invalid_payload por la etiqueta <a>", lr, err)
		}
	}
	t.Logf("LT-2: %d/%d referencias NVI rechazadas por el aviso de traducción retirada", rejected, len(refs))
}
