package bolls

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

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

func mustBook(slug string) bible.Book {
	b, ok := bible.BookBySlug(slug)
	if !ok {
		panic("unknown book slug " + slug)
	}
	return b
}

// item is one object of the inner array, like bolls.life sends it.
func item(book, chapter, verse int, text string) map[string]any {
	return map[string]any{"pk": book*1000000 + chapter*1000 + verse, "translation": "RV1960",
		"book": book, "chapter": chapter, "verse": verse, "text": text}
}

// answer wraps the objects in the single inner array of one translation.
func answer(items ...map[string]any) string {
	if items == nil {
		items = []map[string]any{}
	}
	b, err := json.Marshal([][]map[string]any{items})
	if err != nil {
		panic(err)
	}
	return string(b)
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

// U-BOL-1
func TestRequest(t *testing.T) {
	t.Parallel()
	srv, last, _ := stub(t, 200, "application/json", cor11(23, 24, 25, 26))
	if _, err := passage(t, srv.URL+"/", "1-corintios", 11, 23, 26); err != nil {
		t.Fatal(err)
	}
	got := last()
	if got.method != http.MethodPost || got.path != "/get-paralel-verses/" || got.contentType != "application/json" {
		t.Errorf("request = %s %s (%s)", got.method, got.path, got.contentType)
	}
	if want := `{"translations":["RV1960"],"verses":[23,24,25,26],"book":46,"chapter":11}`; got.body != want {
		t.Errorf("body = %s\nwant   %s", got.body, want)
	}

	srv, last, _ = stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	if _, err := passage(t, srv.URL, "juan", 15, 16, 16); err != nil {
		t.Fatal(err)
	}
	if want := `{"translations":["RV1960"],"verses":[16],"book":43,"chapter":15}`; last().body != want {
		t.Errorf("body = %s\nwant   %s", last().body, want)
	}
}

// U-BOL-2
func TestValidAnswer(t *testing.T) {
	t.Parallel()
	items := []map[string]any{
		item(46, 11, 26, "Texto D"),
		item(46, 11, 24, "Texto B"),
		item(46, 11, 23, "Texto A"),
		item(46, 11, 25, "Texto C"),
	}
	items[1]["comment"] = "Nota del traductor: marcador <sup>1</sup>"
	srv, _, _ := stub(t, 200, "application/json", answer(items...))
	got, err := passage(t, srv.URL, "1-corintios", 11, 23, 26)
	if err != nil {
		t.Fatal(err)
	}
	want := []provider.Verse{{Number: 23, Text: "Texto A"}, {Number: 24, Text: "Texto B"}, {Number: 25, Text: "Texto C"}, {Number: 26, Text: "Texto D"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
	for _, v := range got {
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

// U-BOL-5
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
}

// U-BOL-6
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
}

// U-BOL-7 (T-01): the numbers must be exactly from..to.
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
		{"single missing", nil, 16, 16},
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
}

// U-BOL-8
func TestUpstreamStatus(t *testing.T) {
	t.Parallel()
	for _, status := range []int{400, 404, 429, 500, 503} {
		ct, body := "application/json", `{"error":"x"}`
		if status == 400 {
			ct, body = "text/html; charset=utf-8", "Body json is incorrect"
		}
		srv, _, _ := stub(t, status, ct, body)
		_, err := passage(t, srv.URL, "juan", 15, 16, 16)
		if e := kindOf(t, err); e.Kind != provider.KindUpstreamStatus || e.UpstreamStatus != status {
			t.Errorf("status %d: got %+v", status, e)
		}
	}

	// D11: a redirect is not followed, not even to a server that would answer well.
	target, _, targetCalls := stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	redirect := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+"/get-paralel-verses/", http.StatusMovedPermanently)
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

// U-BOL-9
func TestNetworkAndTimeout(t *testing.T) {
	t.Parallel()
	closed := httptest.NewServer(http.NotFoundHandler())
	closedURL := closed.URL
	closed.Close()
	_, err := passage(t, closedURL, "juan", 15, 16, 16)
	if e := kindOf(t, err); e.Kind != provider.KindNetwork {
		t.Errorf("kind = %s", e.Kind)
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

// U-BOL-10
func TestVersions(t *testing.T) {
	t.Parallel()
	srv, _, calls := stub(t, 200, "application/json", answer(item(43, 15, 16, "Texto")))
	c := NewClient(srv.URL, nil)
	if !c.Supports(bible.RV1960) || c.Supports(bible.NVI) || c.Supports("kjv") {
		t.Errorf("Supports: rv1960=%v nvi=%v kjv=%v", c.Supports(bible.RV1960), c.Supports(bible.NVI), c.Supports("kjv"))
	}
	got, err := c.Passage(context.Background(), bible.NVI, mustBook("juan"), 15, 16, 16)
	if got != nil || !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("nvi: %+v, %v", got, err)
	}
	if n := calls.Load(); n != 0 {
		t.Errorf("nvi made %d requests", n)
	}
}
