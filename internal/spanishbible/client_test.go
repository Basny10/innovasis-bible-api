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

// juan15 is verse 15 of John 15, valid and with a text of its own: the
// neighbour that Passage asks for together with John 15:16 (D43).
func juan15() map[string]any { return item("spa-NVI:John", 15, 15, "15Texto previo") }

// john16 is an answer to John 15:16, which goes out as 15:15-16: juan15 and
// then it16, the verse under test. Every fixed body of John 15:16 is one, so
// that what a case tests, always in verse 16, is the only thing wrong with it.
func john16(it16 map[string]any) string { return answer(juan15(), it16) }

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

// checkInvalid asks for r to a server that answers body: invalid_payload, for
// cause. The cause makes sure that a case fails for what it tests and not for
// something else, such as the number of elements.
func checkInvalid(t *testing.T, name string, r ref, body string, cause error) {
	t.Helper()
	got, err := getBody(t, r, body)
	if err == nil {
		t.Errorf("%s: %v; want invalid_payload", name, got)
		return
	}
	checkErr(t, name, err, provider.KindInvalidPayload, 0)
	if !errors.Is(err, cause) {
		t.Errorf("%s: %v; want the cause %q", name, err, cause)
	}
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
		// A single verse goes with the one before (D43), and with the end of the
		// range: "15:15" alone would be the rest of the chapter. Only verse 16
		// comes back.
		{juan, "/dev/api/books/spa-NVI:John/verses/15:15-16?version=NVI", []provider.Verse{{Number: 16, Text: "Texto 15:16"}}},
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
	if got, err := getBody(t, juan, john16(bare)); err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto"}}) {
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
		checkInvalid(t, fmt.Sprintf("id %q", id), juan, john16(with(good, "id", id)), errID)
	}
	checkInvalid(t, "chapterNumber 14", juan, john16(with(good, "chapterNumber", 14)), errChapter)
	checkInvalid(t, "verseNumber 17", juan, john16(with(good, "verseNumber", 17)), errVerseRange)
	checkInvalid(t, "verseNumber 0", juan, john16(with(good, "verseNumber", 0)), errVerseRange)

	for _, tc := range []struct {
		bad   map[string]any
		cause error
	}{
		{map[string]any{"id": "spa-RVR1960:1Cor.11.25"}, errID},
		{map[string]any{"chapterNumber": 12}, errChapter},
		{map[string]any{"verseNumber": 24}, errRepeated},
		{map[string]any{"verseNumber": 27}, errVerseRange},
	} {
		items := make([]map[string]any, 4)
		for i := range items {
			items[i] = item("spa-NVI:1Cor", 11, 23+i, fmt.Sprintf("%dTexto %d", 23+i, 23+i))
		}
		maps.Copy(items[2], tc.bad)
		checkInvalid(t, fmt.Sprintf("one wrong verse in a range: %v", tc.bad), cor, answer(items...), tc.cause)
	}
}

// U-SB-4: exactly the verses of the range sent (T-01).
func TestExactRange(t *testing.T) {
	t.Parallel()
	if _, err := getBody(t, cor, cor11(23, 24, 25, 26)); err != nil {
		t.Fatalf("the exact range: %v", err)
	}
	for _, tc := range []struct {
		numbers []int
		cause   error
	}{
		{[]int{24, 25, 26}, errCount}, {[]int{23, 24, 25}, errCount}, {[]int{23, 25, 26}, errCount}, // one is missing
		{[]int{23, 24, 25, 26, 27}, errCount}, {[]int{22, 23, 24, 25, 26}, errCount}, // one too many
		{[]int{23, 24, 25, 27}, errVerseRange}, {[]int{22, 23, 24, 25}, errVerseRange}, // as many as requested, but not those
		{[]int{}, errCount},
	} {
		checkInvalid(t, fmt.Sprintf("23-26 with %v", tc.numbers), cor, cor11(tc.numbers...), tc.cause)
	}
	// A repeated verse, with a text of its own so that only its number repeats:
	// in place of another verse, or as one too many.
	again := item("spa-NVI:1Cor", 11, 24, "24Texto repetido")
	for _, tc := range []struct {
		numbers []int
		cause   error
	}{{[]int{23, 24, 26}, errRepeated}, {[]int{23, 24, 25, 26}, errCount}} {
		items := []map[string]any{again}
		for _, n := range tc.numbers {
			items = append(items, item("spa-NVI:1Cor", 11, n, fmt.Sprintf("%dTexto %d", n, n)))
		}
		checkInvalid(t, fmt.Sprintf("23-26 with %v and 24 again", tc.numbers), cor, answer(items...), tc.cause)
	}
	// John 15:16 goes out as 15:15-16 (D43): an answer with only verse 16 is
	// missing one.
	good16, juan17 := item("spa-NVI:John", 15, 16, "16Texto"), item("spa-NVI:John", 15, 17, "17Texto B")
	checkInvalid(t, "16 with []", juan, "[]", errCount)
	checkInvalid(t, "16 with only 16", juan, answer(good16), errCount)
	checkInvalid(t, "16 with 15, 16 and 17", juan, answer(juan15(), good16, juan17), errCount)
	checkInvalid(t, "16 with 16 and 17", juan, answer(good16, juan17), errVerseRange)
}

// U-SB-5: the leading number of the verse is removed, and no other digit may
// be left before the first letter (D35, D44).
func TestLeadingNumber(t *testing.T) {
	t.Parallel()
	for raw, want := range map[string]string{
		"16Texto A": "Texto A", "16 Texto A": "Texto A", " 16Texto A ": "Texto A", "Texto A": "Texto A",
		"16¿Texto A?": "¿Texto A?", "16—Texto A": "—Texto A", "16-Texto A": "-Texto A",
		"¿Texto A?": "¿Texto A?", "Texto 17": "Texto 17", "16Texto 17": "Texto 17",
		// Accepted on purpose (D44): a sign alone is not another verse, and a
		// digit after a letter may be part of the text.
		"16. Texto A": ". Texto A", "16 y 17Texto A": "y 17Texto A",
	} {
		got, err := getBody(t, juan, john16(item("spa-NVI:John", 15, 16, raw)))
		if err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: want}}) {
			t.Errorf("%q: %v, %v; want %q", raw, got, err, want)
		}
	}
	for raw, cause := range map[string]error{
		"17Texto A": errOtherNumber, "1Texto A": errOtherNumber, "161Texto A": errOtherNumber, "016Texto A": errOtherNumber,
		"16-17Texto A": errOtherNumber, "16–17Texto A": errOtherNumber, "6Texto A": errOtherNumber, "1612 Texto A": errOtherNumber,
		"16": provider.ErrEmptyText, " 16 ": provider.ErrEmptyText,
		// D44 (T-16): two verses joined in any other way, or a number written
		// otherwise, with digits of any script.
		"16 17Texto A": errOtherNumber, "16 16Texto A": errOtherNumber, "16, 17Texto A": errOtherNumber, "16,17Texto A": errOtherNumber,
		"16—17Texto A": errOtherNumber, "16/17Texto A": errOtherNumber, "16 - 17Texto A": errOtherNumber, "[16] Texto A": errOtherNumber,
		"(16) Texto A": errOtherNumber, "¹⁶Texto A": errOtherNumber, "16¹⁷Texto A": errOtherNumber, "１７Texto A": errOtherNumber,
		"16 17": errOtherNumber,
	} {
		checkInvalid(t, fmt.Sprintf("%q", raw), juan, john16(item("spa-NVI:John", 15, 16, raw)), cause)
	}
}

// U-SB-6: rules L5–L7, without decoding anything, and the same text in two
// verses of an answer.
func TestCleanText(t *testing.T) {
	t.Parallel()
	got, err := getBody(t, juan, john16(item("spa-NVI:John", 15, 16, "16Texto A,  texto B\n")))
	if err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto A, texto B"}}) {
		t.Errorf("L5: %v, %v", got, err)
	}
	for raw, cause := range map[string]error{
		"": provider.ErrEmptyText, "  ": provider.ErrEmptyText, "16 \n ": provider.ErrEmptyText,
		"16Texto <i>A</i>": provider.ErrLeftoverMarkup, "16Texto A &amp; B": provider.ErrLeftoverMarkup, "16Texto A&#60;": provider.ErrLeftoverMarkup,
	} {
		checkInvalid(t, fmt.Sprintf("%q", raw), juan, john16(item("spa-NVI:John", 15, 16, raw)), cause)
	}
	for _, texts := range [][2]string{
		{"19Texto aviso", "20Texto aviso"}, {"Texto aviso", "Texto aviso"}, {"19Texto aviso", "Texto aviso"}, {"19Texto  aviso", "20Texto aviso "},
	} {
		checkInvalid(t, fmt.Sprintf("the same text: %q", texts), lucas,
			answer(item("spa-NVI:Luke", 22, 19, texts[0]), item("spa-NVI:Luke", 22, 20, texts[1])), errSameText)
	}
}

// U-SB-7: anything but an array of complete verses.
func TestInvalidShape(t *testing.T) {
	t.Parallel()
	good := item("spa-NVI:John", 15, 16, "16Texto")
	whole := john16(good)
	head := answer(juan15())
	head = head[:len(head)-1] // "[" and verse 15, without the "]"
	for body, cause := range map[string]error{
		"": errShape, " \n": errShape, "null": errShape, "{}": errShape, `"Texto"`: errShape, "16": errShape,
		head + ",null]": errMissing, head + ",1]": errShape, head + `,"Texto"]`: errShape, head + ",[]]": errShape, head + ",{}]": errMissing,
		whole[1 : len(whole)-1]: errShape, // the elements without the array
		whole[:40]:              errShape, whole + "x": errShape, "<html>Texto " + witness + "</html>": errShape,
		john16(with(good, "cleanText", 16)): errShape, john16(with(good, "cleanText", []string{"Texto"})): errShape,
		john16(with(good, "id", 16)): errShape, john16(with(good, "verseNumber", "16")): errShape,
		john16(with(good, "chapterNumber", "15")): errShape, john16(with(good, "verseNumber", 16.5)): errShape,
	} {
		checkInvalid(t, fmt.Sprintf("body %q", body), juan, body, cause)
	}
	for _, field := range []string{"id", "chapterNumber", "verseNumber", "cleanText"} {
		checkInvalid(t, "without "+field, juan, john16(without(good, field)), errMissing)
		checkInvalid(t, field+" null", juan, john16(with(good, field, nil)), errMissing)
	}
	srv := newServer(t, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNoContent) })
	_, err := get(t, newClient(t, srv.URL), juan)
	if checkErr(t, "204", err, provider.KindInvalidPayload, 0); !errors.Is(err, errShape) {
		t.Errorf("204: %v; want the cause %q", err, errShape)
	}

	// Only the first MiB of a body is read (T-17): after 1 MiB of spaces, a
	// valid answer is never seen. One that ends exactly at 1 MiB is read whole.
	const mib = 1 << 20 // not maxBodyBytes: the test must not follow a change of it
	checkInvalid(t, "a valid answer after 1 MiB of spaces", juan, strings.Repeat(" ", mib)+whole, errShape)
	if got, err := getBody(t, juan, strings.Repeat(" ", mib-len(whole))+whole); err != nil || len(got) != 1 {
		t.Errorf("a valid answer that ends at 1 MiB: %v, %v", got, err)
	}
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

// uris lists the request URIs that a server saw.
func uris(reqs []request) []string {
	out := make([]string, len(reqs))
	for i, r := range reqs {
		out[i] = r.uri
	}
	return out
}

// U-SB-14: a single verse is asked for together with a neighbour, and only it
// comes back (T-15, D43). Every answer then has two verses or more, so the
// same notice in all of them is seen in each answer, also when the other
// references of a topic come from a cache.
func TestSingleVerse(t *testing.T) {
	t.Parallel()
	srv := newServer(t, echoHandler())
	c := newClient(t, srv.URL)
	for i, tc := range []struct {
		ref    ref
		sent   string
		verses []provider.Verse
	}{
		{juan, "15:15-16", []provider.Verse{{Number: 16, Text: "Texto 15:16"}}},
		// Verse 1 goes with verse 2: the shortest chapter, Psalm 117, has two.
		{ref{"juan", 15, 1, 1}, "15:1-2", []provider.Verse{{Number: 1, Text: "Texto 15:1"}}},
		{ref{"juan", 15, 2, 2}, "15:1-2", []provider.Verse{{Number: 2, Text: "Texto 15:2"}}},
		// A range goes as it is.
		{ref{"juan", 15, 16, 17}, "15:16-17", []provider.Verse{{Number: 16, Text: "Texto 15:16"}, {Number: 17, Text: "Texto 15:17"}}},
	} {
		got, err := get(t, c, tc.ref)
		if err != nil || !slices.Equal(got, tc.verses) {
			t.Errorf("%v: %v, %v; want %v", tc.ref, got, err, tc.verses)
		}
		sent := uris(srv.requests())
		if want := "/api/books/spa-NVI:John/verses/" + tc.sent + "?version=NVI"; len(sent) != i+1 || sent[i] != want {
			t.Fatalf("%v: requests %q; want one more, %q", tc.ref, sent, want)
		}
	}
	if got, err := get(t, c, ref{"juan", 15, 0, 0}); !errors.Is(err, errRange) || got != nil {
		t.Errorf("15:0-0: %v, %v; want errRange", got, err)
	}
	if n := srv.count(); n != 4 {
		t.Errorf("%d requests, want only the 4 above", n)
	}

	// The neighbour is validated like the verse: without it, with the same text
	// or breaking any other rule of D34 and D35, the answer is invalid.
	good16 := item("spa-NVI:John", 15, 16, "16Texto")
	for name, tc := range map[string]struct {
		body  string
		cause error
	}{
		"without the neighbour":                {answer(good16), errCount},
		"the neighbour with the same text":     {answer(item("spa-NVI:John", 15, 15, "15Texto"), good16), errSameText},
		"the neighbour of another translation": {answer(item("spa-RVR1960:John", 15, 15, "15Texto previo"), good16), errID},
		"the neighbour of another chapter":     {answer(with(juan15(), "chapterNumber", 14), good16), errChapter},
		"another number in the neighbour":      {answer(item("spa-NVI:John", 15, 15, "16Texto previo"), good16), errOtherNumber},
		"markup in the neighbour":              {answer(item("spa-NVI:John", 15, 15, "15Texto <b>previo</b>"), good16), provider.ErrLeftoverMarkup},
		"an empty neighbour":                   {answer(item("spa-NVI:John", 15, 15, "15"), good16), provider.ErrEmptyText},
	} {
		checkInvalid(t, name, juan, tc.body, tc.cause)
	}
	one := ref{"juan", 15, 1, 1}
	checkInvalid(t, "1 without 2", one, answer(item("spa-NVI:John", 15, 1, "1Texto")), errCount)
	checkInvalid(t, "1 and 2 with the same text", one,
		answer(item("spa-NVI:John", 15, 1, "1Texto"), item("spa-NVI:John", 15, 2, "2Texto")), errSameText)

	// An error names the range that went out (Y-D22), and a stored answer is
	// served again without a request.
	failing := newServer(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusServiceUnavailable, "{}") })
	_, err := get(t, newClient(t, failing.URL), juan)
	if perr := checkErr(t, "503", err, provider.KindUpstreamStatus, http.StatusServiceUnavailable); perr.Ref != "spa-NVI:John 15:15-16" {
		t.Errorf("503: Ref %q, want the range sent", perr.Ref)
	}
	cached := newServer(t, echoHandler("Cache-Control", "public, max-age=14400"))
	cc := newClient(t, cached.URL)
	for i := 1; i <= 2; i++ {
		if got, err := get(t, cc, juan); err != nil || !slices.Equal(got, []provider.Verse{{Number: 16, Text: "Texto 15:16"}}) || cached.count() != 1 {
			t.Errorf("call %d: %v, %v and %d requests; want verse 16 and one request in all", i, got, err, cached.count())
		}
	}
}
