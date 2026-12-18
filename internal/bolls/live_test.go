//go:build live

// Opt-in checks against the real bolls.life (docs/topics/plan.md §10.7.3 and
// §11.5.3, LT-1 and LT-2). They use the network, so they only build with the
// "live" tag and never run with go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// FALLBACK_BASE_URL is honoured (config.Load). bolls.life limits the rate
// (decision D16 of §11.3.3), so each test makes a single request, with all 20
// references of the catalog in one batch, after a pause of 5 s; nothing runs
// in parallel. A 429 skips the test, and the later tests of the package skip
// without making requests. Only references, verse counts and lengths are
// printed, never the text of a verse.
package bolls

import (
	"context"
	"errors"
	"fmt"
	"net/http"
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

// bollsPause comes before every request to bolls.life (D16).
const bollsPause = 5 * time.Second

// liveCallTimeout bounds one request (the client has no timeout of its own).
const liveCallTimeout = 20 * time.Second

// rateLimitNotice is the reason of the skip after a 429 (D16).
const rateLimitNotice = "bolls.life limita la tasa (429): espere unos 5 minutos y repita"

// rateLimited is set by the first 429: the later tests skip without requests.
var rateLimited bool

type liveRef struct {
	topic string
	ref   topics.Reference
}

func (r liveRef) String() string {
	return fmt.Sprintf("%-11s %s %d:%d-%d", r.topic, r.ref.Book.Slug, r.ref.Chapter, r.ref.From, r.ref.To)
}

// liveRefs lists the 20 references of the catalog, in catalog order, and
// the same references as one batch.
func liveRefs(t *testing.T) ([]liveRef, []provider.Ref) {
	t.Helper()
	cat, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	var out []liveRef
	var batch []provider.Ref
	for _, tp := range cat.All() {
		for _, r := range tp.References {
			out = append(out, liveRef{topic: tp.ID, ref: r})
			batch = append(batch, provider.Ref(r))
		}
	}
	return out, batch
}

// bollsRequest makes one request to bolls.life through call: it skips if an
// earlier request got a 429, pauses bollsPause, and skips on a 429.
func bollsRequest(t *testing.T, call func(context.Context) ([][]provider.Verse, error)) ([][]provider.Verse, error) {
	t.Helper()
	if rateLimited {
		t.Skip(rateLimitNotice)
	}
	time.Sleep(bollsPause)
	ctx, cancel := context.WithTimeout(context.Background(), liveCallTimeout)
	defer cancel()
	got, err := call(ctx)
	var perr *provider.Error
	if errors.As(err, &perr) && perr.Kind == provider.KindUpstreamStatus && perr.UpstreamStatus == http.StatusTooManyRequests {
		rateLimited = true
		t.Skip(rateLimitNotice)
	}
	return got, err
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

// entityPattern is the start of an HTML character reference, with or without
// ";": the definition of rule L7 (docs/topics/plan.md §10.5 and §11.7), the
// same as in provider.PlainText and in internal/bibleapi, so that "clean"
// means the same everywhere.
var entityPattern = regexp.MustCompile(`&[A-Za-z#]`)

// cleanProblem says why a returned text is not clean, without quoting it.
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

// LT-1: the 20 references in rv1960 with the real client, in one batch (one
// request): no error, exact range and clean, non-empty text in every verse.
func TestLiveBollsRV1960(t *testing.T) {
	c := liveClient(t)
	refs, batch := liveRefs(t)
	got, err := bollsRequest(t, func(ctx context.Context) ([][]provider.Verse, error) {
		return c.Passages(ctx, bible.RV1960, batch)
	})
	if err != nil {
		t.Fatalf("lote de %d referencias en rv1960 (1 petición): %v", len(batch), err)
	}
	if len(got) != len(refs) {
		t.Fatalf("%d resultados para %d referencias", len(got), len(refs))
	}
	good, verses := 0, 0
	for i, lr := range refs {
		r, vs := lr.ref, got[i]
		ok := len(vs) == r.To-r.From+1
		if !ok {
			t.Errorf("%s: %d versículos, se esperaban %d", lr, len(vs), r.To-r.From+1)
		}
		lengths := make([]int, len(vs))
		for j, v := range vs {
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
		t.Logf("%s: %d versículos, longitudes %v", lr, len(vs), lengths)
		if ok {
			good++
			verses += len(vs)
		}
	}
	t.Logf("LT-1: %d/%d referencias correctas en rv1960, %d versículos, en 1 petición", good, len(refs), verses)
}

// LT-2: witness of the withdrawn NVI (§10.2, finding 6), in one request. The
// 20 references are asked with the code "NVI" through the internal passages
// function, so the version map of D4 is bypassed; the batch must be rejected
// because of the <a> tag of the withdrawal notice.
func TestLiveBollsNVIWithdrawn(t *testing.T) {
	c := liveClient(t)
	_, batch := liveRefs(t)
	got, err := bollsRequest(t, func(ctx context.Context) ([][]provider.Verse, error) {
		return c.passages(ctx, "NVI", batch)
	})
	var perr *provider.Error
	var tag *tagError
	switch {
	case err == nil:
		n := 0
		for _, vs := range got {
			n += len(vs)
		}
		t.Errorf("%d versículos NVI aceptados. bolls.life vuelve a servir NVI: revisar D4 de docs/topics/plan.md §10.3", n)
	case errors.As(err, &perr) && perr.Kind == provider.KindInvalidPayload && errors.As(err, &tag) && tag.Tag == "a":
		t.Logf("LT-2: lote NVI de %d referencias (1 petición) rechazado: invalid_payload por la etiqueta <a> del aviso (%s)", len(batch), perr.Ref)
	default:
		t.Errorf("lote NVI: %v; se esperaba invalid_payload por la etiqueta <a>", err)
	}
}
