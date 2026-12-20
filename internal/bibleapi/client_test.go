package bibleapi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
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
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

// stub starts a server that records the request path and answers with status/body.
func stub(t *testing.T, status int, body string) (*httptest.Server, func() string) {
	t.Helper()
	var mu sync.Mutex
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		path = r.URL.EscapedPath()
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}))
	t.Cleanup(srv.Close)
	return srv, func() string { mu.Lock(); defer mu.Unlock(); return path }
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

func kindOf(t *testing.T, err error) *Error {
	t.Helper()
	var e *Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *bibleapi.Error, got %T %v", err, err)
	}
	return e
}

// mustBook returns the registry entry for slug; the slugs used here exist.
func mustBook(slug string) bible.Book {
	b, ok := bible.BookBySlug(slug)
	if !ok {
		panic("unknown book slug " + slug)
	}
	return b
}

// U-API-10: every error carries Provider "bible-api", and the request path
// still uses the book slug (not the canonical number).
func TestErrorsNameTheProvider(t *testing.T) {
	t.Parallel()
	failing := map[string]*httptest.Server{}
	failing["upstream_status"], _ = stub(t, 503, `{"error":"x"}`)
	failing["invalid_payload"], _ = stub(t, 200, `[]`)
	failing["network"] = hangUpServer(t)
	for want, srv := range failing {
		_, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.RV1960, mustBook("juan"), 15, 16, 16)
		e := kindOf(t, err)
		if string(e.Kind) != want || e.Provider != provider.NameBibleAPI {
			t.Errorf("%s: got provider %q kind %q", want, e.Provider, e.Kind)
		}
		if !strings.HasPrefix(err.Error(), "bible-api ") {
			t.Errorf("%s: message %q does not name the provider", want, err.Error())
		}
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(200 * time.Millisecond):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := NewClient(srv.URL, nil).Passage(ctx, bible.RV1960, mustBook("juan"), 15, 16, 16)
	if e := kindOf(t, err); e.Kind != KindTimeout || e.Provider != provider.NameBibleAPI {
		t.Errorf("timeout: got provider %q kind %q", e.Provider, e.Kind)
	}

	ok, path := stub(t, 200, `{"verse":"[nvi] 1 Corintios 11:23 — texto de prueba","number":23}`)
	if _, err := NewClient(ok.URL, nil).Passage(context.Background(), bible.NVI, mustBook("1-corintios"), 11, 23, 23); err != nil {
		t.Fatal(err)
	}
	if p := path(); p != "/api/read/nvi/1-corintios/11/23" {
		t.Errorf("path = %q, want the slug, not the book number", p)
	}
}

// U-API-1
func TestSingleVerseObject(t *testing.T) {
	t.Parallel()
	srv, path := stub(t, 200, `{"verse":"[rv1960] Juan 3:16 — texto de prueba","number":16,"study":null,"id":123}`)
	got, err := NewClient(srv.URL+"/", nil).Passage(context.Background(), bible.RV1960, mustBook("juan"), 3, 16, 16)
	if err != nil {
		t.Fatal(err)
	}
	if p := path(); p != "/api/read/rv1960/juan/3/16" {
		t.Errorf("path = %q", p)
	}
	want := []Verse{{Number: 16, Text: "[rv1960] Juan 3:16 — texto de prueba"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

// U-API-2
func TestRangeArraySorted(t *testing.T) {
	t.Parallel()
	srv, path := stub(t, 200, `[
		{"verse":"d","number":26,"id":4},
		{"verse":"b","number":24,"id":2,"study":"x"},
		{"verse":"a","number":23,"id":1},
		{"verse":"c","number":25,"id":3}]`)
	got, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("1-corintios"), 11, 23, 26)
	if err != nil {
		t.Fatal(err)
	}
	if p := path(); p != "/api/read/nvi/1-corintios/11/23-26" {
		t.Errorf("path = %q", p)
	}
	want := []Verse{{Number: 23, Text: "a"}, {Number: 24, Text: "b"}, {Number: 25, Text: "c"}, {Number: 26, Text: "d"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

// U-API-3 (T-01): an object counts as exactly one verse, so it is valid for a
// single-verse reference and invalid for a range.
func TestShapeVersusCount(t *testing.T) {
	t.Parallel()
	single := map[string]string{
		"object":           `{"verse":"x","number":7,"study":null,"id":1}`,
		"array of one":     `[{"verse":"x","number":7}]`,
		"object no extras": `{"verse":"x","number":7}`,
	}
	for name, body := range single {
		srv, _ := stub(t, 200, body)
		got, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("genesis"), 2, 7, 7)
		if err != nil || len(got) != 1 || got[0].Number != 7 {
			t.Errorf("single verse, %s: %v, %v", name, got, err)
		}
	}

	ranges := map[string]struct {
		body     string
		from, to int
	}{
		"object for 23-26 (reviewer case)": {`{"verse":"x","number":23}`, 23, 26},
		"object for 1-2":                   {`{"verse":"x","number":2}`, 1, 2},
		"object with number inside range":  {`{"verse":"x","number":25,"study":null}`, 23, 26},
	}
	for name, tc := range ranges {
		srv, _ := stub(t, 200, tc.body)
		_, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("1-corintios"), 11, tc.from, tc.to)
		if e := kindOf(t, err); e.Kind != KindInvalidPayload {
			t.Errorf("%s: kind = %s", name, e.Kind)
		}
	}
}

// U-API-9 (T-01): the numbers must be exactly from..to.
func TestExactRange(t *testing.T) {
	t.Parallel()
	arr := func(nums ...int) string {
		parts := make([]string, len(nums))
		for i, n := range nums {
			parts[i] = fmt.Sprintf(`{"verse":"v%d","number":%d}`, n, n)
		}
		return "[" + strings.Join(parts, ",") + "]"
	}
	invalid := []struct {
		name     string
		body     string
		from, to int
	}{
		{"missing last (reviewer repro)", arr(23, 24, 25), 23, 26},
		{"missing first", arr(24, 25, 26), 23, 26},
		{"gap", arr(23, 24, 26), 23, 26},
		{"extra after range", arr(23, 24, 25, 26, 27), 23, 26},
		{"extra before range", arr(22, 23, 24, 25, 26), 23, 26},
		{"repeated", arr(23, 24, 25, 25, 26), 23, 26},
		{"array of one for a range", arr(23), 23, 26},
		{"two-verse range with one", arr(19), 19, 20},
		{"repeated single verse", arr(16, 16), 16, 16},
		{"wrong single verse", arr(17), 16, 16},
		{"empty array", arr(), 16, 16},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv, _ := stub(t, 200, tc.body)
			got, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("1-corintios"), 11, tc.from, tc.to)
			if got != nil {
				t.Errorf("verses must be nil on error, got %+v", got)
			}
			if e := kindOf(t, err); e.Kind != KindInvalidPayload || e.UpstreamStatus != 0 {
				t.Errorf("got %+v", e)
			}
		})
	}

	srv, _ := stub(t, 200, arr(26, 24, 23, 25))
	got, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("1-corintios"), 11, 23, 26)
	if err != nil {
		t.Fatalf("exact but unordered range rejected: %v", err)
	}
	want := []Verse{{Number: 23, Text: "v23"}, {Number: 24, Text: "v24"}, {Number: 25, Text: "v25"}, {Number: 26, Text: "v26"}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v", got)
	}
}

// U-API-4
func TestWhitespaceCollapsed(t *testing.T) {
	t.Parallel()
	srv, _ := stub(t, 200, `{"verse":"  a,  b\n c\t ","number":1}`)
	got, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.NVI, mustBook("genesis"), 1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Text != "a, b c" {
		t.Errorf("text = %q", got[0].Text)
	}
}

// U-API-5
func TestInvalidPayload(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"empty body":     ``,
		"whitespace":     "  \n",
		"null":           `null`,
		"empty array":    `[]`,
		"empty object":   `{}`,
		"broken json":    `{"verse":`,
		"string":         `"texto"`,
		"number":         `42`,
		"empty verse":    `[{"verse":"","number":1}]`,
		"blank verse":    `[{"verse":"   ","number":1}]`,
		"out of range":   `[{"verse":"x","number":9}]`,
		"zero number":    `[{"verse":"x","number":0}]`,
		"string number":  `[{"verse":"x","number":"1"}]`,
		"float number":   `[{"verse":"x","number":1.5}]`,
		"verse not text": `[{"verse":5,"number":1}]`,
		"duplicates":     `[{"verse":"x","number":1},{"verse":"y","number":1}]`,
		"trailing data":  `[{"verse":"x","number":1}] []`,
	}
	for name, body := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			srv, _ := stub(t, 200, body)
			_, err := NewClient(srv.URL, nil).Passage(context.Background(), bible.RV1960, mustBook("genesis"), 1, 1, 2)
			if e := kindOf(t, err); e.Kind != KindInvalidPayload {
				t.Errorf("kind = %s", e.Kind)
			}
		})
	}
}

// U-API-6
func TestUpstreamStatus(t *testing.T) {
	t.Parallel()
	for _, status := range []int{400, 404, 500, 503, 301} {
		srv, _ := stub(t, status, `{"error":"Invalid book"}`)
		hc := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
		_, err := NewClient(srv.URL, hc).Passage(context.Background(), bible.RV1960, mustBook("juan"), 3, 16, 16)
		e := kindOf(t, err)
		if e.Kind != KindUpstreamStatus || e.UpstreamStatus != status {
			t.Errorf("status %d: got %+v", status, e)
		}
	}
}

// refusedURL refuses every connection. Nothing listens on port 1: it is
// reserved, and the system never gives it to a server opened with port 0, so
// no other test can take it (R5 of docs/topics/plan.md §13.1).
const refusedURL = "http://127.0.0.1:1"

// U-API-7: a connection cut without an answer, and a refused one (R5).
func TestNetworkError(t *testing.T) {
	t.Parallel()
	_, err := NewClient(hangUpServer(t).URL, nil).Passage(context.Background(), bible.RV1960, mustBook("juan"), 3, 16, 16)
	if e := kindOf(t, err); e.Kind != KindNetwork {
		t.Errorf("kind = %s", e.Kind)
	}
	if err.Error() == "" {
		t.Error("empty error message")
	}

	// The deadline only matters behind a firewall that drops the packet: the
	// test then fails with a timeout instead of waiting.
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, err = NewClient(refusedURL, nil).Passage(ctx, bible.RV1960, mustBook("juan"), 3, 16, 16)
	if e := kindOf(t, err); e.Kind != KindNetwork {
		t.Errorf("refused connection: kind = %s (%v)", e.Kind, err)
	}
}

// U-API-8: the server waits until the request is cancelled (10 s at most) and
// the 50 ms deadline cuts it. The clock only shows that nobody waited for the
// 10 s (R2 of docs/topics/plan.md §11.2).
func TestTimeout(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(10 * time.Second):
		case <-r.Context().Done():
		}
	}))
	t.Cleanup(srv.Close)
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := NewClient(srv.URL, nil).Passage(ctx, bible.RV1960, mustBook("juan"), 3, 16, 16)
	if el := time.Since(start); el >= 2*time.Second {
		t.Errorf("took %v", el)
	}
	if e := kindOf(t, err); e.Kind != KindTimeout {
		t.Errorf("kind = %s", e.Kind)
	}
}
