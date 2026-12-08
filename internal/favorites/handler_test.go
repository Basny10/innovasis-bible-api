package favorites

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type lookupMap map[string]string

func (l lookupMap) TopicName(id string) (string, bool) { n, ok := l[id]; return n, ok }

func newHandlerEngine(t *testing.T, store *memStore) *gin.Engine {
	t.Helper()
	r := gin.New()
	RegisterRoutes(r.Group("/api/v1"), newRepo(t, store), lookupMap{"baptism": "Bautismo"})
	return r
}

func send(r http.Handler, method, path, body string) *httptest.ResponseRecorder {
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))
	return rec
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("not JSON: %s", rec.Body.String())
	}
	return body.Error.Code
}

func TestHandlerLifecycle(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newHandlerEngine(t, store)

	if rec := send(r, http.MethodGet, "/api/v1/favorites", ""); rec.Code != 200 || rec.Body.String() != `{"favorites":[]}` {
		t.Fatalf("empty list: %d %s", rec.Code, rec.Body.String())
	}
	rec := send(r, http.MethodPost, "/api/v1/favorites", `{"type":"topic","topicId":"baptism"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("create: %d %s", rec.Code, rec.Body.String())
	}
	var fav Favorite
	_ = json.Unmarshal(rec.Body.Bytes(), &fav)
	if fav.Name != "Bautismo" || fav.ID == "" {
		t.Errorf("fav = %+v", fav)
	}
	if rec := send(r, http.MethodPost, "/api/v1/favorites", `{"type":"topic","topicId":"baptism"}`); rec.Code != http.StatusOK {
		t.Errorf("duplicate: %d", rec.Code)
	}
	if rec := send(r, http.MethodPost, "/api/v1/favorites", `{"type":"topic","topicId":"love"}`); rec.Code != 404 || errorCode(t, rec) != "TOPIC_NOT_FOUND" {
		t.Errorf("unknown topic: %d %s", rec.Code, rec.Body.String())
	}
	if rec := send(r, http.MethodDelete, "/api/v1/favorites/"+fav.ID, ""); rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Errorf("delete: %d %q", rec.Code, rec.Body.String())
	}
	if rec := send(r, http.MethodDelete, "/api/v1/favorites/"+fav.ID, ""); rec.Code != 404 || errorCode(t, rec) != "FAVORITE_NOT_FOUND" {
		t.Errorf("second delete: %d", rec.Code)
	}
}

func TestHandlerStorageFailure(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newHandlerEngine(t, store)
	rec := send(r, http.MethodPost, "/api/v1/favorites", `{"type":"topic","topicId":"baptism"}`)
	var fav Favorite
	_ = json.Unmarshal(rec.Body.Bytes(), &fav)

	store.fail.Store(true)
	rec = send(r, http.MethodPost, "/api/v1/favorites", `{"type":"verse","book":"Juan","chapter":3,"verse":16,"text":"x","version":"nvi"}`)
	if rec.Code != 500 || errorCode(t, rec) != "STORAGE_WRITE_FAILED" {
		t.Errorf("create: %d %s", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "injected") {
		t.Errorf("internal cause leaked: %s", rec.Body.String())
	}
	rec = send(r, http.MethodDelete, "/api/v1/favorites/"+fav.ID, "")
	if rec.Code != 500 || errorCode(t, rec) != "STORAGE_WRITE_FAILED" {
		t.Errorf("delete: %d %s", rec.Code, rec.Body.String())
	}
}
