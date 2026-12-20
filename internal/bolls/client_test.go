package bolls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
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

// recorded is what the stub server saw.
type recorded struct {
	method, path, contentType, body string
}

// stub answers every request with status, content type and body, and records
// the last request.
func stub(t *testing.T, status int, contentType, body string) (*httptest.Server, func() recorded, *atomic.Int32) {
	t.Helper()
	var mu sync.Mutex
	var last recorded
	var calls atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		b, _ := io.ReadAll(r.Body)
		mu.Lock()
		last = recorded{r.Method, r.URL.Path, r.Header.Get("Content-Type"), string(b)}
		mu.Unlock()
		w.Header().Set("Content-Type", contentType)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, func() recorded { mu.Lock(); defer mu.Unlock(); return last }, &calls
}

// hangUpServer closes each connection as soon as the request arrives, so the
// client gets a network error. It replaces the URL of a closed server: that
// port is free again, and under load another test's server can take it and
// answer.
func hangUpServer(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		if conn, _, err := http.NewResponseController(w).Hijack(); err == nil {
			_ = conn.Close()
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func mustBook(slug string) bible.Book {
	b, ok := bible.BookBySlug(slug)
	if !ok {
		panic("unknown book slug " + slug)
	}
	return b
}

// ref is a reference for Passages.
func ref(slug string, chapter, from, to int) provider.Ref {
	return provider.Ref{Book: mustBook(slug), Chapter: chapter, From: from, To: to}
}

// holySupper is the references of the holy-supper topic, in catalog order.
func holySupper() []provider.Ref {
	return []provider.Ref{ref("1-corintios", 11, 23, 26), ref("lucas", 22, 19, 20), ref("mateo", 26, 26, 28), ref("1-corintios", 10, 16, 17)}
}

// item is one object of an inner array, like bolls.life sends it.
func item(book, chapter, verse int, text string) map[string]any {
	return map[string]any{"pk": book*1000000 + chapter*1000 + verse, "translation": "RV1960",
		"book": book, "chapter": chapter, "verse": verse, "text": text}
}

// span is the objects of verses from..to of book chapter, with placeholder text.
func span(book, chapter, from, to int) []map[string]any {
	out := []map[string]any{}
	for n := from; n <= to; n++ {
		out = append(out, item(book, chapter, n, fmt.Sprintf("Texto %d:%d", chapter, n)))
	}
	return out
}

// batchAnswer is the answer to a batch: one inner array per reference.
func batchAnswer(inner ...[]map[string]any) string {
	for i := range inner {
		if inner[i] == nil {
			inner[i] = []map[string]any{}
		}
	}
	b, err := json.Marshal(inner)
	if err != nil {
		panic(err)
	}
	return string(b)
}

// answer is the answer to a single reference: its objects in one inner array.
func answer(items ...map[string]any) string {
	return batchAnswer(items)
}

// cor11 answers 1 Corintios 11 (book 46) with placeholder text for numbers.
func cor11(numbers ...int) string {
	items := make([]map[string]any, 0, len(numbers))
	for _, n := range numbers {
		items = append(items, item(46, 11, n, fmt.Sprintf("Texto %d,  marcador", n)))
	}
	return answer(items...)
}

func kindOf(t *testing.T, err error) *provider.Error {
	t.Helper()
	var e *provider.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *provider.Error, got %T %v", err, err)
	}
	if e.Provider != provider.NameBolls {
		t.Errorf("Provider = %q, want %q", e.Provider, provider.NameBolls)
	}
	return e
}

func passage(t *testing.T, srvURL string, slug string, chapter, from, to int) ([]provider.Verse, error) {
	t.Helper()
	return NewClient(srvURL, nil).Passage(context.Background(), bible.RV1960, mustBook(slug), chapter, from, to)
}

func passages(t *testing.T, srvURL string, refs []provider.Ref) ([][]provider.Verse, error) {
	t.Helper()
	return NewClient(srvURL, nil).Passages(context.Background(), bible.RV1960, refs)
}

// U-BOL-1: the four references of holy-supper go in one POST to the exact
// path /get-verses/, as JSON, in catalog order, with integer book, chapter
// and verses.
func TestRequest(t *testing.T) {
	t.Parallel()
	srv, last, calls := stub(t, 200, "application/json",
		batchAnswer(span(46, 11, 23, 26), span(42, 22, 19, 20), span(40, 26, 26, 28), span(46, 10, 16, 17)))
	got, err := passages(t, srv.URL+"/", holySupper())
	if err != nil {
		t.Fatal(err)
	}
	if n := calls.Load(); n != 1 {
		t.Errorf("%d requests, want 1", n)
	}
	r := last()
	if r.method != http.MethodPost || r.path != "/get-verses/" || r.contentType != "application/json" {
		t.Errorf("request = %s %s (%s)", r.method, r.path, r.contentType)
	}
	want := `[{"translation":"RV1960","book":46,"chapter":11,"verses":[23,24,25,26]},` +
		`{"translation":"RV1960","book":42,"chapter":22,"verses":[19,20]},` +
		`{"translation":"RV1960","book":40,"chapter":26,"verses":[26,27,28]},` +
		`{"translation":"RV1960","book":46,"chapter":10,"verses":[16,17]}]`
	if r.body != want {
		t.Errorf("body = %s\nwant   %s", r.body, want)
	}
	if len(got) != 4 || len(got[0]) != 4 || len(got[1]) != 2 || len(got[2]) != 3 || len(got[3]) != 2 {
		t.Errorf("got %+v", got)
	}
}

// U-BOL-12: Passage is a batch of one reference.
func TestSingleReference(t *testing.T) {
	t.Parallel()
	srv, last, calls := stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	got, err := passage(t, srv.URL, "juan", 15, 16, 16)
	if err != nil || !reflect.DeepEqual(got, []provider.Verse{{Number: 16, Text: "Texto"}}) {
		t.Fatalf("got %+v, %v", got, err)
	}
	r := last()
	if r.path != "/get-verses/" || calls.Load() != 1 {
		t.Errorf("%d requests to %s", calls.Load(), r.path)
	}
	if want := `[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]}]`; r.body != want {
		t.Errorf("body = %s\nwant   %s", r.body, want)
	}
}

// U-BOL-2: result i is reference i, each in verse order; pk and comment are
// ignored; errors carry the provider name.
func TestValidAnswer(t *testing.T) {
	t.Parallel()
	cor := []map[string]any{
		item(46, 11, 26, "Texto D"),
		item(46, 11, 24, "Texto B"),
		item(46, 11, 23, "Texto A"),
		item(46, 11, 25, "Texto C"),
	}
	cor[1]["comment"] = "Nota del traductor: marcador <sup>1</sup>"
	srv, _, _ := stub(t, 200, "application/json", batchAnswer(cor, []map[string]any{item(43, 15, 16, "Texto E")}))
	got, err := passages(t, srv.URL, []provider.Ref{ref("1-corintios", 11, 23, 26), ref("juan", 15, 16, 16)})
	if err != nil {
		t.Fatal(err)
	}
	want := [][]provider.Verse{
		{{Number: 23, Text: "Texto A"}, {Number: 24, Text: "Texto B"}, {Number: 25, Text: "Texto C"}, {Number: 26, Text: "Texto D"}},
		{{Number: 16, Text: "Texto E"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	for _, v := range got[0] {
		if strings.Contains(v.Text, "Nota") {
			t.Errorf("comment leaked into verse %d", v.Number)
		}
	}

	bad, _, _ := stub(t, 503, "text/html", "x")
	_, err = passage(t, bad.URL, "juan", 15, 16, 16)
	kindOf(t, err) // checks Provider == "bolls.life"
}

// U-BOL-3 / U-BOL-4 through the client: clean text and disallowed markup.
func TestTextThroughClient(t *testing.T) {
	t.Parallel()
	srv, _, _ := stub(t, 200, "application/json", answer(item(19, 42, 1, "Texto A,<br> texto B;  texto C"), item(19, 42, 2, "Texto D")))
	got, err := passage(t, srv.URL, "salmos", 42, 1, 2)
	if err != nil || len(got) != 2 || got[0].Text != "Texto A, texto B; texto C" {
		t.Fatalf("got %+v, %v", got, err)
	}

	markup := []string{
		syntheticNotice,
		"Texto A<sup>1</sup> texto B",
		"Texto <S>123</S> B",
		"Texto <span>A</span>",
		"<p>Texto A",
	}
	for _, text := range markup {
		srv, _, _ := stub(t, 200, "application/json", answer(item(43, 15, 16, text)))
		_, err := passage(t, srv.URL, "juan", 15, 16, 16)
		if e := kindOf(t, err); e.Kind != provider.KindInvalidPayload {
			t.Errorf("%q: kind = %s", text, e.Kind)
		}
		var te *tagError
		if !errors.As(err, &te) {
			t.Errorf("%q: the cause must name the tag: %v", text, err)
		}
		if strings.Contains(err.Error(), "Texto") || strings.Contains(err.Error(), "Aviso") {
			t.Errorf("%q: the error message leaks text: %v", text, err)
		}
	}
}

// U-BOL-5: an answer of the wrong shape, for one reference or for a batch,
// is invalid_payload.
func TestInvalidShape(t *testing.T) {
	t.Parallel()
	one := `{"pk":1,"translation":"RV1960","book":43,"chapter":15,"verse":16,"text":"Texto"}`
	cases := map[string]string{
		"empty body":          ``,
		"whitespace":          " \n",
		"null":                `null`,
		"object":              `{}`,
		"empty outer":         `[]`,
		"empty inner":         `[[]]`,
		"two inner arrays":    `[[` + one + `],[` + one + `]]`,
		"inner is an object":  `[` + one + `]`,
		"inner is null":       `[null]`,
		"broken json":         `[[{"verse":`,
		"html body":           `<!DOCTYPE html><html><body>Not found</body></html>`,
		"trailing data":       `[[` + one + `]] []`,
		"string instead":      `"Texto"`,
		"verses not in array": `[{"verse":16}]`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv, _, _ := stub(t, 200, "application/json", body)
			got, err := passage(t, srv.URL, "juan", 15, 16, 16)
			if got != nil {
				t.Errorf("verses must be nil on error, got %+v", got)
			}
			if e := kindOf(t, err); e.Kind != provider.KindInvalidPayload || e.UpstreamStatus != 0 {
				t.Errorf("got %+v", e)
			}
		})
	}

	// A batch of two: the answer needs exactly one inner array per reference.
	two := []provider.Ref{ref("juan", 15, 16, 16), ref("juan", 15, 17, 17)}
	v16 := `{"translation":"RV1960","book":43,"chapter":15,"verse":16,"text":"Texto"}`
	v17 := `{"translation":"RV1960","book":43,"chapter":15,"verse":17,"text":"Texto"}`
	batchCases := []struct {
		name, body, ref string
	}{
		{"fewer inner arrays", `[[` + v16 + `]]`, "RV1960 43 15:16, 43 15:17"},
		{"more inner arrays", `[[` + v16 + `],[` + v17 + `],[]]`, "RV1960 43 15:16, 43 15:17"},
		{"second inner is an object", `[[` + v16 + `],` + v17 + `]`, "RV1960 43 15:17"},
		{"second inner is null", `[[` + v16 + `],null]`, "RV1960 43 15:17"},
	}
	for _, tc := range batchCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, _, _ := stub(t, 200, "application/json", tc.body)
			got, err := passages(t, srv.URL, two)
			if got != nil {
				t.Errorf("results must be nil on error, got %+v", got)
			}
			if e := kindOf(t, err); e.Kind != provider.KindInvalidPayload || e.Ref != tc.ref {
				t.Errorf("got kind %s, ref %q; want invalid_payload, ref %q", e.Kind, e.Ref, tc.ref)
			}
		})
	}
}

// U-BOL-6: an object that is incomplete or for another translation, book or
// chapter is invalid_payload; so are two inner arrays in swapped places.
func TestInvalidItem(t *testing.T) {
	t.Parallel()
	mutate := func(f func(map[string]any)) string {
		it := item(46, 11, 23, "Texto A")
		f(it)
		return answer(it)
	}
	cases := map[string]string{
		"absence marker":       `[[{"translation":"RV1960"}]]`,
		"no text":              mutate(func(m map[string]any) { delete(m, "text") }),
		"verse as string":      mutate(func(m map[string]any) { m["verse"] = "23" }),
		"text null":            mutate(func(m map[string]any) { m["text"] = nil }),
		"text not a string":    mutate(func(m map[string]any) { m["text"] = 5 }),
		"wrong book":           mutate(func(m map[string]any) { m["book"] = 45 }),
		"no book":              mutate(func(m map[string]any) { delete(m, "book") }),
		"wrong chapter":        mutate(func(m map[string]any) { m["chapter"] = 10 }),
		"no chapter":           mutate(func(m map[string]any) { delete(m, "chapter") }),
		"other translation":    mutate(func(m map[string]any) { m["translation"] = "NVI" }),
		"no translation":       mutate(func(m map[string]any) { delete(m, "translation") }),
		"empty after cleaning": mutate(func(m map[string]any) { m["text"] = " <br> <i></i> " }),
		"empty text":           mutate(func(m map[string]any) { m["text"] = "" }),
		"verse null":           mutate(func(m map[string]any) { m["verse"] = nil }),
		"verse float":          mutate(func(m map[string]any) { m["verse"] = 23.5 }),
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv, _, _ := stub(t, 200, "application/json", body)
			_, err := passage(t, srv.URL, "1-corintios", 11, 23, 23)
			if e := kindOf(t, err); e.Kind != provider.KindInvalidPayload {
				t.Errorf("kind = %s", e.Kind)
			}
		})
	}

	// Each inner array carries the book and chapter of the other reference.
	srv, _, _ := stub(t, 200, "application/json", batchAnswer(span(43, 15, 16, 16), span(46, 11, 23, 23)))
	got, err := passages(t, srv.URL, []provider.Ref{ref("1-corintios", 11, 23, 23), ref("juan", 15, 16, 16)})
	if e := kindOf(t, err); got != nil || e.Kind != provider.KindInvalidPayload || e.Ref != "RV1960 46 11:23" {
		t.Errorf("swapped inner arrays: got %+v, %v", got, err)
	}
}

// U-BOL-7 (T-01): the numbers must be exactly from..to. get-verses omits a
// verse it does not have, so an omission is a missing number, and an inner []
// (a book that does not exist) misses all of them.
func TestExactRange(t *testing.T) {
	t.Parallel()
	invalid := []struct {
		name     string
		numbers  []int
		from, to int
	}{
		{"missing last", []int{23, 24, 25}, 23, 26},
		{"missing first", []int{24, 25, 26}, 23, 26},
		{"gap", []int{23, 24, 26}, 23, 26},
		{"extra after", []int{23, 24, 25, 26, 27}, 23, 26},
		{"extra before", []int{22, 23, 24, 25, 26}, 23, 26},
		{"repeated", []int{23, 24, 25, 25, 26}, 23, 26},
		{"single repeated", []int{16, 16}, 16, 16},
		{"single missing (inner [])", nil, 16, 16},
		{"range missing (inner [])", nil, 23, 26},
		{"single wrong", []int{17}, 16, 16},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, _, _ := stub(t, 200, "application/json", cor11(tc.numbers...))
			got, err := passage(t, srv.URL, "1-corintios", 11, tc.from, tc.to)
			if got != nil {
				t.Errorf("verses must be nil on error, got %+v", got)
			}
			if e := kindOf(t, err); e.Kind != provider.KindInvalidPayload {
				t.Errorf("kind = %s", e.Kind)
			}
		})
	}

	// In a batch, one incomplete reference fails the whole batch, and the
	// error names that reference.
	srv, _, _ := stub(t, 200, "application/json",
		batchAnswer(span(46, 11, 23, 26), span(42, 22, 19, 20), span(40, 26, 26, 27), span(46, 10, 16, 17)))
	got, err := passages(t, srv.URL, holySupper())
	if e := kindOf(t, err); got != nil || e.Kind != provider.KindInvalidPayload || e.Ref != "RV1960 40 26:26-28" {
		t.Errorf("mixed batch: got %+v, %v", got, err)
	}
}

// U-BOL-8: an error status is upstream_status after exactly one request (no
// retry, not even for a 429), naming the whole batch; a redirect is not
// followed (D11).
func TestUpstreamStatus(t *testing.T) {
	t.Parallel()
	for _, status := range []int{400, 404, 429, 500, 503} {
		ct, body := "application/json", `{"error":"x"}`
		if status == 400 {
			ct, body = "text/html; charset=utf-8", "Body json is incorrect"
		}
		srv, _, calls := stub(t, status, ct, body)
		_, err := passages(t, srv.URL, []provider.Ref{ref("juan", 15, 16, 16), ref("1-corintios", 11, 23, 26)})
		e := kindOf(t, err)
		if e.Kind != provider.KindUpstreamStatus || e.UpstreamStatus != status || e.Ref != "RV1960 43 15:16, 46 11:23-26" {
			t.Errorf("status %d: got %+v", status, e)
		}
		if n := calls.Load(); n != 1 {
			t.Errorf("status %d: %d requests, want exactly 1", status, n)
		}
	}

	// D11: a redirect is not followed, not even to a server that would answer well.
	target, _, targetCalls := stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/get-verses/", http.StatusMovedPermanently)
	}))
	t.Cleanup(redirect.Close)
	_, err := passage(t, redirect.URL, "juan", 15, 16, 16)
	if e := kindOf(t, err); e.Kind != provider.KindUpstreamStatus || e.UpstreamStatus != http.StatusMovedPermanently {
		t.Errorf("redirect: got %+v", e)
	}
	// Also with a caller-provided client that would follow redirects.
	_, err = NewClient(redirect.URL, &http.Client{}).Passage(context.Background(), bible.RV1960, mustBook("juan"), 15, 16, 16)
	if e := kindOf(t, err); e.UpstreamStatus != http.StatusMovedPermanently {
		t.Errorf("redirect with a custom client: got %+v", e)
	}
	if n := targetCalls.Load(); n != 0 {
		t.Errorf("the redirect target received %d requests", n)
	}
}

// refusedURL refuses every connection. Nothing listens on port 1: it is
// reserved, and the system never gives it to a server opened with port 0, so
// no other test can take it (R5 of docs/topics/plan.md §13.1).
const refusedURL = "http://127.0.0.1:1"

// U-BOL-9: a connection cut without an answer, a refused one (R5) and the
// deadline.
func TestNetworkAndTimeout(t *testing.T) {
	t.Parallel()
	_, err := passage(t, hangUpServer(t).URL, "juan", 15, 16, 16)
	if e := kindOf(t, err); e.Kind != provider.KindNetwork {
		t.Errorf("kind = %s", e.Kind)
	}

	// The deadline only matters behind a firewall that drops the packet: the
	// test then fails with a timeout instead of waiting.
	refusedCtx, cancelRefused := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelRefused()
	_, err = NewClient(refusedURL, nil).Passage(refusedCtx, bible.RV1960, mustBook("juan"), 15, 16, 16)
	if e := kindOf(t, err); e.Kind != provider.KindNetwork {
		t.Errorf("refused connection: kind = %s (%v)", e.Kind, err)
	}

	// The server waits until the request is cancelled (10 s at most) and the
	// 50 ms deadline cuts it; the clock only shows that nobody waited for the
	// 10 s (R2 of docs/topics/plan.md §11.2). The body is read first: only
	// then does the server notice that the client went away.
	slow := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.Copy(io.Discard, r.Body)
		select {
		case <-time.After(10 * time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(slow.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err = NewClient(slow.URL, nil).Passage(ctx, bible.RV1960, mustBook("juan"), 15, 16, 16)
	if el := time.Since(start); el >= 2*time.Second {
		t.Errorf("took %v", el)
	}
	if e := kindOf(t, err); e.Kind != provider.KindTimeout {
		t.Errorf("kind = %s", e.Kind)
	}
}

// U-BOL-10: nvi is not served, and an empty batch is not sent: neither makes
// a request.
func TestVersions(t *testing.T) {
	t.Parallel()
	srv, _, calls := stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	c := NewClient(srv.URL, nil)
	if !c.Supports(bible.RV1960) || c.Supports(bible.NVI) || c.Supports("kjv") {
		t.Errorf("Supports: rv1960=%v nvi=%v kjv=%v", c.Supports(bible.RV1960), c.Supports(bible.NVI), c.Supports("kjv"))
	}
	got, err := c.Passage(context.Background(), bible.NVI, mustBook("juan"), 15, 16, 16)
	if got != nil || !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("Passage nvi: %+v, %v", got, err)
	}
	batch, err := c.Passages(context.Background(), bible.NVI, holySupper())
	if batch != nil || !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("Passages nvi: %+v, %v", batch, err)
	}
	batch, err = c.Passages(context.Background(), bible.RV1960, nil)
	if batch != nil || !errors.Is(err, errNoRefs) {
		t.Errorf("empty batch: %+v, %v", batch, err)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("%d requests, want none", n)
	}
}
