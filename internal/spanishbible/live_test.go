//go:build live

// Opt-in check against the real API Biblia en español (docs/topics/plan.md
// §14.6.3, LT-6, decision D40). It uses the network, but no key, so anybody can
// run it. It only builds with the "live" tag and never runs with
// go test ./...:
//
//	go test -tags live -run Live -count=1 -p 1 -v ./...
//
// The configuration comes from config.Load(), as in cmd/api: with
// SPANISH_BIBLE_ENABLED or FALLBACK_ENABLED false, it skips. The API is one
// person's project, so the test makes 3 requests, 1 s apart, and no more. A
// 429, a 5xx, a network error or an expired deadline skips, because none of
// them is a regression. Anything else, such as a 404, a 422, a 3xx or an
// invalid payload, fails: the API changed, or withdrew the translation. It only
// prints statuses, latencies, cache headers, verse numbers and lengths: never
// Bible text.
package spanishbible

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/provider"
)

// livePause separates the requests (D40).
const livePause = time.Second

// entityPattern and cleanProblem say what clean means (L5–L7 and, for this API,
// no number at the start, D35), with the same expression as the live tests of
// the other providers.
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

// liveTransport notes the status, the latency and the cache headers of every
// answer, and in how many verses the number is still stuck to the text (D35).
// It hands the answer over untouched, and never prints its body.
type liveTransport struct {
	t        *testing.T
	requests int
}

func (l *liveTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	l.requests++
	start := time.Now()
	resp, err := http.DefaultTransport.RoundTrip(r)
	if err != nil {
		return nil, err
	}
	body, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewReader(body))
	l.t.Logf("%s → %d en %v; Cache-Control=%q Age=%q Vary=%q; número pegado: %s",
		r.URL.Path, resp.StatusCode, time.Since(start).Round(time.Millisecond),
		resp.Header.Get("Cache-Control"), resp.Header.Get("Age"), resp.Header.Get("Vary"), stuckNumbers(body))
	return resp, nil
}

// stuckNumbers says how many verses of an answer start with their own number.
func stuckNumbers(body []byte) string {
	var raws []rawVerse
	if json.Unmarshal(body, &raws) != nil {
		return "desconocido"
	}
	stuck := 0
	for _, r := range raws {
		if r.VerseNumber != nil && r.CleanText != nil &&
			leadingNumber.FindString(strings.TrimSpace(*r.CleanText)) == strconv.Itoa(*r.VerseNumber) {
			stuck++
		}
	}
	return fmt.Sprintf("%d de %d versículos", stuck, len(raws))
}

// stopOn ends the test on a failure: one that is not a regression skips, and
// any other one fails (D40). The errors of the client never carry text.
func stopOn(t *testing.T, what string, err error) {
	t.Helper()
	var perr *provider.Error
	if errors.As(err, &perr) {
		switch {
		case perr.Kind == provider.KindNetwork, perr.Kind == provider.KindTimeout,
			perr.Kind == provider.KindUpstreamStatus && (perr.UpstreamStatus == http.StatusTooManyRequests || perr.UpstreamStatus >= 500):
			t.Skipf("%s: %v: no es una regresión; repita más tarde", what, err)
		}
	}
	t.Fatalf("%s: %v: la API cambió o retiró esa traducción", what, err)
}

// LT-6: two references of the NVI and one of RVR1960, with the real client: the
// exact range, and clean texts that do not start with a number. The two texts
// of John 15:16 must differ: if they were the same, the API would be serving
// another translation as the NVI.
func TestLiveSpanishBible(t *testing.T) {
	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config: %v", err)
	}
	if !cfg.SpanishBibleActive() {
		t.Skip("API Biblia en español inactiva: FALLBACK_ENABLED o SPANISH_BIBLE_ENABLED es false")
	}
	t.Logf("API Biblia en español %s, plazo %s", cfg.SpanishBibleBaseURL, cfg.SpanishBibleTimeout)

	const rvr1960 = "RVR1960"
	passages := []struct {
		code, slug        string
		chapter, from, to int
	}{
		{translationNVI, "juan", 15, 16, 16},
		{translationNVI, "salmos", 42, 1, 2},
		{rvr1960, "juan", 15, 16, 16},
	}
	c := NewClient(cfg.SpanishBibleBaseURL)
	transport := &liveTransport{t: t}
	c.http.Transport = transport

	john := map[string]string{} // John 15:16 in each translation
	for i, p := range passages {
		if i > 0 {
			time.Sleep(livePause)
		}
		book, ok := bible.BookBySlug(p.slug)
		if !ok {
			t.Fatalf("no está el libro %s", p.slug)
		}
		what := fmt.Sprintf("%s %s %d:%d-%d", p.code, book.Name, p.chapter, p.from, p.to)

		ctx, cancel := context.WithTimeout(context.Background(), cfg.SpanishBibleTimeout)
		var verses []provider.Verse
		if p.code == translationNVI {
			verses, err = c.Passage(ctx, bible.NVI, book, p.chapter, p.from, p.to)
		} else { // Passage only serves nvi (D42)
			verses, err = c.passage(ctx, p.code, book, p.chapter, p.from, p.to)
		}
		cancel()
		if err != nil {
			stopOn(t, what, err)
		}

		var got, want []int
		for n := p.from; n <= p.to; n++ {
			want = append(want, n)
		}
		length := 0
		for _, v := range verses {
			got = append(got, v.Number)
			length += utf8.RuneCountInString(v.Text)
			if problem := cleanProblem(v.Text); problem != "" {
				t.Errorf("%s: versículo %d: %s", what, v.Number, problem)
			}
			if p.slug == "juan" {
				john[p.code] = v.Text
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("%s: versículos %v, se esperaban %v", what, got, want)
		}
		t.Logf("%s: versículos %v, texto limpio, %d caracteres en total", what, got, length)
	}

	if john[translationNVI] == john[rvr1960] {
		t.Error("Juan 15:16 es igual en la NVI y en RVR1960: la API estaría sirviendo otra traducción como NVI")
	}
	if transport.requests != len(passages) {
		t.Errorf("%d peticiones, se esperaban %d (D40)", transport.requests, len(passages))
	}
	t.Logf("LT-6: %d peticiones a la API", transport.requests)
}
