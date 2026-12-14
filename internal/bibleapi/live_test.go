//go:build live

// Opt-in check against the real Bible API (docs/topics/plan.md §10.7.3,
// LT-3). It uses the network, so it only builds with the "live" tag and never
// runs with go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// BIBLE_API_BASE_URL is honoured (config.Load). Requests go one at a time,
// 250 ms apart. Only references, verse counts and lengths are printed, never
// the text of a verse.
package bibleapi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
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

const (
	livePause       = 250 * time.Millisecond
	liveCallTimeout = 20 * time.Second
)

// entityPattern is the start of an HTML character reference, with or without
// ";": the definition of rule L7 (docs/topics/plan.md §10.5 and §11.7), the
// same as in internal/bolls, so that "clean" means the same everywhere.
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

// noData reports the answer of a host without data: an empty array or an
// empty body (the situation of 2026-12-09).
func noData(err error) bool {
	var perr *provider.Error
	return errors.As(err, &perr) && perr.Kind == provider.KindInvalidPayload && perr.Err != nil &&
		(perr.Err.Error() == "no verses" || perr.Err.Error() == "empty body")
}

// LT-3: the 20 references in rv1960 and in nvi. If every call finds no data
// the test is skipped; otherwise every call must succeed with the exact range
// and clean text, and both versions must give the same verse numbers.
func TestLiveBibleAPI(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	t.Logf("Bible API en %s", cfg.BibleAPIBaseURL)
	c := NewClient(cfg.BibleAPIBaseURL, &http.Client{})
	cat, err := topics.LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}

	type call struct {
		label   string
		numbers []int
		err     error
	}
	versions := []bible.Version{bible.RV1960, bible.NVI}
	calls := map[bible.Version][]call{}
	total, empty := 0, 0
	for _, v := range versions {
		for _, tp := range cat.All() {
			for _, r := range tp.References {
				if total > 0 {
					time.Sleep(livePause)
				}
				total++
				label := fmt.Sprintf("%-6s %-11s %s %d:%d-%d", v, tp.ID, r.Book.Slug, r.Chapter, r.From, r.To)
				ctx, cancel := context.WithTimeout(context.Background(), liveCallTimeout)
				got, err := c.Passage(ctx, v, r.Book, r.Chapter, r.From, r.To)
				cancel()
				cl := call{label: label, err: err}
				if err != nil {
					if noData(err) {
						empty++
					}
					t.Logf("%s: %v", label, err)
				} else {
					lengths := make([]int, len(got))
					for j, vv := range got {
						cl.numbers = append(cl.numbers, vv.Number)
						lengths[j] = utf8.RuneCountInString(vv.Text)
						if p := cleanProblem(vv.Text); p != "" {
							cl.err = fmt.Errorf("versículo %d: %s", vv.Number, p)
						}
					}
					if len(got) != r.To-r.From+1 {
						cl.err = fmt.Errorf("%d versículos, se esperaban %d", len(got), r.To-r.From+1)
					}
					t.Logf("%s: %d versículos, longitudes %v", label, len(got), lengths)
				}
				calls[v] = append(calls[v], cl)
			}
		}
	}

	if empty == total {
		t.Skipf("Bible API sin datos (situación del 2026-12-09): %d/%d llamadas sin datos", empty, total)
	}
	good := 0
	for _, v := range versions {
		for _, cl := range calls[v] {
			if cl.err != nil {
				t.Errorf("%s: %v", cl.label, cl.err)
			} else {
				good++
			}
		}
	}
	for i := range calls[bible.RV1960] {
		a, b := calls[bible.RV1960][i], calls[bible.NVI][i]
		if a.err == nil && b.err == nil && !reflect.DeepEqual(a.numbers, b.numbers) {
			t.Errorf("%s: versículos %v en rv1960 y %v en nvi", a.label, a.numbers, b.numbers)
		}
	}
	t.Logf("LT-3: %d/%d llamadas correctas, %d sin datos", good, total, empty)
}
