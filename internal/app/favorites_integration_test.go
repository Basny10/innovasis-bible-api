package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/fakeprovider"
	"innovasis-bible-api/internal/favorites"
	"innovasis-bible-api/internal/topics"
)

var errDiskDown = errors.New("simulated disk failure")

// switchablePersister wraps the real FileStore with a failure switch.
type switchablePersister struct {
	inner   *favorites.FileStore
	failing atomic.Bool
}

func (p *switchablePersister) Load() ([]favorites.Favorite, error) { return p.inner.Load() }
func (p *switchablePersister) Save(f []favorites.Favorite) error {
	if p.failing.Load() {
		return errDiskDown
	}
	return p.inner.Save(f)
}

type testApp struct {
	t       *testing.T
	dir     string
	file    string
	spy     *providerSpy
	baseURL string
	store   *switchablePersister
	router  *gin.Engine
}

// newTestApp: full router + fake provider (with request counter) + real file
// store under t.TempDir() (docs/favorites/plan.md §5.2).
func newTestApp(t *testing.T, opts fakeprovider.Options) *testApp {
	t.Helper()
	spy := &providerSpy{}
	srv := httptest.NewServer(spy.wrap(fakeprovider.NewHandler(opts)))
	t.Cleanup(srv.Close)
	dir := t.TempDir()
	a := &testApp{t: t, dir: dir, file: filepath.Join(dir, "data", "favorites.json"), spy: spy, baseURL: srv.URL}
	a.restart()
	return a
}

// restart builds a brand-new repository and router over the same file,
// simulating a process restart.
func (a *testApp) restart() {
	a.t.Helper()
	catalog, err := topics.LoadCatalog()
	if err != nil {
		a.t.Fatal(err)
	}
	a.store = &switchablePersister{inner: favorites.NewFileStore(a.file)}
	repo, err := favorites.NewRepository(a.store)
	if err != nil {
		a.t.Fatalf("restart: %v", err)
	}
	// the wiring of cmd/api, fallback disabled: favorites never reach a provider
	svc := NewTopicsService(catalog, config.Config{BibleAPIBaseURL: a.baseURL, BibleAPITimeout: time.Second})
	a.router = NewRouter(Deps{Catalog: catalog, Topics: svc, Favorites: repo})
}

func (a *testApp) do(method, path, body string) *httptest.ResponseRecorder {
	a.t.Helper()
	return do(a.t, a.router, method, path, body)
}

type favJSON struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	CreatedAt string `json:"createdAt"`
	TopicID   string `json:"topicId"`
	Name      string `json:"name"`
	Book      string `json:"book"`
	Chapter   int    `json:"chapter"`
	Verse     int    `json:"verse"`
	Text      string `json:"text"`
	Version   string `json:"version"`
}

func (a *testApp) create(body string, wantStatus int) favJSON {
	a.t.Helper()
	rec := a.do(http.MethodPost, "/api/v1/favorites", body)
	if rec.Code != wantStatus {
		a.t.Fatalf("POST %s: status %d, want %d: %s", body, rec.Code, wantStatus, rec.Body.String())
	}
	return decode[favJSON](a.t, rec)
}

func (a *testApp) list() []favJSON {
	a.t.Helper()
	rec := a.do(http.MethodGet, "/api/v1/favorites", "")
	if rec.Code != http.StatusOK {
		a.t.Fatalf("GET favorites: %d %s", rec.Code, rec.Body.String())
	}
	body := decode[struct {
		Favorites []favJSON `json:"favorites"`
	}](a.t, rec)
	if body.Favorites == nil {
		a.t.Fatalf("favorites must be an array, got %s", rec.Body.String())
	}
	return body.Favorites
}

func ids(favs []favJSON) []string {
	out := make([]string, len(favs))
	for i, f := range favs {
		out[i] = f.ID
	}
	return out
}

const (
	topicBody = `{"type":"topic","topicId":"baptism"}`
	verseBody = `{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"[rv1960] Juan 15:16 — texto de prueba","version":"rv1960"}`
)

// I-F-1
func TestFavIntegrationEmptyStart(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	rec := a.do(http.MethodGet, "/api/v1/favorites", "")
	if rec.Code != 200 || rec.Body.String() != `{"favorites":[]}` {
		t.Fatalf("got %d %s", rec.Code, rec.Body.String())
	}
	if _, err := os.Stat(a.file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("listing must not create the file (stat err %v)", err)
	}
}

// I-F-2
func TestFavIntegrationTopicLifecycle(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fav := a.create(topicBody, http.StatusCreated)
	if fav.ID == "" || fav.Type != "topic" || fav.TopicID != "baptism" || fav.Name != "Bautismo" {
		t.Errorf("fav = %+v", fav)
	}
	if _, err := time.Parse(time.RFC3339, fav.CreatedAt); err != nil || !strings.HasSuffix(fav.CreatedAt, "Z") {
		t.Errorf("createdAt = %q", fav.CreatedAt)
	}
	if got := a.list(); len(got) != 1 || got[0] != fav {
		t.Errorf("list = %+v", got)
	}
	rec := a.do(http.MethodDelete, "/api/v1/favorites/"+fav.ID, "")
	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("delete: %d %q", rec.Code, rec.Body.String())
	}
	if got := a.list(); len(got) != 0 {
		t.Errorf("list after delete = %+v", got)
	}
}

// I-F-3
func TestFavIntegrationVerseFromTopicEndpoint(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	rec := a.do(http.MethodGet, "/api/v1/topics/holy-supper/verses?version=nvi", "")
	body := decode[struct {
		Verses []map[string]any `json:"verses"`
	}](t, rec)
	verse := body.Verses[0]
	verse["type"] = "verse"
	raw, _ := json.Marshal(verse)
	fav := a.create(string(raw), http.StatusCreated)
	if fav.Book != verse["book"] || float64(fav.Chapter) != verse["chapter"] || float64(fav.Verse) != verse["verse"] ||
		fav.Text != verse["text"] || fav.Version != verse["version"] || fav.Version != "nvi" {
		t.Errorf("favorite %+v does not match verse %v", fav, verse)
	}
	if rec := a.do(http.MethodDelete, "/api/v1/favorites/"+fav.ID, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete: %d", rec.Code)
	}
}

// I-F-4
func TestFavIntegrationDuplicateTopic(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	first := a.create(topicBody, http.StatusCreated)
	before, _ := os.ReadFile(a.file)
	statBefore, _ := os.Stat(a.file)
	time.Sleep(20 * time.Millisecond)
	second := a.create(topicBody, http.StatusOK)
	if second != first {
		t.Errorf("duplicate returned %+v, want %+v", second, first)
	}
	after, _ := os.ReadFile(a.file)
	statAfter, _ := os.Stat(a.file)
	if !bytes.Equal(before, after) || !statAfter.ModTime().Equal(statBefore.ModTime()) {
		t.Error("a duplicate must not rewrite the file")
	}
	if got := a.list(); len(got) != 1 {
		t.Errorf("list = %d", len(got))
	}
}

// I-F-5
func TestFavIntegrationDuplicateVerseSlugAndText(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	first := a.create(`{"type":"verse","book":"juan","chapter":15,"verse":16,"text":"original","version":"rv1960"}`, http.StatusCreated)
	if first.Book != "Juan" {
		t.Errorf("book stored as %q", first.Book)
	}
	second := a.create(`{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"otro texto","version":"rv1960"}`, http.StatusOK)
	if second.ID != first.ID || second.Text != "original" || second.CreatedAt != first.CreatedAt {
		t.Errorf("second = %+v", second)
	}
	if len(a.list()) != 1 {
		t.Error("duplicate created a record")
	}
}

// I-F-6
func TestFavIntegrationSameVerseTwoVersions(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	rv := a.create(verseBody, http.StatusCreated)
	nvi := a.create(strings.Replace(verseBody, `"version":"rv1960"`, `"version":"nvi"`, 1), http.StatusCreated)
	if rv.ID == nvi.ID || len(a.list()) != 2 {
		t.Errorf("expected two favorites: %+v %+v", rv, nvi)
	}
}

// I-F-7
func TestFavIntegrationRestartSurvival(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	topic := a.create(topicBody, http.StatusCreated)
	verse := a.create(verseBody, http.StatusCreated)
	before := a.list()

	a.restart()
	after := a.list()
	if len(after) != 2 || after[0] != before[0] || after[1] != before[1] {
		t.Fatalf("after restart: %+v, before: %+v", after, before)
	}
	// duplicates are still detected after a restart
	if again := a.create(topicBody, http.StatusOK); again.ID != topic.ID {
		t.Errorf("duplicate after restart has id %s", again.ID)
	}
	if rec := a.do(http.MethodDelete, "/api/v1/favorites/"+topic.ID, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete after restart: %d", rec.Code)
	}
	a.restart()
	if got := a.list(); len(got) != 1 || got[0].ID != verse.ID {
		t.Errorf("after second restart: %+v", got)
	}
}

// I-F-8
func TestFavIntegrationWorksWithoutProvider(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{FailStatus: 503})
	fav := a.create(verseBody, http.StatusCreated)
	a.create(topicBody, http.StatusCreated)
	if len(a.list()) != 2 {
		t.Fatal("list failed")
	}
	if rec := a.do(http.MethodDelete, "/api/v1/favorites/"+fav.ID, ""); rec.Code != http.StatusNoContent {
		t.Errorf("delete: %d", rec.Code)
	}
	if n := a.spy.calls.Load(); n != 0 {
		t.Errorf("favorites called the provider %d times", n)
	}

	// provider completely unreachable
	dead := httptest.NewServer(http.NotFoundHandler())
	a.baseURL = dead.URL
	dead.Close()
	a.restart()
	if got := a.list(); len(got) != 1 {
		t.Errorf("list with provider down: %+v", got)
	}
	a.create(strings.Replace(verseBody, `"version":"rv1960"`, `"version":"nvi"`, 1), http.StatusCreated)
	// sanity check: the topics endpoint really is down
	assertError(t, a.do(http.MethodGet, "/api/v1/topics/soul/verses", ""), 502, "PROVIDER_ERROR")
}

// I-F-9
func TestFavIntegrationInvalidInput(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	a.create(topicBody, http.StatusCreated)
	before := a.list()
	cases := []struct {
		body, code string
		status     int
	}{
		{`{`, "INVALID_JSON", 400},
		{`[]`, "INVALID_JSON", 400},
		{``, "INVALID_JSON", 400},
		{`{"topicId":"baptism"}`, "UNKNOWN_FAVORITE_TYPE", 400},
		{`{"type":"chapter"}`, "UNKNOWN_FAVORITE_TYPE", 400},
		{`{"type":"verse","book":"Juan","chapter":15,"verse":16,"version":"rv1960"}`, "VALIDATION_ERROR", 400},
		{`{"type":"verse","book":"Juan","chapter":15,"verse":16,"text":"x","version":"kjv"}`, "VALIDATION_ERROR", 400},
		{`{"type":"verse","book":"Juan","chapter":"15","verse":16,"text":"x","version":"nvi"}`, "VALIDATION_ERROR", 400},
		{`{"type":"topic","topicId":"baptism","extra":true}`, "VALIDATION_ERROR", 400},
		{`{"type":"topic","topicId":"baptism","x":"` + strings.Repeat("a", 70000) + `"}`, "PAYLOAD_TOO_LARGE", 413},
	}
	for _, tc := range cases {
		d := assertError(t, a.do(http.MethodPost, "/api/v1/favorites", tc.body), tc.status, tc.code)
		if tc.code == "VALIDATION_ERROR" {
			fields, _ := d["fields"].([]any)
			if len(fields) == 0 {
				t.Errorf("%.60s: no fields in details", tc.body)
			}
		}
	}
	if after := a.list(); len(after) != len(before) || after[0] != before[0] {
		t.Errorf("list changed: %+v", after)
	}
}

// I-F-10
func TestFavIntegrationUnknownTopic(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	d := assertError(t, a.do(http.MethodPost, "/api/v1/favorites", `{"type":"topic","topicId":"love"}`), 404, "TOPIC_NOT_FOUND")
	if d["topicId"] != "love" {
		t.Errorf("details = %v", d)
	}
}

// I-F-11
func TestFavIntegrationDeleteUnknown(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	for _, id := range []string{"no-existe", "3f1c9a2e-8b4d-4c6a-9f10-2d7e5b8a1c34"} {
		d := assertError(t, a.do(http.MethodDelete, "/api/v1/favorites/"+id, ""), 404, "FAVORITE_NOT_FOUND")
		if d["id"] != id {
			t.Errorf("details = %v", d)
		}
	}
}

// I-F-12
func TestFavIntegrationMethodNotAllowed(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	assertError(t, a.do(http.MethodPut, "/api/v1/favorites/abc", `{}`), 405, "METHOD_NOT_ALLOWED")
	assertError(t, a.do(http.MethodPatch, "/api/v1/favorites", `{}`), 405, "METHOD_NOT_ALLOWED")
	assertError(t, a.do(http.MethodGet, "/api/v1/favorites/abc/x", ""), 404, "ROUTE_NOT_FOUND")
}

// I-F-13
func TestFavIntegrationWriteFailureOnCreate(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fa := a.create(topicBody, http.StatusCreated)
	fileBefore, _ := os.ReadFile(a.file)

	a.store.failing.Store(true)
	rec := a.do(http.MethodPost, "/api/v1/favorites", verseBody)
	assertError(t, rec, 500, "STORAGE_WRITE_FAILED")
	if strings.Contains(rec.Body.String(), "simulated") || strings.Contains(rec.Body.String(), a.dir) {
		t.Errorf("internal cause leaked: %s", rec.Body.String())
	}
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("list after failure = %+v", got)
	}
	if fileAfter, _ := os.ReadFile(a.file); !bytes.Equal(fileBefore, fileAfter) {
		t.Error("file changed")
	}

	a.restart()
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("after restart = %+v", got)
	}
	a.create(verseBody, http.StatusCreated) // switch is off after restart
	if len(a.list()) != 2 {
		t.Error("create after recovery failed")
	}
}

// I-F-14
func TestFavIntegrationWriteFailureOnDelete(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fa := a.create(topicBody, http.StatusCreated)
	a.store.failing.Store(true)
	assertError(t, a.do(http.MethodDelete, "/api/v1/favorites/"+fa.ID, ""), 500, "STORAGE_WRITE_FAILED")
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("list = %+v", got)
	}
	a.restart()
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("after restart = %+v", got)
	}
}

// I-F-15: real FileStore, no mocks: the data directory is replaced by a
// regular file so MkdirAll/CreateTemp fail on every platform.
func TestFavIntegrationRealDiskFailure(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fa := a.create(topicBody, http.StatusCreated)

	dataDir := filepath.Dir(a.file)
	backup := dataDir + ".bak"
	if err := os.Rename(dataDir, backup); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dataDir, []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}

	assertError(t, a.do(http.MethodPost, "/api/v1/favorites", verseBody), 500, "STORAGE_WRITE_FAILED")
	assertError(t, a.do(http.MethodDelete, "/api/v1/favorites/"+fa.ID, ""), 500, "STORAGE_WRITE_FAILED")
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("list = %+v", got)
	}

	if err := os.Remove(dataDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(backup, dataDir); err != nil {
		t.Fatal(err)
	}
	a.restart()
	if got := a.list(); len(got) != 1 || got[0] != fa {
		t.Errorf("after restore = %+v", got)
	}
	raw, _ := os.ReadFile(a.file)
	if !json.Valid(raw) {
		t.Errorf("file is not valid JSON: %s", raw)
	}
}

// I-F-16
func TestFavIntegrationCorruptFilePreventsStart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "favorites.json")
	corrupt := []byte(`{"schemaVersion":1,"favorites":[{"id":`)
	if err := os.WriteFile(path, corrupt, 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := favorites.NewRepository(favorites.NewFileStore(path)); err == nil {
		t.Fatal("expected startup error")
	}
	if got, _ := os.ReadFile(path); !bytes.Equal(got, corrupt) {
		t.Error("corrupt file was modified")
	}
}

// I-F-17
func TestFavIntegrationDuplicateWhileDiskFailing(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fa := a.create(topicBody, http.StatusCreated)
	a.store.failing.Store(true)
	if again := a.create(topicBody, http.StatusOK); again != fa {
		t.Errorf("duplicate = %+v", again)
	}
}

// I-F-18 is enforced by assertError (envelope schema) in every error test above.

// I-F-19 (T-02): /api/v1/favorites/ with any method is an unknown route; it
// never redirects and never touches the list or the file.
func TestFavIntegrationNoTrailingSlashRedirect(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	fav := a.create(topicBody, http.StatusCreated)
	before, _ := os.ReadFile(a.file)

	assertNoRedirect(t, a.do(http.MethodGet, "/api/v1/favorites/", ""), "GET")
	assertNoRedirect(t, a.do(http.MethodPost, "/api/v1/favorites/", `{"type":"topic","topicId":"soul"}`), "POST")
	assertNoRedirect(t, a.do(http.MethodDelete, "/api/v1/favorites/", ""), "DELETE")
	assertNoRedirect(t, a.do(http.MethodDelete, "/api/v1/favorites/"+fav.ID+"/", ""), "DELETE with id and slash")
	assertNoRedirect(t, a.do(http.MethodGet, "/API/v1/favorites", ""), "GET wrong case")

	if got := a.list(); len(got) != 1 || got[0] != fav {
		t.Errorf("list changed: %+v", got)
	}
	if after, _ := os.ReadFile(a.file); !bytes.Equal(before, after) {
		t.Error("file changed")
	}
}

// I-F-20 (F-01): a leading UTF-8 BOM is ignored, so the body with and without
// it is the same favorite; two BOMs are INVALID_JSON.
func TestFavIntegrationBOM(t *testing.T) {
	t.Parallel()
	const bom = "\xEF\xBB\xBF"
	a := newTestApp(t, fakeprovider.Options{})
	first := a.create(bom+topicBody, http.StatusCreated)
	if first.TopicID != "baptism" || first.Name != "Bautismo" {
		t.Errorf("fav = %+v", first)
	}
	if again := a.create(topicBody, http.StatusOK); again != first {
		t.Errorf("same body without BOM: %+v, want %+v", again, first)
	}
	assertError(t, a.do(http.MethodPost, "/api/v1/favorites", bom+bom+topicBody), http.StatusBadRequest, "INVALID_JSON")
	if got := a.list(); len(got) != 1 || got[0] != first {
		t.Errorf("list = %+v", got)
	}
}

const (
	outsideBody  = `{"type":"verse","book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}`
	outsideIssue = "no es un versículo devuelto por la API: Salmos 150:176 no está en ninguna referencia del catálogo (ver GET /api/v1/topics)"
)

// assertOutsideCatalog checks the exact E17 response for Salmos 150:176.
func assertOutsideCatalog(t *testing.T, rec *httptest.ResponseRecorder) {
	t.Helper()
	d := assertError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	want := []any{map[string]any{"field": "verse", "issue": outsideIssue}}
	if !reflect.DeepEqual(d["fields"], want) {
		t.Errorf("details.fields = %v, want %v", d["fields"], want)
	}
}

// I-F-21 (F-02): a verse outside the catalog is a VALIDATION_ERROR with the
// exact contract entry; nothing is stored, the file is neither created nor
// modified.
func TestFavIntegrationVerseOutsideCatalog(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	assertOutsideCatalog(t, a.do(http.MethodPost, "/api/v1/favorites", outsideBody))
	if got := a.list(); len(got) != 0 {
		t.Errorf("list = %+v", got)
	}
	if _, err := os.Stat(a.file); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the file was created (stat err %v)", err)
	}

	fav := a.create(topicBody, http.StatusCreated)
	before, _ := os.ReadFile(a.file)
	assertOutsideCatalog(t, a.do(http.MethodPost, "/api/v1/favorites", outsideBody))
	if after, _ := os.ReadFile(a.file); !bytes.Equal(before, after) {
		t.Error("the file was modified")
	}
	if got := a.list(); len(got) != 1 || got[0] != fav {
		t.Errorf("list = %+v", got)
	}

	// The entry is the one written in docs/contract.md §2.5, byte for byte.
	contract, err := os.ReadFile(filepath.Join("..", "..", "docs", "contract.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(contract, []byte(`"issue": "`+outsideIssue+`"`)) {
		t.Error("the issue text differs from the example in docs/contract.md §2.5")
	}
}

// I-F-22 (F-02, property): every verse the API returns can be saved. The 5
// topics in both versions return 66 verses (33 distinct tuples × 2 versions,
// no overlapping references): 66 × 201, then again 66 × 200 with the same ids.
func TestFavIntegrationEveryReturnedVerseCanBeSaved(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	var bodies []string
	for _, id := range topicIDs {
		for _, version := range []string{"rv1960", "nvi"} {
			rec := a.do(http.MethodGet, "/api/v1/topics/"+id+"/verses?version="+version, "")
			if rec.Code != http.StatusOK {
				t.Fatalf("%s %s: %d %s", id, version, rec.Code, rec.Body.String())
			}
			for _, v := range decode[struct {
				Verses []map[string]any `json:"verses"`
			}](t, rec).Verses {
				v["type"] = "verse"
				raw, _ := json.Marshal(v)
				bodies = append(bodies, string(raw))
			}
		}
	}
	if len(bodies) != 66 {
		t.Fatalf("the API returned %d verses, want 66", len(bodies))
	}
	created := make([]string, len(bodies))
	for i, body := range bodies {
		created[i] = a.create(body, http.StatusCreated).ID
	}
	for i, body := range bodies {
		if again := a.create(body, http.StatusOK); again.ID != created[i] {
			t.Errorf("%s: duplicate has id %s, want %s", body, again.ID, created[i])
		}
	}
	if got := a.list(); len(got) != 66 {
		t.Errorf("list has %d favorites, want 66", len(got))
	}
}

// I-F-23 (F-02): a favorite saved before the rule, outside the catalog, does
// not prevent startup and is listed; posting it again is a 400 (validation
// runs before duplicate detection); it can be deleted, and the deletion
// survives a restart.
func TestFavIntegrationOldVerseOutsideCatalog(t *testing.T) {
	t.Parallel()
	a := newTestApp(t, fakeprovider.Options{})
	const id = "5d0c7a1e-2b3f-4a6c-9d8e-7f1a2b3c4d5e"
	old := `{"schemaVersion":1,"favorites":[{"id":"` + id + `","type":"verse","createdAt":"2026-12-01T10:00:00Z",` +
		`"book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}]}`
	if err := os.MkdirAll(filepath.Dir(a.file), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(a.file, []byte(old), 0o644); err != nil {
		t.Fatal(err)
	}
	a.restart()

	got := a.list()
	if len(got) != 1 || got[0].ID != id || got[0].Book != "Salmos" || got[0].Chapter != 150 || got[0].Verse != 176 {
		t.Fatalf("list = %+v", got)
	}
	assertOutsideCatalog(t, a.do(http.MethodPost, "/api/v1/favorites", outsideBody))
	if rec := a.do(http.MethodDelete, "/api/v1/favorites/"+id, ""); rec.Code != http.StatusNoContent {
		t.Fatalf("delete: %d %s", rec.Code, rec.Body.String())
	}
	a.restart()
	if got := a.list(); len(got) != 0 {
		t.Errorf("after restart: %+v", got)
	}
}
