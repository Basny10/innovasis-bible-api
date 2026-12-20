package fakeprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

// sbPath is the request of the client for a range of Juan or another book.
func sbPath(id, verses string) string {
	return "/api/books/" + id + "/verses/" + verses + "?version=NVI"
}

// decodeSB decodes a 200 of /api/books/… with every field as it came.
func decodeSB(t *testing.T, path string, rec *httptest.ResponseRecorder) []map[string]any {
	t.Helper()
	var out []map[string]any
	if rec.Code != http.StatusOK || json.Unmarshal(rec.Body.Bytes(), &out) != nil {
		t.Fatalf("%s: %d %s", path, rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("%s: Content-Type %q", path, ct)
	}
	return out
}

// checkProblem checks an error of the real API's shape, with its status in
// the body too.
func checkProblem(t *testing.T, path string, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	var p map[string]any
	if rec.Code != status || json.Unmarshal(rec.Body.Bytes(), &p) != nil {
		t.Errorf("%s: %d %s, want %d", path, rec.Code, rec.Body.String(), status)
		return
	}
	want := map[string]any{"title": http.StatusText(status), "status": float64(status), "detail": "detalle de marcador"}
	if ct := rec.Header().Get("Content-Type"); ct != "application/problem+json" || !reflect.DeepEqual(p, want) {
		t.Errorf("%s: Content-Type %q, body %v", path, ct, p)
	}
}

// U-FAKE-10: the API Biblia en español route, with the shape of the real one.
func TestSpanishBibleRoute(t *testing.T) {
	t.Parallel()
	h := NewHandler(Options{})

	path := sbPath("spa-NVI:John", "15:16-16")
	got := decodeSB(t, path, get(t, h, path))
	want := []map[string]any{{
		"id": "spa-NVI:John.15.16", "reference": "Juan 15:16", "chapterId": "spa-NVI:John.15",
		"chapterNumber": float64(15), "verseNumber": float64(16),
		"text":      `<h2 class="ms">Título de marcador</h2>`,
		"cleanText": "16[NVI] Juan 15:16 —  texto de prueba, API Biblia en español",
	}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("%s: %v\nwant %v", path, got, want)
	}

	path = sbPath("spa-NVI:1Cor", "11:23-26")
	got = decodeSB(t, path, get(t, h, path))
	if len(got) != 4 {
		t.Fatalf("%s: %d verses, want 4", path, len(got))
	}
	for i, v := range got {
		n := 23 + i
		title := ""
		if i == 0 {
			title = SBTitle
		}
		if v["id"] != fmt.Sprintf("spa-NVI:1Cor.11.%d", n) || v["verseNumber"] != float64(n) || v["chapterNumber"] != float64(11) ||
			v["text"] != title || v["cleanText"] != fmt.Sprintf("%d[NVI] 1 Corintios 11:%d —  texto de prueba, API Biblia en español", n, n) {
			t.Errorf("%s: verse %d = %v", path, n, v)
		}
	}

	// The other translations, each one with its own version; RVR1960 is also
	// what the real API assumes without version.
	for _, path := range []string{
		"/api/books/spa-RVR1960:John/verses/15:16-16?version=RVR1960",
		"/api/books/spa-RVR1960:John/verses/15:16-16",
		"/api/books/spa-LBLA:John/verses/15:16-16?version=LBLA",
	} {
		code := strings.TrimPrefix(strings.Split(path, ":")[0], "/api/books/spa-")
		if got := decodeSB(t, path, get(t, h, path)); len(got) != 1 || got[0]["id"] != "spa-"+code+":John.15.16" ||
			!strings.HasPrefix(fmt.Sprint(got[0]["cleanText"]), "16["+code+"] ") {
			t.Errorf("%s: %v", path, got)
		}
	}

	// The last verse number of any chapter is accepted, like the first.
	for _, verses := range []string{"15:1-1", "15:176-176", "21:1-176"} {
		path := sbPath("spa-NVI:John", verses)
		if rec := get(t, h, path); rec.Code != http.StatusOK {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body.String())
		}
	}

	for path, status := range map[string]int{
		"/api/books/spa-NVI:John/verses/15:16-16":                 404, // no version: RVR1960
		"/api/books/spa-NVI:John/verses/15:16-16?version=RVR1960": 404,
		"/api/books/spa-LBLA:John/verses/15:16-16?version=NVI":    404,
		sbPath("spa-NVI:John", "22:1-1"):                          404,
		sbPath("spa-NVI:John", "0:1-1"):                           404,
		sbPath("spa-NVI:John", "15:0-1"):                          404,
		sbPath("spa-NVI:John", "15:177-177"):                      404,
		sbPath("spa-NVI:John", "15:176-177"):                      404,
		"/api/books/spa-NVI:John/verses/15:16-16?version=XXX":     422,
		"/api/books/spa-NVI:John/verses/15:16-16?version=":        422,
		"/api/books/spa-NVI:John/verses/15:16-16?version=nvi":     422,
		sbPath("spa-XXX:John", "15:16-16"):                        422,
		sbPath("spa-NVI:Xxx", "15:16-16"):                         422,
		sbPath("spa-NVI:john", "15:16-16"):                        422,
		sbPath("NVI:John", "15:16-16"):                            422,
		sbPath("John", "15:16-16"):                                422,
		sbPath("spa-NVI:John", "15:16"):                           422,
		sbPath("spa-NVI:John", "15"):                              422,
		sbPath("spa-NVI:John", "15:17-16"):                        422,
		sbPath("spa-NVI:John", "15:+16-16"):                       422,
		sbPath("spa-NVI:John", "15:a-b"):                          422,
	} {
		checkProblem(t, path, get(t, h, path), status)
	}
}

// U-FAKE-11: SBFailStatus, SBDelay, SBCacheControl and SBOtherTranslation;
// they only affect /api/books/…, and the options of the other providers do not
// affect it.
func TestSpanishBibleOptions(t *testing.T) {
	t.Parallel()
	path := sbPath("spa-NVI:John", "15:16-17")

	for _, status := range []int{404, 422, 429, 500, 503} {
		rec := get(t, NewHandler(Options{SBFailStatus: status, SBCacheControl: "public, max-age=60"}), path)
		checkProblem(t, path, rec, status)
		if rec.Header().Get("Cache-Control") != "" || rec.Header().Get("Retry-After") != "" {
			t.Errorf("SBFailStatus %d: headers %v; want neither Cache-Control nor Retry-After", status, rec.Header())
		}
	}

	cached := NewHandler(Options{SBCacheControl: "public, max-age=60"})
	if rec := get(t, cached, path); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "public, max-age=60" {
		t.Errorf("SBCacheControl: %d %q", rec.Code, rec.Header().Get("Cache-Control"))
	}
	for _, bad := range []string{sbPath("spa-NVI:John", "22:1-1"), sbPath("spa-XXX:John", "15:16-16")} {
		if rec := get(t, cached, bad); rec.Code == http.StatusOK || rec.Header().Get("Cache-Control") != "" {
			t.Errorf("SBCacheControl must only go on 200s: %s %d %q", bad, rec.Code, rec.Header().Get("Cache-Control"))
		}
	}

	other := decodeSB(t, path, get(t, NewHandler(Options{SBOtherTranslation: true}), path))
	for i, v := range other {
		n := 16 + i
		if v["id"] != fmt.Sprintf("spa-RVR1960:John.15.%d", n) || v["chapterId"] != "spa-RVR1960:John.15" || v["verseNumber"] != float64(n) ||
			!strings.HasPrefix(fmt.Sprint(v["cleanText"]), fmt.Sprintf("%d[RVR1960] Juan 15:%d ", n, n)) {
			t.Errorf("SBOtherTranslation, verse %d: %v", n, v)
		}
	}
	if len(other) != 2 {
		t.Errorf("SBOtherTranslation: %d verses, want 2", len(other))
	}

	slow := NewHandler(Options{SBDelay: 5 * time.Second})
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	rec := httptest.NewRecorder()
	start := time.Now()
	slow.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil).WithContext(ctx))
	if el := time.Since(start); el > time.Second || rec.Body.Len() != 0 {
		t.Errorf("SBDelay must honour request cancellation: took %v, body %q", el, rec.Body.String())
	}

	// The options of the other providers do not affect /api/books/…
	others := NewHandler(Options{Delay: 5 * time.Second, FailStatus: 500, Empty: true, BollsDelay: 5 * time.Second, BollsFailStatus: 429,
		YVDelay: 5 * time.Second, YVFailStatus: 403, YVCacheControl: "max-age=60"})
	start = time.Now()
	if rec := get(t, others, path); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Errorf("other options must not affect %s: %d %q", path, rec.Code, rec.Header().Get("Cache-Control"))
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("the other delays must not affect /api/books/…, took %v", el)
	}

	// …and the SB options do not affect the other routes.
	sb := NewHandler(Options{SBDelay: 5 * time.Second, SBFailStatus: 503, SBCacheControl: "max-age=60", SBOtherTranslation: true})
	start = time.Now()
	if rec := get(t, sb, "/api/read/nvi/juan/15/16"); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" ||
		!strings.Contains(rec.Body.String(), "[nvi] ") {
		t.Errorf("SB options must not affect Bible API: %d %s", rec.Code, rec.Body.String())
	}
	if rec := post(t, sb, "/get-verses/", `[{"translation":"RV1960","book":43,"chapter":15,"verses":[16]}]`); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Errorf("SB options must not affect bolls.life: %d", rec.Code)
	}
	if rec := getYV(t, sb, "/v1/bibles/128/passages/JHN.15.16", ptr(canary)); rec.Code != http.StatusOK || rec.Header().Get("Cache-Control") != "" {
		t.Errorf("SB options must not affect YouVersion: %d", rec.Code)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("SBDelay must not affect the other routes, took %v", el)
	}
}

// U-FAKE-12: FAKE_SB_* variables.
func TestConfigFromEnvSpanishBible(t *testing.T) {
	t.Parallel()
	from := func(env map[string]string) (Config, error) {
		return ConfigFromEnv(func(k string) string { return env[k] })
	}
	cfg, err := from(nil)
	if o := cfg.Options; err != nil || o.SBDelay != 0 || o.SBFailStatus != 0 || o.SBCacheControl != "" || o.SBOtherTranslation {
		t.Fatalf("defaults: %+v, %v", cfg, err)
	}
	cfg, err = from(map[string]string{"FAKE_SB_DELAY": "10s", "FAKE_SB_FAIL_STATUS": "503",
		"FAKE_SB_CACHE_CONTROL": "  public, max-age=60  ", "FAKE_SB_OTHER_TRANSLATION": "true"})
	if o := cfg.Options; err != nil || o.SBDelay != 10*time.Second || o.SBFailStatus != 503 || o.SBCacheControl != "public, max-age=60" || !o.SBOtherTranslation {
		t.Fatalf("overrides: %+v, %v", cfg, err)
	}
	for _, bad := range [][2]string{
		{"FAKE_SB_DELAY", "-1s"},
		{"FAKE_SB_DELAY", "pronto"},
		{"FAKE_SB_FAIL_STATUS", "99"},
		{"FAKE_SB_FAIL_STATUS", "600"},
		{"FAKE_SB_FAIL_STATUS", "abc"},
		{"FAKE_SB_OTHER_TRANSLATION", "si"},
	} {
		if _, err := from(map[string]string{bad[0]: bad[1]}); err == nil || !strings.Contains(err.Error(), bad[0]) {
			t.Errorf("%s=%s: err = %v; want an error naming it", bad[0], bad[1], err)
		}
	}
}
