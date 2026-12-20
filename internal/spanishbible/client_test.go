package spanishbible

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// TestMain hides CloseIdleConnections of the default transport, which every
// httptest.Server.Close calls. The connection of an answer without a body is
// idle for an instant before the client gets that answer, so another test that
// closed its server at that instant would break it, with a network error.
func TestMain(m *testing.M) {
	http.DefaultTransport = struct{ http.RoundTripper }{http.DefaultTransport}
	os.Exit(m.Run())
}

// witness is put in the bodies: it must never reach an error message.
const witness = "cuerpo-testigo"

// request is what the test server saw of one request.
type request struct {
	method, uri string
	header      http.Header
	body        string
}

// server is an API Biblia en español for one test. It records every request
// and the largest number of requests in flight at once.
type server struct {
	*httptest.Server
	mu          sync.Mutex
	reqs        []request
	inFlight    int
	maxInFlight int
}

func newServer(t *testing.T, h http.HandlerFunc) *server {
	t.Helper()
	s := &server{}
	s.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		s.mu.Lock()
		s.reqs = append(s.reqs, request{r.Method, r.URL.RequestURI(), r.Header.Clone(), string(body)})
		s.inFlight++
		s.maxInFlight = max(s.maxInFlight, s.inFlight)
		s.mu.Unlock()
		defer func() {
			s.mu.Lock()
			s.inFlight--
			s.mu.Unlock()
		}()
		h(w, r)
	}))
	t.Cleanup(s.Close)
	return s
}

func (s *server) requests() []request {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.reqs)
}

func (s *server) count() int { return len(s.requests()) }

// newClient is NewClient plus a check that no test can skip: every call gives
// its turn back, also when it fails.
func newClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c := NewClient(baseURL)
	t.Cleanup(func() {
		if n := len(c.turns); n != 0 {
			t.Errorf("%d turns were not given back", n)
		}
	})
	return c
}

// fakeClock is the clock of the pause and the cache in the tests.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{t: time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)} }

func (c *fakeClock) now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.t
}

func (c *fakeClock) advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.t = c.t.Add(d)
}

func writeJSON(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// item is a valid element of the answer for verse n of a chapter of bookID
// ("spa-NVI:John"), with cleanText as it is given.
func item(bookID string, chapter, n int, cleanText string) map[string]any {
	chapterID := fmt.Sprintf("%s.%d", bookID, chapter)
	return map[string]any{
		"id": fmt.Sprintf("%s.%d", chapterID, n), "reference": fmt.Sprintf("Libro %d:%d", chapter, n),
		"chapterId": chapterID, "chapterNumber": chapter, "verseNumber": n, "text": "", "cleanText": cleanText,
	}
}

// with returns a copy of it with one field changed; a nil value is a null.
func with(it map[string]any, field string, value any) map[string]any {
	out := maps.Clone(it)
	out[field] = value
	return out
}

func without(it map[string]any, field string) map[string]any {
	out := maps.Clone(it)
	delete(out, field)
	return out
}

func answer(items ...map[string]any) string {
	b, err := json.Marshal(append([]map[string]any{}, items...))
	if err != nil {
		panic(err)
	}
	return string(b)
}

// cor11 is an answer with those verses of 1 Corintios 11, each with the number
// stuck to a text of its own.
func cor11(numbers ...int) string {
	items := make([]map[string]any, len(numbers))
	for i, n := range numbers {
		items[i] = item("spa-NVI:1Cor", 11, n, fmt.Sprintf("%dTexto %d", n, n))
	}
	return answer(items...)
}

// echo is a valid answer to the request of uri.
func echo(uri string) string {
	_, rest, _ := strings.Cut(uri, "/api/books/")
	bookID, rest, _ := strings.Cut(rest, "/verses/")
	var chapter, from, to int
	if _, err := fmt.Sscanf(rest, "%d:%d-%d", &chapter, &from, &to); err != nil {
		return fmt.Sprintf("%q", err)
	}
	var items []map[string]any
	for n := from; n <= to; n++ {
		items = append(items, item(bookID, chapter, n, fmt.Sprintf("%dTexto %d:%d", n, chapter, n)))
	}
	return answer(items...)
}

// echoHandler answers every request with its verses and those headers.
func echoHandler(headers ...string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		for i := 0; i < len(headers); i += 2 {
			w.Header().Set(headers[i], headers[i+1])
		}
		writeJSON(w, http.StatusOK, echo(r.URL.RequestURI()))
	}
}

func book(t *testing.T, slug string) bible.Book {
	t.Helper()
	b, ok := bible.BookBySlug(slug)
	if !ok {
		t.Fatalf("no book %s", slug)
	}
	return b
}

// ref is a reference of the tests: slug chapter:from-to.
type ref struct {
	slug              string
	chapter, from, to int
}

var (
	juan  = ref{"juan", 15, 16, 16}
	cor   = ref{"1-corintios", 11, 23, 26}
	lucas = ref{"lucas", 22, 19, 20}
)

// get asks c for r, with a watchdog deadline (R3) that no test reaches.
func get(t *testing.T, c *Client, r ref) ([]provider.Verse, error) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return c.Passage(ctx, bible.NVI, book(t, r.slug), r.chapter, r.from, r.to)
}

// getBody asks for r to a server that always answers 200 with body.
func getBody(t *testing.T, r ref, body string) ([]provider.Verse, error) {
	t.Helper()
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, body) })
	return get(t, newClient(t, srv.URL), r)
}

// checkErr checks the class of a failure and U-SB-13: it is a *provider.Error
// of this provider, with its reference, and without any text or body in it.
func checkErr(t *testing.T, name string, err error, kind provider.Kind, status int) *provider.Error {
	t.Helper()
	var perr *provider.Error
	if !errors.As(err, &perr) {
		t.Fatalf("%s: error %v (%T), want a *provider.Error", name, err, err)
	}
	if perr.Provider != "spanish-bible-api" || perr.Kind != kind || perr.UpstreamStatus != status || !strings.HasPrefix(perr.Ref, "spa-NVI:") {
		t.Errorf("%s: %+v; want %s, status %d", name, perr, kind, status)
	}
	for _, bad := range []string{"Texto", witness} {
		if strings.Contains(err.Error(), bad) {
			t.Errorf("%s: the error contains %q: %v", name, bad, err)
		}
	}
	return perr
}

// checkInvalid asks for r to a server that answers body: invalid_payload.
func checkInvalid(t *testing.T, name string, r ref, body string) {
	t.Helper()
	got, err := getBody(t, r, body)
	if err == nil {
		t.Errorf("%s: %v; want invalid_payload", name, got)
		return
	}
	checkErr(t, name, err, provider.KindInvalidPayload, 0)
}

// U-SB-1: one GET per reference, to a base URL that has a path.
func TestRequest(t *testing.T) {
	t.Parallel()
	srv := newServer(t, echoHandler())
	cases := []struct {
		ref    ref
		uri    string
		verses []provider.Verse
	}{
		{cor, "/dev/api/books/spa-NVI:1Cor/verses/11:23-26?version=NVI", []provider.Verse{
			{Number: 23, Text: "Texto 11:23"}, {Number: 24, Text: "Texto 11:24"},
			{Number: 25, Text: "Texto 11:25"}, {Number: 26, Text: "Texto 11:26"},
		}},
		// A single verse goes with its end too: "15:16" alone would be the rest of
		// the chapter.
		{juan, "/dev/api/books/spa-NVI:John/verses/15:16-16?version=NVI", []provider.Verse{{Number: 16, Text: "Texto 15:16"}}},
	}
	sent := 0
	for _, base := range []string{srv.URL + "/dev", srv.URL + "/dev/"} {
		c := newClient(t, base)
		for _, tc := range cases {
			got, err := get(t, c, tc.ref)
			if err != nil || !slices.Equal(got, tc.verses) {
				t.Errorf("%s: %v, %v; want %v", tc.uri, got, err, tc.verses)
			}
			sent++
			reqs := srv.requests()
			if len(reqs) != sent {
				t.Fatalf("%s: %d requests so far, want %d", tc.uri, len(reqs), sent)
			}
			r := reqs[sent-1]
			if r.method != http.MethodGet || r.uri != tc.uri || r.body != "" {
				t.Errorf("request %s %s, body %q; want GET %s without a body", r.method, r.uri, r.body, tc.uri)
			}
			if r.header.Get("Accept") != "application/json" || r.header.Get("User-Agent") != "innovasis-bible-api" {
				t.Errorf("%s: headers %v", tc.uri, r.header)
			}
			for name := range r.header { // no key of another provider, for example
				if !slices.Contains([]string{"Accept", "User-Agent", "Accept-Encoding"}, name) { // the last, from net/http
					t.Errorf("%s: unexpected header %s", tc.uri, name)
				}
			}
		}
	}
}

// U-SB-2: the order of the answer does not matter, and the ignored fields do
// not reach the result.
func TestValidAnswer(t *testing.T) {
	t.Parallel()
	var items []map[string]any
	for _, n := range []int{26, 24, 23, 25} {
		it := with(item("spa-NVI:1Cor", 11, n, fmt.Sprintf("%dTexto %d", n, n)), "desconocido", []string{witness})
		it["reference"], it["chapterId"] = "Otro libro 1:1 "+witness, witness
		if n%2 == 0 {
			it["text"] = `<h2 class="ms">` + witness + `</h2>`
		}
		items = append(items, it)
	}
	got, err := getBody(t, cor, "\n "+answer(items...)+"\n")
	want := []provider.Verse{{Number: 23, Text: "Texto 23"}, {Number: 24, Text: "Texto 24"}, {Number: 25, Text: "Texto 25"}, {Number: 26, Text: "Texto 26"}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("got %v, %v; want %v", got, err, want)
	}
	// The ignored fields may also be absent, null or of another type.
	bare := with(with(without(item("spa-NVI:John", 15, 16, "16Texto"), "text"), "reference", nil), "chapterId", 7)
	if got, err := getBody(t, juan, answer(bare)); err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto"}}) {
		t.Errorf("without the ignored fields: %v, %v", got, err)
	}
}

// U-SB-3: another translation, book, chapter or verse is never accepted.
func TestOtherPassage(t *testing.T) {
	t.Parallel()
	good := item("spa-NVI:John", 15, 16, "16Texto")
	for _, id := range []string{
		"spa-RVR1960:John.15.16", "spa-LBLA:John.15.16", "spa-nvi:John.15.16", "John.15.16", "spa-NVI:1John.15.16",
		"spa-NVI:John.14.16", "spa-NVI:John.15.17", "spa-NVI:John.15.16 ", "spa-NVI:John.15", "",
	} {
		checkInvalid(t, fmt.Sprintf("id %q", id), juan, answer(with(good, "id", id)))
	}
	checkInvalid(t, "chapterNumber 14", juan, answer(with(good, "chapterNumber", 14)))
	checkInvalid(t, "verseNumber 17", juan, answer(with(good, "verseNumber", 17)))
	checkInvalid(t, "verseNumber 0", juan, answer(with(good, "verseNumber", 0)))

	for _, bad := range []map[string]any{
		{"id": "spa-RVR1960:1Cor.11.25"}, {"chapterNumber": 12}, {"verseNumber": 24}, {"verseNumber": 27},
	} {
		items := make([]map[string]any, 4)
		for i := range items {
			items[i] = item("spa-NVI:1Cor", 11, 23+i, fmt.Sprintf("%dTexto %d", 23+i, 23+i))
		}
		maps.Copy(items[2], bad)
		checkInvalid(t, fmt.Sprintf("one wrong verse in a range: %v", bad), cor, answer(items...))
	}
}

// U-SB-4: exactly the requested verses (T-01).
func TestExactRange(t *testing.T) {
	t.Parallel()
	if _, err := getBody(t, cor, cor11(23, 24, 25, 26)); err != nil {
		t.Fatalf("the exact range: %v", err)
	}
	for _, numbers := range [][]int{
		{24, 25, 26}, {23, 24, 25}, {23, 25, 26}, // one is missing
		{23, 24, 25, 26, 27}, {22, 23, 24, 25, 26}, // one too many
		{23, 24, 25, 27}, {22, 23, 24, 25}, // as many as requested, but not those
		{},
	} {
		checkInvalid(t, fmt.Sprintf("23-26 with %v", numbers), cor, cor11(numbers...))
	}
	// A repeated verse, with a text of its own so that only its number repeats.
	again := item("spa-NVI:1Cor", 11, 24, "24Texto repetido")
	for _, numbers := range [][]int{{23, 24, 26}, {23, 24, 25, 26}} {
		items := []map[string]any{again}
		for _, n := range numbers {
			items = append(items, item("spa-NVI:1Cor", 11, n, fmt.Sprintf("%dTexto %d", n, n)))
		}
		checkInvalid(t, fmt.Sprintf("23-26 with %v and 24 again", numbers), cor, answer(items...))
	}
	checkInvalid(t, "16 with []", juan, "[]")
	checkInvalid(t, "16 with 16 and 17", juan, answer(item("spa-NVI:John", 15, 16, "16Texto"), item("spa-NVI:John", 15, 17, "17Texto B")))
}

// U-SB-5: the leading number of the verse is removed, and any other one rejects
// the text (D35).
func TestLeadingNumber(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]string{
		"16Texto A": "Texto A", "16 Texto A": "Texto A", " 16Texto A ": "Texto A", "Texto A": "Texto A",
		"16¿Texto A?": "¿Texto A?", "16—Texto A": "—Texto A", "16-Texto A": "-Texto A",
		"¿Texto A?": "¿Texto A?", "Texto 17": "Texto 17", "16Texto 17": "Texto 17",
	} {
		got, err := getBody(t, juan, answer(item("spa-NVI:John", 15, 16, raw)))
		if err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: want}}) {
			t.Errorf("%q: %v, %v; want %q", raw, got, err, want)
		}
	}
	for _, raw := range []string{
		"17Texto A", "1Texto A", "161Texto A", "016Texto A", "16-17Texto A", "16–17Texto A", "16", " 16 ", "6Texto A", "1612 Texto A",
	} {
		checkInvalid(t, fmt.Sprintf("%q", raw), juan, answer(item("spa-NVI:John", 15, 16, raw)))
	}
}

// U-SB-6: rules L5–L7, without decoding anything, and the same text in two
// verses of a reference.
func TestCleanText(t *testing.T) {
	t.Parallel()
	got, err := getBody(t, juan, answer(item("spa-NVI:John", 15, 16, "16Texto A,  texto B\n")))
	if err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto A, texto B"}}) {
		t.Errorf("L5: %v, %v", got, err)
	}
	for _, raw := range []string{"", "  ", "16 \n ", "16Texto <i>A</i>", "16Texto A &amp; B", "16Texto A&#60;"} {
		checkInvalid(t, fmt.Sprintf("%q", raw), juan, answer(item("spa-NVI:John", 15, 16, raw)))
	}
	for _, texts := range [][2]string{
		{"19Texto aviso", "20Texto aviso"}, {"Texto aviso", "Texto aviso"}, {"19Texto aviso", "Texto aviso"}, {"19Texto  aviso", "20Texto aviso "},
	} {
		checkInvalid(t, fmt.Sprintf("the same text: %q", texts), lucas,
			answer(item("spa-NVI:Luke", 22, 19, texts[0]), item("spa-NVI:Luke", 22, 20, texts[1])))
	}
}

// U-SB-7: anything but an array of complete verses.
func TestInvalidShape(t *testing.T) {
	t.Parallel()
	good := item("spa-NVI:John", 15, 16, "16Texto")
	whole := answer(good)
	for _, body := range []string{
		"", " \n", "null", "{}", `"Texto"`, "16", "[null]", "[1]", `["Texto"]`, "[[]]", "[{}]",
		whole[1 : len(whole)-1], // the element without the array
		whole[:40], whole + "x", "<html>Texto " + witness + "</html>",
		answer(with(good, "cleanText", 16)), answer(with(good, "cleanText", []string{"Texto"})), answer(with(good, "id", 16)),
		answer(with(good, "verseNumber", "16")), answer(with(good, "chapterNumber", "15")), answer(with(good, "verseNumber", 16.5)),
	} {
		checkInvalid(t, fmt.Sprintf("body %q", body), juan, body)
	}
	for _, field := range []string{"id", "chapterNumber", "verseNumber", "cleanText"} {
		checkInvalid(t, "without "+field, juan, answer(without(good, field)))
		checkInvalid(t, field+" null", juan, answer(with(good, field, nil)))
	}
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	_, err := get(t, newClient(t, srv.URL), juan)
	checkErr(t, "204", err, provider.KindInvalidPayload, 0)
}

// U-SB-8: any status outside 200–299 is upstream_status, after one request.
func TestStatuses(t *testing.T) {
	t.Parallel()
	for _, status := range []int{400, 404, 422, 429, 500, 503} {
		srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/problem+json")
			w.WriteHeader(status)
			_, _ = fmt.Fprintf(w, `{"title":"Texto","status":%d,"detail":%q}`, status, witness)
		})
		_, err := get(t, newClient(t, srv.URL), cor)
		perr := checkErr(t, fmt.Sprint(status), err, provider.KindUpstreamStatus, status)
		if perr.RetryAfter != 0 || perr.Ref != "spa-NVI:1Cor 11:23-26" {
			t.Errorf("%d: RetryAfter %v, Ref %q", status, perr.RetryAfter, perr.Ref)
		}
		if n := srv.count(); n != 1 {
			t.Errorf("%d: %d requests, want 1", status, n)
		}
	}

	other := newServer(t, echoHandler())
	srv := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, other.URL+r.URL.RequestURI(), http.StatusFound)
	})
	_, err := get(t, newClient(t, srv.URL), juan)
	checkErr(t, "302", err, provider.KindUpstreamStatus, http.StatusFound)
	if srv.count() != 1 || other.count() != 0 {
		t.Errorf("302: %d requests, and %d to the target; want 1 and 0", srv.count(), other.count())
	}
}
