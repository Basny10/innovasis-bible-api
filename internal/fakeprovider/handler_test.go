package fakeprovider

import (
	"context"
	"encoding/json"
	"fmt"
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
	if err != nil || cfg.Addr != ":8081" || cfg.Options.Delay != 0 || cfg.Options.FailStatus != 0 ||
		cfg.Options.Empty || cfg.Options.BollsDelay != 0 || cfg.Options.BollsFailStatus != 0 {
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

func post(t *testing.T, h http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, path, strings.NewReader(body)))
	return rec
}

// The deprecated POST /get-paralel-verses/, until the client moves to
// /get-verses/ (task 27 of docs/topics/plan.md §11.4).
func TestBollsParalelShapes(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})
	rec := post(t, h, "/get-paralel-verses/", `{"translations":["RV1960","NVI","XX"],"verses":[26,23],"book":46,"chapter":11}`)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, content type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "<br>") {
		t.Errorf("markup must go out unescaped, like bolls.life: %s", rec.Body.String())
	}
	var out [][]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("not [[…]]: %v", err)
	}
	if len(out) != 3 || len(out[0]) != 2 || len(out[1]) != 2 || len(out[2]) != 2 {
		t.Fatalf("one inner array per translation, one object per verse: %v", out)
	}
	for i, n := range []float64{26, 23} { // requested order
		rv := out[0][i]
		if rv["translation"] != "RV1960" || rv["book"] != float64(46) || rv["chapter"] != float64(11) || rv["verse"] != n ||
			rv["pk"] != 46011000+n {
			t.Errorf("RV1960 object %d = %v", i, rv)
		}
		want := fmt.Sprintf("[RV1960] 1 Corintios 11:%d —  texto de prueba,<br>respaldo bolls", int(n))
		if rv["text"] != want {
			t.Errorf("RV1960 text = %q, want %q", rv["text"], want)
		}
		if nvi := out[1][i]; nvi["text"] != BollsNotice || nvi["verse"] != n || nvi["translation"] != "NVI" {
			t.Errorf("NVI object %d = %v", i, nvi)
		}
		if xx := out[2][i]; len(xx) != 1 || xx["translation"] != "XX" {
			t.Errorf("unknown translation must be {\"translation\":…} only: %v", xx)
		}
	}
	if !strings.Contains(BollsNotice, "<a ") {
		t.Error("the synthetic notice must carry an <a> tag, like the real one")
	}

	missing := map[string]string{
		"book 67":     `{"translations":["RV1960"],"verses":[1],"book":67,"chapter":1}`,
		"book 0":      `{"translations":["RV1960"],"verses":[1],"book":0,"chapter":1}`,
		"chapter 22":  `{"translations":["RV1960"],"verses":[1],"book":43,"chapter":22}`,
		"verse 177":   `{"translations":["RV1960"],"verses":[177],"book":19,"chapter":119}`,
		"verse 0":     `{"translations":["RV1960"],"verses":[0],"book":43,"chapter":15}`,
		"nvi book 67": `{"translations":["NVI"],"verses":[1],"book":67,"chapter":1}`,
	}
	for name, body := range missing {
		rec := post(t, h, "/get-paralel-verses/", body)
		var out [][]map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK || len(out) != 1 || len(out[0]) != 1 {
			t.Errorf("%s: %d %s", name, rec.Code, rec.Body.String())
			continue
		}
		if obj := out[0][0]; len(obj) != 1 || obj["translation"] == nil {
			t.Errorf("%s: want only the translation, got %v", name, obj)
		}
	}
	if rec := post(t, h, "/get-paralel-verses/", `{"translations":["RV1960"],"verses":[176],"book":19,"chapter":119}`); !strings.Contains(rec.Body.String(), `"verse":176`) {
		t.Errorf("Salmos 119:176 exists: %s", rec.Body.String())
	}

	for _, body := range []string{`{}`, `{"translations":["RV1960"],"verses":[1],"book":43}`, `{"translations":`, ``, `[1]`} {
		rec := post(t, h, "/get-paralel-verses/", body)
		if rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
			rec.Body.String() != "Body json is incorrect" {
			t.Errorf("body %q: %d %q %q", body, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
		}
	}
}

// U-FAKE-4: POST /get-verses/ emulates bolls.life (docs/topics/plan.md §11.3.2).
func TestBollsShapes(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})
	rec := post(t, h, "/get-verses/", `[{"translation":"RV1960","book":46,"chapter":11,"verses":[26,23]},`+
		`{"translation":"NVI","book":43,"chapter":15,"verses":[16]},{"translation":"XX","book":43,"chapter":15,"verses":[16]}]`)
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Header().Get("Content-Type"), "application/json") {
		t.Fatalf("status %d, content type %q", rec.Code, rec.Header().Get("Content-Type"))
	}
	if !strings.Contains(rec.Body.String(), "<br>") {
		t.Errorf("markup must go out unescaped, like bolls.life: %s", rec.Body.String())
	}
	var out [][]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("not [[…]]: %v", err)
	}
	if len(out) != 3 || len(out[0]) != 2 || len(out[1]) != 1 || len(out[2]) != 0 {
		t.Fatalf("one inner array per element, one object per existing verse: %v", out)
	}
	for i, n := range []float64{26, 23} { // requested order
		rv := out[0][i]
		if rv["translation"] != "RV1960" || rv["book"] != float64(46) || rv["chapter"] != float64(11) || rv["verse"] != n ||
			rv["pk"] != 46011000+n {
			t.Errorf("RV1960 object %d = %v", i, rv)
		}
		want := fmt.Sprintf("[RV1960] 1 Corintios 11:%d —  texto de prueba,<br>respaldo bolls", int(n))
		if rv["text"] != want {
			t.Errorf("RV1960 text = %q, want %q", rv["text"], want)
		}
	}
	if nvi := out[1][0]; nvi["text"] != BollsNotice || nvi["translation"] != "NVI" || nvi["book"] != float64(43) ||
		nvi["chapter"] != float64(15) || nvi["verse"] != float64(16) {
		t.Errorf("NVI object = %v", nvi)
	}

	// What does not exist is omitted, as the real endpoint does.
	omitted := map[string]string{
		"translation XX": `[{"translation":"XX","book":43,"chapter":15,"verses":[16]}]`,
		"book 67":        `[{"translation":"RV1960","book":67,"chapter":1,"verses":[1]}]`,
		"book 0":         `[{"translation":"RV1960","book":0,"chapter":1,"verses":[1]}]`,
		"chapter 22":     `[{"translation":"RV1960","book":43,"chapter":22,"verses":[1]}]`,
		"chapter 0":      `[{"translation":"RV1960","book":43,"chapter":0,"verses":[1]}]`,
		"verse 177":      `[{"translation":"RV1960","book":19,"chapter":119,"verses":[177]}]`,
		"verse 0":        `[{"translation":"RV1960","book":43,"chapter":15,"verses":[0]}]`,
		"no verses":      `[{"translation":"RV1960","book":43,"chapter":15,"verses":[]}]`,
		"nvi book 67":    `[{"translation":"NVI","book":67,"chapter":1,"verses":[1]}]`,
	}
	for name, body := range omitted {
		rec := post(t, h, "/get-verses/", body)
		var out [][]map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || rec.Code != http.StatusOK || len(out) != 1 || len(out[0]) != 0 {
			t.Errorf("%s: want [[]], got %d %s", name, rec.Code, rec.Body.String())
		}
	}
	rec = post(t, h, "/get-verses/", `[{"translation":"RV1960","book":19,"chapter":119,"verses":[177,176]},{"translation":"RV1960","book":67,"chapter":1,"verses":[1]}]`)
	out = nil
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil || len(out) != 2 || len(out[0]) != 1 || out[0][0]["verse"] != float64(176) || len(out[1]) != 0 {
		t.Errorf("a missing verse is omitted and the rest stays, an inner [] keeps its place: %s", rec.Body.String())
	}

	for _, body := range []string{
		``, `{}`, `[]`, `[1]`, `[null]`, `[{"translation":`,
		`{"translations":["RV1960"],"verses":[1],"book":43,"chapter":15}`,
		`[{"translation":"RV1960","book":43,"chapter":15}]`,
		`[{"book":43,"chapter":15,"verses":[16]}]`,
		`[{"translation":"RV1960","book":"43","chapter":15,"verses":[16]}]`,
		`[{"translation":"RV1960","book":43,"chapter":15,"verses":["16"]}]`,
		`[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]},{"translation":"RV1960","book":43}]`,
	} {
		rec := post(t, h, "/get-verses/", body)
		if rec.Code != http.StatusBadRequest || rec.Header().Get("Content-Type") != "text/html; charset=utf-8" ||
			rec.Body.String() != "Body json is incorrect" {
			t.Errorf("body %q: %d %q %q", body, rec.Code, rec.Header().Get("Content-Type"), rec.Body.String())
		}
	}
}

// U-FAKE-5: Empty, BollsFailStatus (429, as when bolls.life limits the rate)
// and BollsDelay; each option only affects its own route.
func TestBollsAndEmptyOptions(t *testing.T) {
	t.Parallel()
	const bollsBody = `[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]}]`

	empty := NewHandler(Options{Empty: true})
	for _, path := range []string{"/api/read/rv1960/juan/15/16", "/api/read/nvi/1-corintios/11/23-26"} {
		if rec := get(t, empty, path); rec.Code != http.StatusOK || strings.TrimSpace(rec.Body.String()) != "[]" {
			t.Errorf("Empty %s: %d %q", path, rec.Code, rec.Body.String())
		}
	}
	if rec := post(t, empty, "/get-verses/", bollsBody); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "[RV1960] Juan 15:16") {
		t.Errorf("Empty must not affect bolls: %d %s", rec.Code, rec.Body.String())
	}

	bollsDown := NewHandler(Options{BollsFailStatus: http.StatusTooManyRequests})
	if rec := post(t, bollsDown, "/get-verses/", bollsBody); rec.Code != http.StatusTooManyRequests {
		t.Errorf("BollsFailStatus: %d", rec.Code)
	}
	if rec := get(t, bollsDown, "/api/read/rv1960/juan/15/16"); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "texto de prueba") {
		t.Errorf("BollsFailStatus must not affect Bible API: %d %s", rec.Code, rec.Body.String())
	}

	apiDown := NewHandler(Options{FailStatus: 500, Delay: 5 * time.Second})
	start := time.Now()
	if rec := post(t, apiDown, "/get-verses/", bollsBody); rec.Code != http.StatusOK {
		t.Errorf("FailStatus/Delay must not affect bolls: %d", rec.Code)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("Delay must not affect bolls, took %v", el)
	}

	slow := NewHandler(Options{BollsDelay: 5 * time.Second})
	start = time.Now()
	if rec := get(t, slow, "/api/read/rv1960/juan/15/16"); rec.Code != http.StatusOK {
		t.Errorf("BollsDelay must not affect Bible API: %d", rec.Code)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("BollsDelay must not affect Bible API, took %v", el)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	req := httptest.NewRequest(http.MethodPost, "/get-verses/", strings.NewReader(bollsBody)).WithContext(ctx)
	start = time.Now()
	slow.ServeHTTP(httptest.NewRecorder(), req)
	if el := time.Since(start); el > time.Second {
		t.Errorf("BollsDelay must honour request cancellation, took %v", el)
	}
}

// U-FAKE-6
func TestConfigFromEnvBolls(t *testing.T) {
	t.Parallel()
	env := map[string]string{"FAKE_PROVIDER_EMPTY": "true", "FAKE_BOLLS_DELAY": "10s", "FAKE_BOLLS_FAIL_STATUS": "503"}
	cfg, err := ConfigFromEnv(func(k string) string { return env[k] })
	if err != nil || !cfg.Options.Empty || cfg.Options.BollsDelay != 10*time.Second || cfg.Options.BollsFailStatus != 503 {
		t.Fatalf("overrides: %+v, %v", cfg, err)
	}
	cfg, err = ConfigFromEnv(func(k string) string { return map[string]string{"FAKE_PROVIDER_EMPTY": "false"}[k] })
	if err != nil || cfg.Options.Empty {
		t.Fatalf("FAKE_PROVIDER_EMPTY=false: %+v, %v", cfg, err)
	}
	for _, bad := range []map[string]string{
		{"FAKE_PROVIDER_EMPTY": "yes"},
		{"FAKE_PROVIDER_EMPTY": "si"},
		{"FAKE_BOLLS_DELAY": "-1s"},
		{"FAKE_BOLLS_DELAY": "pronto"},
		{"FAKE_BOLLS_FAIL_STATUS": "99"},
		{"FAKE_BOLLS_FAIL_STATUS": "600"},
		{"FAKE_BOLLS_FAIL_STATUS": "abc"},
	} {
		if _, err := ConfigFromEnv(func(k string) string { return bad[k] }); err == nil {
			t.Errorf("expected error for %v", bad)
		}
	}
}
