package app

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	gin.DefaultWriter = io.Discard
	gin.DefaultErrorWriter = io.Discard
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

// hangUpServer answers no request: it closes each connection as soon as the
// request arrives, so a client gets a network error. The network tests use it
// instead of the URL of a closed server, whose port is free again: under load,
// another test's server can take that port and answer. This one keeps its port
// until the test ends.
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

func do(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var r io.Reader
	if body != "" {
		r = strings.NewReader(body)
	}
	req := httptest.NewRequest(method, path, r)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decode[T any](t *testing.T, rec *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(rec.Body.Bytes(), &v); err != nil {
		t.Fatalf("response is not valid JSON: %v (%q)", err, rec.Body.String())
	}
	return v
}

var codePattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]+$`)

// assertError checks status, code and that the body satisfies the error
// envelope schema of docs/contract.md §4 (I-T-17 / I-F-18). It returns details.
func assertError(t *testing.T, rec *httptest.ResponseRecorder, status int, code string) map[string]any {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, want %d (body %s)", rec.Code, status, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("content-type = %q", ct)
	}
	body := decode[map[string]any](t, rec)
	if len(body) != 1 {
		t.Fatalf("envelope must only have the \"error\" key: %v", body)
	}
	e, ok := body["error"].(map[string]any)
	if !ok {
		t.Fatalf("error is not an object: %v", body)
	}
	for k := range e {
		if k != "code" && k != "message" && k != "details" {
			t.Errorf("unexpected key %q in error object", k)
		}
	}
	gotCode, _ := e["code"].(string)
	if gotCode != code || !codePattern.MatchString(gotCode) {
		t.Errorf("code = %q, want %q", gotCode, code)
	}
	if msg, _ := e["message"].(string); msg == "" {
		t.Error("message must be a non-empty string")
	}
	details, hasDetails := e["details"]
	if !hasDetails {
		return nil
	}
	dm, ok := details.(map[string]any)
	if !ok {
		t.Fatalf("details must be an object: %v", details)
	}
	return dm
}
