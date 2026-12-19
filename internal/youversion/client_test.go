package youversion

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
	"innovasis-bible-api/internal/secret"
)

// canary is never a real key (docs/topics/plan.md §12.6).
const canary = "canario-clave-0123456789"

// witness is put in error bodies: it must never reach an error message.
const witness = "cuerpo-testigo"

// request is what the fake server saw of one request.
type request struct {
	method, path, query, uri string
	header                   http.Header
	body                     string
}

// server is a fake YouVersion for one test. It records every request and the
// largest number of requests in flight at once.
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
		s.reqs = append(s.reqs, request{r.Method, r.URL.Path, r.URL.RawQuery, r.URL.RequestURI(), r.Header.Clone(), string(body)})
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
	return append([]request(nil), s.reqs...)
}

func (s *server) count() int { return len(s.requests()) }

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

func newClient(baseURL string) *Client {
	return NewClient(Options{BaseURL: baseURL, BibleID: 128, Key: secret.New(canary)})
}

// fakeClock is the clock of the pause and the cache in the tests.
type fakeClock struct {
	mu sync.Mutex
	t  time.Time
}

func newFakeClock() *fakeClock { return &fakeClock{t: time.Date(2026, 12, 15, 10, 0, 0, 0, time.UTC)} }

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

// okBible is valid metadata of edition 128.
const okBible = `{"id":128,"abbreviation":"NVI-S","copyright":"[NVI] Atribución A","promotional_content":"https://example.invalid/"}`

// passageHandler answers every passage with a clean placeholder text, and
// the metadata with okBible.
func passageHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/v1/bibles/128" {
		writeJSON(w, http.StatusOK, okBible)
		return
	}
	passage := strings.TrimPrefix(r.URL.Path, "/v1/bibles/128/passages/")
	writeJSON(w, http.StatusOK, fmt.Sprintf(`{"id":%q,"content":"Texto %s,  de prueba\n","reference":"x"}`, passage, passage))
}

func book(t *testing.T, slug string) bible.Book {
	t.Helper()
	b, ok := bible.BookBySlug(slug)
	if !ok {
		t.Fatalf("no book %s", slug)
	}
	return b
}

// checkErr checks the class of a YouVersion failure and U-YV-10: a
// *provider.Error from "youversion" whose message has neither the key nor
// any text ("Texto") nor the error body.
func checkErr(t *testing.T, name string, err error, kind provider.Kind, status int) *provider.Error {
	t.Helper()
	var perr *provider.Error
	if !errors.As(err, &perr) {
		t.Errorf("%s: err = %v, want a *provider.Error", name, err)
		return nil
	}
	if perr.Provider != provider.NameYouVersion || perr.Kind != kind || perr.UpstreamStatus != status {
		t.Errorf("%s: provider %q kind %q status %d, want youversion %q %d", name, perr.Provider, perr.Kind, perr.UpstreamStatus, kind, status)
	}
	msg := err.Error()
	for _, deny := range []string{canary, "Texto", "Atribución", witness} {
		if strings.Contains(msg, deny) {
			t.Errorf("%s: the error contains %q: %s", name, deny, msg)
		}
	}
	return perr
}

// U-YV-1: the requests: paths, query, headers, no body; the key only in
// X-YVP-App-Key.
func TestRequests(t *testing.T) {
	t.Parallel()
	s := newServer(t, passageHandler)
	c := newClient(s.URL + "/")
	if got, err := c.Attribution(context.Background(), bible.NVI); err != nil || got != "[NVI] Atribución A" {
		t.Fatalf("Attribution = %q, %v", got, err)
	}
	if _, err := c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16); err != nil {
		t.Fatalf("Passage: %v", err)
	}
	reqs := s.requests()
	if len(reqs) != 2 {
		t.Fatalf("requests = %d, want 2", len(reqs))
	}
	want := []struct{ path, query string }{{"/v1/bibles/128", ""}, {"/v1/bibles/128/passages/JHN.15.16", "format=text"}}
	for i, r := range reqs {
		if r.method != http.MethodGet || r.path != want[i].path || r.query != want[i].query || r.body != "" {
			t.Errorf("request %d = %s %s ? %q, body %d bytes", i, r.method, r.path, r.query, len(r.body))
		}
		if strings.Contains(r.uri, canary) {
			t.Errorf("request %d: the key is in the URL", i)
		}
		if len(r.header) != 3 || r.header.Get("X-YVP-App-Key") != canary ||
			r.header.Get("Accept") != "application/json" || r.header.Get("User-Agent") != "innovasis-bible-api" {
			names := make([]string, 0, len(r.header))
			for k := range r.header {
				names = append(names, k)
			}
			t.Errorf("request %d: headers %v; want exactly X-Yvp-App-Key, Accept and User-Agent", i, names)
		}
	}
}

// U-YV-2: one request per verse, in order, never two at once (R1), and the
// exact range; the first failure stops the reference.
func TestPassageSerial(t *testing.T) {
	t.Parallel()
	s := newServer(t, passageHandler)
	c := newClient(s.URL)
	verses, err := c.Passage(context.Background(), bible.NVI, book(t, "1-corintios"), 11, 23, 26)
	if err != nil {
		t.Fatalf("Passage: %v", err)
	}
	for i, v := range verses {
		if want := fmt.Sprintf("Texto 1CO.11.%d, de prueba", 23+i); v.Number != 23+i || v.Text != want {
			t.Errorf("verse %d = %d %q, want %d %q", i, v.Number, v.Text, 23+i, want)
		}
	}
	reqs := s.requests()
	if len(verses) != 4 || len(reqs) != 4 {
		t.Fatalf("verses = %d, requests = %d; want 4 and 4", len(verses), len(reqs))
	}
	for i, r := range reqs {
		if want := fmt.Sprintf("/v1/bibles/128/passages/1CO.11.%d", 23+i); r.path != want || r.query != "format=text" {
			t.Errorf("request %d = %s?%s, want %s?format=text", i, r.path, r.query, want)
		}
	}
	if s.maxInFlight != 1 {
		t.Errorf("max requests in flight = %d, want 1", s.maxInFlight)
	}

	failing := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/1CO.11.24") {
			writeJSON(w, http.StatusNotFound, `{"message":"Not Found","x":"`+witness+`"}`)
			return
		}
		passageHandler(w, r)
	})
	_, err = newClient(failing.URL).Passage(context.Background(), bible.NVI, book(t, "1-corintios"), 11, 23, 26)
	perr := checkErr(t, "404 on 1CO.11.24", err, provider.KindUpstreamStatus, http.StatusNotFound)
	if perr != nil && perr.Ref != "128 1CO.11.24" {
		t.Errorf("Ref = %q", perr.Ref)
	}
	if n := failing.count(); n != 2 {
		t.Errorf("requests = %d, want 2 (no request for 25 or 26)", n)
	}
}

// U-YV-3: invalid passages are invalid_payload; a valid one is cleaned with
// L5–L7 and its other fields are ignored.
func TestPassageInvalid(t *testing.T) {
	t.Parallel()
	body := func(b string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, b) }
	}
	cases := map[string]http.HandlerFunc{
		"other verse id":    body(`{"id":"JHN.15.17","content":"Texto A"}`),
		"range id":          body(`{"id":"JHN.15.16-17","content":"Texto A"}`),
		"lower case id":     body(`{"id":"jhn.15.16","content":"Texto A"}`),
		"numeric id":        body(`{"id":151516,"content":"Texto A"}`),
		"no id":             body(`{"content":"Texto A"}`),
		"no content":        body(`{"id":"JHN.15.16"}`),
		"null content":      body(`{"id":"JHN.15.16","content":null}`),
		"numeric content":   body(`{"id":"JHN.15.16","content":5}`),
		"empty content":     body(`{"id":"JHN.15.16","content":""}`),
		"blank content":     body(`{"id":"JHN.15.16","content":" \n "}`),
		"italics":           body(`{"id":"JHN.15.16","content":"Texto <i>A</i>"}`),
		"line break":        body(`{"id":"JHN.15.16","content":"Texto A<br>Texto B"}`),
		"entity":            body(`{"id":"JHN.15.16","content":"Texto A &amp; B"}`),
		"numeric reference": body(`{"id":"JHN.15.16","content":"Texto &#60; B"}`),
		"empty body":        body(``),
		"null body":         body(`null`),
		"array body":        body(`[]`),
		"string body":       body(`"Texto A"`),
		"broken JSON":       body(`{"id":"JHN.15.16","content":"Texto A"`),
		"trailing data":     body(`{"id":"JHN.15.16","content":"Texto A"} x`),
		"204": func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusNoContent)
		},
	}
	for name, h := range cases {
		s := newServer(t, h)
		_, err := newClient(s.URL).Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
		if perr := checkErr(t, name, err, provider.KindInvalidPayload, 0); perr != nil && perr.Ref != "128 JHN.15.16" {
			t.Errorf("%s: Ref = %q", name, perr.Ref)
		}
	}

	s := newServer(t, body(`{"id":"JHN.15.16","content":"Texto A,  texto B\n","reference":"Juan 15:16","extra":{"a":1}}`))
	verses, err := newClient(s.URL).Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
	if err != nil || len(verses) != 1 || verses[0].Number != 16 || verses[0].Text != "Texto A, texto B" {
		t.Errorf("valid passage: %+v, %v", verses, err)
	}
}

// U-YV-4: the attribution (D22).
func TestAttribution(t *testing.T) {
	t.Parallel()
	const promo = `"promotional_content":"https://example.invalid/"`
	valid := map[string]string{
		`{"id":128,"copyright":"  [NVI] Atribución A  ",` + promo + `}`:              "[NVI] Atribución A",
		`{"id":128,"copyright":"",` + promo + `}`:                                    "https://example.invalid/",
		`{"id":128,"copyright":"   ",` + promo + `}`:                                 "https://example.invalid/",
		`{"id":128,"copyright":null,` + promo + `}`:                                  "https://example.invalid/",
		`{"id":128,` + promo + `}`:                                                   "https://example.invalid/",
		`{"id":128,"copyright":"[NVI] Atribución\n  en dos líneas"}`:                 "[NVI] Atribución en dos líneas",
		`{"id":128,"copyright":"[NVI] Atribución A","title":"x","info":{"a":[1,2]}}`: "[NVI] Atribución A",
	}
	for body, want := range valid {
		s := newServer(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, body) })
		if got, err := newClient(s.URL).Attribution(context.Background(), bible.NVI); err != nil || got != want {
			t.Errorf("%s: %q, %v; want %q", body, got, err, want)
		}
	}
	invalid := []string{
		`{"id":128,"copyright":"","promotional_content":""}`,
		`{"id":128,"copyright":" ","promotional_content":null}`,
		`{"id":128}`,
		`{"id":128,"copyright":"<p>[NVI] Atribución A</p>",` + promo + `}`,
		`{"id":128,"copyright":"[NVI] Atribución &amp; A",` + promo + `}`,
		`{"id":128,"copyright":5,` + promo + `}`,
		`{"id":128,"copyright":"[NVI] Atribución A","promotional_content":5}`,
		`{"id":129,"copyright":"[NVI] Atribución A"}`,
		`{"id":"128","copyright":"[NVI] Atribución A"}`,
		`{"copyright":"[NVI] Atribución A"}`,
		``, `null`, `[]`, `"[NVI] Atribución A"`, `{"id":128,"copyright":"[NVI] Atribución A"`,
	}
	for _, body := range invalid {
		s := newServer(t, func(w http.ResponseWriter, _ *http.Request) { writeJSON(w, http.StatusOK, body) })
		_, err := newClient(s.URL).Attribution(context.Background(), bible.NVI)
		if perr := checkErr(t, body, err, provider.KindInvalidPayload, 0); perr != nil && perr.Ref != "128" {
			t.Errorf("%s: Ref = %q", body, perr.Ref)
		}
	}
}

// U-YV-5: every status outside 200–299 is upstream_status, its body is never
// shown, and a redirect is never followed.
func TestStatuses(t *testing.T) {
	t.Parallel()
	for _, status := range []int{401, 403, 404, 412, 422, 500, 502, 503, 504, 304} {
		s := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			writeJSON(w, status, `{"message":"`+witness+`"}`)
		})
		c := newClient(s.URL)
		_, err := c.Attribution(context.Background(), bible.NVI)
		checkErr(t, fmt.Sprintf("Attribution %d", status), err, provider.KindUpstreamStatus, status)
		_, err = c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
		checkErr(t, fmt.Sprintf("Passage %d", status), err, provider.KindUpstreamStatus, status)
	}

	target := newServer(t, passageHandler)
	redirect := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.RequestURI(), http.StatusFound)
	})
	c := newClient(redirect.URL)
	_, err := c.Attribution(context.Background(), bible.NVI)
	checkErr(t, "302", err, provider.KindUpstreamStatus, http.StatusFound)
	_, err = c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
	checkErr(t, "302 passage", err, provider.KindUpstreamStatus, http.StatusFound)
	if n := target.count(); n != 0 {
		t.Errorf("the redirect target got %d requests, want 0", n)
	}
}

// U-YV-6: a 429 with a valid Retry-After opens a pause (fake clock): no
// request goes out until it ends, and every call fails at once with the time
// left. Without a valid Retry-After there is no pause.
func TestRetryAfter(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	limited := true
	s := newServer(t, func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		l := limited
		mu.Unlock()
		if l {
			w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			w.Header().Set("Retry-After", "30")
			w.WriteHeader(http.StatusTooManyRequests)
			_, _ = io.WriteString(w, "Rate limit exceeded. "+witness)
			return
		}
		passageHandler(w, r)
	})
	clk := newFakeClock()
	c := newClient(s.URL)
	c.now = clk.now
	_, err := c.Attribution(context.Background(), bible.NVI)
	if perr := checkErr(t, "429", err, provider.KindUpstreamStatus, 429); perr != nil && perr.RetryAfter != 30*time.Second {
		t.Errorf("RetryAfter = %v, want 30s", perr.RetryAfter)
	}
	mu.Lock()
	limited = false
	mu.Unlock()

	clk.advance(10 * time.Second)
	_, err = c.Attribution(context.Background(), bible.NVI)
	if perr := checkErr(t, "paused Attribution", err, provider.KindUpstreamStatus, 429); perr != nil {
		if perr.RetryAfter != 20*time.Second || perr.Ref != "128 pausa Retry-After" {
			t.Errorf("paused: RetryAfter = %v, Ref = %q", perr.RetryAfter, perr.Ref)
		}
	}
	clk.advance(10*time.Second - time.Millisecond)
	_, err = c.Passage(context.Background(), bible.NVI, book(t, "juan"), 15, 16, 16)
	if perr := checkErr(t, "paused Passage", err, provider.KindUpstreamStatus, 429); perr != nil && perr.RetryAfter != 10*time.Second+time.Millisecond {
		t.Errorf("paused Passage: RetryAfter = %v", perr.RetryAfter)
	}
	if n := s.count(); n != 1 {
		t.Fatalf("requests during the pause: %d, want 1 (the 429)", n-1)
	}
	clk.advance(10*time.Second + time.Millisecond) // exactly 30 s after the 429
	if _, err := c.Attribution(context.Background(), bible.NVI); err != nil || s.count() != 2 {
		t.Errorf("at 30 s the call must go out: %v, requests = %d", err, s.count())
	}

	for _, ra := range []string{"", "-", "abc", "-1", "0", "000", "1.5", "+30", "30s", "Wed, 21 Oct 2026 07:28:00 GMT"} {
		s := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			if ra != "-" {
				w.Header().Set("Retry-After", ra)
			}
			w.WriteHeader(http.StatusTooManyRequests)
		})
		c := newClient(s.URL)
		c.now = newFakeClock().now
		for i := range 2 {
			_, err := c.Attribution(context.Background(), bible.NVI)
			if perr := checkErr(t, "Retry-After "+ra, err, provider.KindUpstreamStatus, 429); perr != nil && perr.RetryAfter != 0 {
				t.Errorf("Retry-After %q, call %d: RetryAfter = %v, want none", ra, i, perr.RetryAfter)
			}
		}
		if n := s.count(); n != 2 {
			t.Errorf("Retry-After %q: requests = %d, want 2 (no pause)", ra, n)
		}
	}

	for ra, want := range map[string]time.Duration{"999999": 24 * time.Hour, "86401": 24 * time.Hour, "0030": 30 * time.Second, "1": time.Second, " 7 ": 7 * time.Second} {
		s := newServer(t, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Retry-After", ra)
			w.WriteHeader(http.StatusTooManyRequests)
		})
		c := newClient(s.URL)
		c.now = newFakeClock().now
		_, err := c.Attribution(context.Background(), bible.NVI)
		if perr := checkErr(t, "Retry-After "+ra, err, provider.KindUpstreamStatus, 429); perr != nil && perr.RetryAfter != want {
			t.Errorf("Retry-After %q: RetryAfter = %v, want %v", ra, perr.RetryAfter, want)
		}
	}
}

// refusedURL refuses every connection. Nothing listens on port 1: it is
// reserved, and the system never gives it to a server opened with port 0, so
// no other test can take it (R5 of docs/topics/plan.md §13.1).
const refusedURL = "http://127.0.0.1:1"

// U-YV-7: network and deadline. The network errors are a connection cut
// without an answer and a refused one (R5). The slow side blocks until the
// request is cancelled (R2), with a cap of 10 s.
func TestNetworkAndTimeout(t *testing.T) {
	t.Parallel()
	_, err := newClient(hangUpServer(t).URL).Attribution(context.Background(), bible.NVI)
	checkErr(t, "server that hangs up", err, provider.KindNetwork, 0)

	// The deadline only matters behind a firewall that drops the packet: the
	// test then fails with a timeout instead of waiting.
	refusedCtx, cancelRefused := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelRefused()
	_, err = newClient(refusedURL).Attribution(refusedCtx, bible.NVI)
	checkErr(t, "refused connection", err, provider.KindNetwork, 0)

	slow := newServer(t, func(_ http.ResponseWriter, r *http.Request) {
		select {
		case <-r.Context().Done():
		case <-time.After(10 * time.Second):
		}
	})
	for name, call := range map[string]func(context.Context, *Client) error{
		"Attribution": func(ctx context.Context, c *Client) error { _, err := c.Attribution(ctx, bible.NVI); return err },
		"Passage": func(ctx context.Context, c *Client) error {
			_, err := c.Passage(ctx, bible.NVI, book(t, "juan"), 15, 16, 16)
			return err
		},
	} {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		start := time.Now()
		err := call(ctx, newClient(slow.URL))
		el := time.Since(start)
		cancel()
		checkErr(t, name+" timeout", err, provider.KindTimeout, 0)
		if el >= 2*time.Second {
			t.Errorf("%s: timeout after %v, want < 2s", name, el)
		}
	}
}

// U-YV-9: only nvi; rv1960 fails without any request.
func TestVersions(t *testing.T) {
	t.Parallel()
	s := newServer(t, passageHandler)
	c := newClient(s.URL)
	if !c.Supports(bible.NVI) || c.Supports(bible.RV1960) {
		t.Errorf("Supports: nvi %v, rv1960 %v", c.Supports(bible.NVI), c.Supports(bible.RV1960))
	}
	if _, err := c.Attribution(context.Background(), bible.RV1960); !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("Attribution(rv1960) = %v", err)
	}
	if _, err := c.Passage(context.Background(), bible.RV1960, book(t, "juan"), 15, 16, 16); !errors.Is(err, ErrUnsupportedVersion) {
		t.Errorf("Passage(rv1960) = %v", err)
	}
	if n := s.count(); n != 0 {
		t.Errorf("requests = %d, want 0", n)
	}
}
