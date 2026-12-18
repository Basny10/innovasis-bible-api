package fakeprovider

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// canary is never a real key (docs/topics/plan.md §12.6).
const canary = "canario-clave-0123456789"

// getYV sends GET path with the key header set to key (none if absent).
func getYV(t *testing.T, h http.Handler, path string, key *string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if key != nil {
		req.Header.Set(YVKeyHeader, *key)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func ptr(s string) *string { return &s }

// U-FAKE-7: the YouVersion routes.
func TestYouVersionRoutes(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})
	key := ptr("cualquier-valor")

	for _, id := range []string{"128", "2664", "1637"} {
		rec := getYV(t, h, "/v1/bibles/"+id, key)
		var b yvBible
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &b) != nil {
			t.Fatalf("bible %s: %d %s", id, rec.Code, rec.Body.String())
		}
		if fmt.Sprint(b.ID) != id || b.Copyright != YVAttribution || b.PromotionalContent != YVPromotional ||
			b.Title != "[marcador] NVI "+id || b.LanguageTag != "es" || rec.Header().Get("Cache-Control") != "" {
			t.Errorf("bible %s: %+v", id, b)
		}
		if !strings.Contains(rec.Body.String(), `"id":`+id+`,`) {
			t.Errorf("bible %s: the id must be the integer asked for: %s", id, rec.Body.String())
		}
	}
	if rec := getYV(t, h, "/v1/bibles/999", key); rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != `{"message":"Not Found"}` {
		t.Errorf("bible 999: %d %s", rec.Code, rec.Body.String())
	}

	for _, path := range []string{"/v1/bibles/128/passages/JHN.15.16", "/v1/bibles/128/passages/JHN.15.16?format=text"} {
		rec := getYV(t, h, path, key)
		var p map[string]any
		if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &p) != nil {
			t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
		content, _ := p["content"].(string)
		if p["id"] != "JHN.15.16" || p["reference"] != "Juan 15:16" || len(p) != 3 ||
			content != "[NVI] Juan 15:16 —  texto de prueba,\nYouVersion" {
			t.Errorf("%s: %v", path, p)
		}
		if !strings.Contains(content, "—  ") || !strings.Contains(content, "\n") || !strings.HasPrefix(content, "[NVI]") {
			t.Errorf("%s: the raw content must need L5: %q", path, content)
		}
	}
	if rec := getYV(t, h, "/v1/bibles/2664/passages/1CO.11.23", key); rec.Code != http.StatusOK ||
		!strings.Contains(rec.Body.String(), `"id":"1CO.11.23"`) || !strings.Contains(rec.Body.String(), "1 Corintios 11:23") {
		t.Errorf("1CO.11.23: %d %s", rec.Code, rec.Body.String())
	}

	for _, passage := range []string{"JHN.15.16-17", "JHN.15", "XXX.1.1", "JHN.22.1", "JHN.15.177", "jhn.15.16", "JHN.15.016", "JHN.0.1", "JHN.15.0"} {
		if rec := getYV(t, h, "/v1/bibles/128/passages/"+passage, key); rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d %s", passage, rec.Code, rec.Body.String())
		}
	}
	if rec := getYV(t, h, "/v1/bibles/999/passages/JHN.15.16", key); rec.Code != http.StatusNotFound {
		t.Errorf("unknown edition: %d", rec.Code)
	}
	for _, q := range []string{"format=html", "format=", "format=text&format=html"} {
		if rec := getYV(t, h, "/v1/bibles/128/passages/JHN.15.16?"+q, key); rec.Code != http.StatusUnprocessableEntity ||
			strings.TrimSpace(rec.Body.String()) != `{"message":"Request validation failed"}` {
			t.Errorf("%s: %d %s", q, rec.Code, rec.Body.String())
		}
	}

	for name, k := range map[string]*string{"no header": nil, "empty header": ptr("")} {
		for _, path := range []string{"/v1/bibles/128", "/v1/bibles/128/passages/JHN.15.16"} {
			rec := getYV(t, h, path, k)
			if rec.Code != http.StatusUnauthorized ||
				strings.TrimSpace(rec.Body.String()) != `{"fault":{"faultstring":"Failed to resolve API Key variable"}}` {
				t.Errorf("%s %s: %d %s", name, path, rec.Code, rec.Body.String())
			}
		}
	}
	if rec := getYV(t, h, "/v1/bibles/128", ptr(canary)); rec.Code != http.StatusOK {
		t.Errorf("any key value must be accepted: %d", rec.Code)
	}
}

// U-FAKE-8: YVFailStatus, YVDelay and YVCacheControl; each family of options
// only affects its own routes.
func TestYouVersionOptions(t *testing.T) {
	t.Parallel()
	key := ptr(canary)
	bodies := map[int]string{
		401: `{"fault":{"faultstring":"Invalid ApiKey"}}`,
		403: `{"message":"Forbidden"}`,
		404: `{"message":"Not Found"}`,
		422: `{"message":"Request validation failed"}`,
		429: "Rate limit exceeded.",
		503: `{"message":"fake failure"}`,
	}
	for status, body := range bodies {
		h := NewHandler(Options{YVFailStatus: status, YVCacheControl: "public, max-age=60"})
		for _, path := range []string{"/v1/bibles/128", "/v1/bibles/128/passages/JHN.15.16?format=text"} {
			rec := getYV(t, h, path, key)
			if rec.Code != status || strings.TrimSpace(rec.Body.String()) != body || rec.Header().Get("Cache-Control") != "" {
				t.Errorf("YVFailStatus %d %s: %d %q, Cache-Control %q", status, path, rec.Code, rec.Body.String(), rec.Header().Get("Cache-Control"))
			}
			if status == 429 && (rec.Header().Get("Retry-After") != "30" || rec.Header().Get("Content-Type") != "text/plain; charset=utf-8") {
				t.Errorf("429: Retry-After %q, Content-Type %q", rec.Header().Get("Retry-After"), rec.Header().Get("Content-Type"))
			}
		}
		// The key check comes first.
		if rec := getYV(t, h, "/v1/bibles/128", nil); rec.Code != http.StatusUnauthorized ||
			!strings.Contains(rec.Body.String(), "Failed to resolve API Key variable") {
			t.Errorf("YVFailStatus %d without a key: %d %s", status, rec.Code, rec.Body.String())
		}
	}

	cached := NewHandler(Options{YVCacheControl: "public, max-age=60"})
	for _, path := range []string{"/v1/bibles/128", "/v1/bibles/128/passages/JHN.15.16"} {
		if rec := getYV(t, cached, path, key); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "public, max-age=60" {
			t.Errorf("YVCacheControl %s: %d %q", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
	for _, path := range []string{"/v1/bibles/999", "/v1/bibles/128/passages/JHN.22.1", "/v1/bibles/128/passages/JHN.15.16?format=html"} {
		if rec := getYV(t, cached, path, key); rec.Code == http.StatusOK || rec.Header().Get("Cache-Control") != "" {
			t.Errorf("YVCacheControl must only go on 200s: %s %d %q", path, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}
	if rec := getYV(t, cached, "/api/read/nvi/juan/15/16", nil); rec.Header().Get("Cache-Control") != "" {
		t.Error("YVCacheControl must not affect Bible API")
	}

	slow := NewHandler(Options{YVDelay: 5 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/v1/bibles/128", nil).WithContext(ctx)
	req.Header.Set(YVKeyHeader, canary)
	start := time.Now()
	slow.ServeHTTP(httptest.NewRecorder(), req)
	if el := time.Since(start); el > time.Second {
		t.Errorf("YVDelay must honour request cancellation, took %v", el)
	}

	// The options of Bible API and bolls.life do not affect /v1/…
	others := NewHandler(Options{Delay: 5 * time.Second, FailStatus: 500, Empty: true, BollsDelay: 5 * time.Second, BollsFailStatus: 429})
	start = time.Now()
	for _, path := range []string{"/v1/bibles/128", "/v1/bibles/128/passages/JHN.15.16"} {
		if rec := getYV(t, others, path, key); rec.Code != http.StatusOK {
			t.Errorf("other options must not affect %s: %d", path, rec.Code)
		}
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("Delay and BollsDelay must not affect /v1/…, took %v", el)
	}

	// …and the YouVersion options do not affect the other routes.
	yv := NewHandler(Options{YVDelay: 5 * time.Second, YVFailStatus: 503, YVCacheControl: "max-age=60"})
	start = time.Now()
	if rec := get(t, yv, "/api/read/rv1960/juan/15/16"); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Errorf("YouVersion options must not affect Bible API: %d", rec.Code)
	}
	if rec := post(t, yv, "/get-verses/", `[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]}]`); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Errorf("YouVersion options must not affect bolls.life: %d", rec.Code)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("YVDelay must not affect the other routes, took %v", el)
	}
}

// U-FAKE-9: FAKE_YV_* variables.
func TestConfigFromEnvYouVersion(t *testing.T) {
	t.Parallel()
	cfg, err := ConfigFromEnv(func(string) string { return "" })
	if err != nil || cfg.Options.YVDelay != 0 || cfg.Options.YVFailStatus != 0 || cfg.Options.YVCacheControl != "" {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	env := map[string]string{"FAKE_YV_DELAY": "10s", "FAKE_YV_FAIL_STATUS": "403", "FAKE_YV_CACHE_CONTROL": "  public, max-age=60  "}
	cfg, err = ConfigFromEnv(func(k string) string { return env[k] })
	if err != nil || cfg.Options.YVDelay != 10*time.Second || cfg.Options.YVFailStatus != 403 || cfg.Options.YVCacheControl != "public, max-age=60" {
		t.Fatalf("overrides: %+v, %v", cfg, err)
	}
	cfg, err = ConfigFromEnv(func(k string) string { return map[string]string{"FAKE_YV_CACHE_CONTROL": "cualquier texto"}[k] })
	if err != nil || cfg.Options.YVCacheControl != "cualquier texto" {
		t.Fatalf("any text: %+v, %v", cfg, err)
	}
	for _, bad := range []map[string]string{
		{"FAKE_YV_DELAY": "-1s"},
		{"FAKE_YV_DELAY": "pronto"},
		{"FAKE_YV_FAIL_STATUS": "99"},
		{"FAKE_YV_FAIL_STATUS": "600"},
		{"FAKE_YV_FAIL_STATUS": "abc"},
	} {
		if _, err := ConfigFromEnv(func(k string) string { return bad[k] }); err == nil {
			t.Errorf("expected error for %v", bad)
		}
	}
}

// LogRequests writes one line per request with the method, the path and the
// status, and nothing else: no key header, no query, no body (D29).
func TestLogRequests(t *testing.T) {
	t.Parallel()
	var buf bytes.Buffer
	h := LogRequests(NewHandler(Options{}), slog.New(slog.NewTextHandler(&buf, nil)))
	getYV(t, h, "/v1/bibles/128/passages/JHN.15.16?format=text", ptr(canary))
	getYV(t, h, "/v1/bibles/128", nil)
	get(t, h, "/api/read/nvi/juan/15/16")
	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	want := []string{
		"method=GET path=/v1/bibles/128/passages/JHN.15.16 status=200",
		"method=GET path=/v1/bibles/128 status=401",
		"method=GET path=/api/read/nvi/juan/15/16 status=200",
	}
	if len(lines) != len(want) {
		t.Fatalf("lines = %d, want %d: %s", len(lines), len(want), buf.String())
	}
	for i, w := range want {
		if !strings.Contains(lines[i], `msg="fake request" `+w) {
			t.Errorf("line %d = %s, want %s", i, lines[i], w)
		}
	}
	for _, deny := range []string{canary, "format", "texto de prueba", "Failed to resolve"} {
		if strings.Contains(buf.String(), deny) {
			t.Errorf("the log contains %q: %s", deny, buf.String())
		}
	}
}
