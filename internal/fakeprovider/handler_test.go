package fakeprovider

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func get(t *testing.T, h http.Handler, path string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	return rec
}

// U-FAKE-1
func TestShapes(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})

	rec := get(t, h, "/api/read/nvi/juan/3/7")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	var obj map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &obj); err != nil {
		t.Fatalf("single verse must be a JSON object: %v (%s)", err, rec.Body.String())
	}
	if obj["number"] != float64(7) || obj["study"] != nil {
		t.Errorf("unexpected object: %v", obj)
	}
	if _, ok := obj["study"]; !ok {
		t.Error("single verse must carry study:null like upstream")
	}
	text, _ := obj["verse"].(string)
	if text != "[nvi] Juan 3:7 — texto de prueba" {
		t.Errorf("text = %q", text)
	}

	rec = get(t, h, "/api/read/rv1960/1-corintios/11/1-2")
	var arr []map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &arr); err != nil {
		t.Fatalf("range must be a JSON array: %v", err)
	}
	if len(arr) != 2 || arr[0]["number"] != float64(1) || arr[1]["number"] != float64(2) {
		t.Fatalf("unexpected array: %v", arr)
	}
	for _, v := range arr {
		if _, ok := v["study"]; ok {
			t.Error("range items omit study")
		}
		s := v["verse"].(string)
		if !strings.HasPrefix(s, "[rv1960] 1 Corintios 11:") || !strings.HasSuffix(s, "— texto de prueba") {
			t.Errorf("unexpected placeholder %q", s)
		}
	}

	if rec := get(t, h, "/api/checkhealth"); rec.Code != http.StatusOK {
		t.Errorf("checkhealth status = %d", rec.Code)
	}
}

// U-FAKE-2
func TestErrors(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})
	cases := map[string]string{
		"/api/read/kjv/juan/3/16":    "Invalid version",
		"/api/read/xyz/juan/3/16":    "Invalid version",
		"/api/read/nvi/xyz/3/16":     "Invalid book",
		"/api/read/nvi/juan/99/1":    "Invalid chapter",
		"/api/read/nvi/juan/abc/1":   "Invalid chapter",
		"/api/read/nvi/juan/3/7-7":   "Invalid range",
		"/api/read/nvi/juan/3/3-1":   "Invalid range",
		"/api/read/nvi/juan/3/a-b":   "Invalid range",
		"/api/read/nvi/juan/3/abc":   "Invalid range",
		"/api/read/rv1960/juan/3/0":  "Invalid range",
		"/api/read/rv1960/juan/3/-1": "Invalid range",
	}
	for path, want := range cases {
		rec := get(t, h, path)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d", path, rec.Code)
			continue
		}
		var body map[string]string
		_ = json.Unmarshal(rec.Body.Bytes(), &body)
		if body["error"] != want {
			t.Errorf("%s: error = %q, want %q", path, body["error"], want)
		}
	}
}

// U-FAKE-3
func TestOptions(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	h := NewHandler(Options{FailStatus: 500, Hook: func(*http.Request) { calls.Add(1) }})
	if rec := get(t, h, "/api/read/nvi/juan/3/16"); rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d", rec.Code)
	}
	if calls.Load() != 1 {
		t.Errorf("hook calls = %d", calls.Load())
	}

	slow := NewHandler(Options{Delay: 5 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodGet, "/api/read/nvi/juan/3/16", nil).WithContext(ctx)
	start := time.Now()
	slow.ServeHTTP(httptest.NewRecorder(), req)
	if el := time.Since(start); el > time.Second {
		t.Errorf("delay must honour request cancellation, took %v", el)
	}
}

func TestConfigFromEnv(t *testing.T) {
	t.Parallel()
	cfg, err := ConfigFromEnv(func(string) string { return "" })
	if err != nil || cfg.Addr != ":8081" || cfg.Options.Delay != 0 || cfg.Options.FailStatus != 0 {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	env := map[string]string{"FAKE_PROVIDER_ADDR": ":9999", "FAKE_PROVIDER_DELAY": "10s", "FAKE_PROVIDER_FAIL_STATUS": "503"}
	cfg, err = ConfigFromEnv(func(k string) string { return env[k] })
	if err != nil || cfg.Addr != ":9999" || cfg.Options.Delay != 10*time.Second || cfg.Options.FailStatus != 503 {
		t.Fatalf("overrides: %+v, %v", cfg, err)
	}
	for _, bad := range []map[string]string{
		{"FAKE_PROVIDER_DELAY": "soon"},
		{"FAKE_PROVIDER_DELAY": "-1s"},
		{"FAKE_PROVIDER_FAIL_STATUS": "boom"},
		{"FAKE_PROVIDER_FAIL_STATUS": "42"},
	} {
		if _, err := ConfigFromEnv(func(k string) string { return bad[k] }); err == nil {
			t.Errorf("expected error for %v", bad)
		}
	}
}
