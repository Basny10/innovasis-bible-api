package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
)

// memStore is an in-memory Persister that records saves and can fail.
type memStore struct {
	mu      sync.Mutex
	saved   []Favorite
	saves   int
	fail    atomic.Bool
	loadErr error
}

func (m *memStore) Load() ([]Favorite, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	return slices.Clone(m.saved), m.loadErr
}

func (m *memStore) Save(favs []Favorite) error {
	if m.fail.Load() {
		return errInjected
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	m.saves++
	m.saved = slices.Clone(favs)
	return nil
}

func (m *memStore) Saves() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.saves
}

func seqIDs() func() string {
	var n atomic.Int32
	return func() string { return fmt.Sprintf("id-%d", n.Add(1)) }
}

func fixedClock() func() time.Time {
	return func() time.Time { return time.Date(2026, 12, 7, 13, 0, 0, 999, time.FixedZone("x", -5*3600)) }
}

func newRepo(t *testing.T, store Persister) *Repository {
	t.Helper()
	r, err := NewRepository(store, WithIDGenerator(seqIDs()), WithClock(fixedClock()))
	if err != nil {
		t.Fatal(err)
	}
	return r
}

var (
	topicIn = CreateInput{Type: TypeTopic, TopicID: "baptism", Name: "Bautismo"}
	verseIn = CreateInput{Type: TypeVerse, Book: "Juan", Chapter: 3, Verse: 16, Text: "uno", Version: bible.RV1960}
)

// U-F-15
func TestAddNew(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newRepo(t, store)
	fav, created, err := r.Add(topicIn)
	if err != nil || !created {
		t.Fatalf("created=%v err=%v", created, err)
	}
	want := Favorite{ID: "id-1", Type: TypeTopic, CreatedAt: time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC), TopicID: "baptism", Name: "Bautismo"}
	if !reflect.DeepEqual(fav, want) {
		t.Errorf("got %+v", fav)
	}
	if fav.CreatedAt.Location() != time.UTC {
		t.Error("createdAt must be UTC")
	}
	if store.Saves() != 1 || !reflect.DeepEqual(store.saved, []Favorite{want}) {
		t.Errorf("saves=%d saved=%+v", store.Saves(), store.saved)
	}
	fav2, created, _ := r.Add(verseIn)
	if !created || fav2.ID != "id-2" || len(store.saved) != 2 {
		t.Errorf("second add: %+v, saved %d", fav2, len(store.saved))
	}
}

// U-F-16
func TestAddDuplicate(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newRepo(t, store)
	first, _, _ := r.Add(topicIn)
	firstVerse, _, _ := r.Add(verseIn)
	saves := store.Saves()

	again, created, err := r.Add(topicIn)
	if err != nil || created || !reflect.DeepEqual(again, first) {
		t.Errorf("topic duplicate: %+v %v %v", again, created, err)
	}
	other := verseIn
	other.Text = "otro texto"
	againVerse, created, err := r.Add(other)
	if err != nil || created || !reflect.DeepEqual(againVerse, firstVerse) || againVerse.Text != "uno" {
		t.Errorf("verse duplicate: %+v %v %v", againVerse, created, err)
	}
	if store.Saves() != saves {
		t.Error("a duplicate must not write")
	}
	if len(r.List()) != 2 {
		t.Errorf("list = %d", len(r.List()))
	}
}

// U-F-17
func TestSameVerseTwoVersions(t *testing.T) {
	t.Parallel()
	r := newRepo(t, &memStore{})
	a, c1, _ := r.Add(verseIn)
	nvi := verseIn
	nvi.Version = bible.NVI
	b, c2, _ := r.Add(nvi)
	if !c1 || !c2 || a.ID == b.ID || len(r.List()) != 2 {
		t.Errorf("expected two favorites: %+v %+v", a, b)
	}
}

// U-F-18
func TestAddSaveFailure(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newRepo(t, store)
	_, _, _ = r.Add(topicIn)
	before := r.List()
	store.fail.Store(true)
	_, created, err := r.Add(verseIn)
	var se *StorageError
	if !errors.As(err, &se) || created || !errors.Is(err, errInjected) || se.Error() == "" {
		t.Fatalf("err = %v", err)
	}
	if !reflect.DeepEqual(r.List(), before) {
		t.Errorf("memory changed after failed save: %+v", r.List())
	}
	// duplicates still resolve while the disk is failing (no write)
	if _, created, err := r.Add(topicIn); err != nil || created {
		t.Errorf("duplicate during failure: %v %v", created, err)
	}
}

// U-F-19
func TestDelete(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newRepo(t, store)
	a, _, _ := r.Add(topicIn)
	b, _, _ := r.Add(verseIn)
	saves := store.Saves()
	if err := r.Delete(a.ID); err != nil {
		t.Fatal(err)
	}
	if got := r.List(); len(got) != 1 || got[0].ID != b.ID {
		t.Errorf("list = %+v", got)
	}
	if store.Saves() != saves+1 || len(store.saved) != 1 {
		t.Errorf("saves = %d", store.Saves())
	}
	if err := r.Delete(a.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("second delete err = %v", err)
	}
	if err := r.Delete("no-existe"); !errors.Is(err, ErrNotFound) {
		t.Errorf("unknown id err = %v", err)
	}
	if store.Saves() != saves+1 {
		t.Error("not-found delete must not write")
	}
}

// U-F-20
func TestDeleteSaveFailure(t *testing.T) {
	t.Parallel()
	store := &memStore{}
	r := newRepo(t, store)
	a, _, _ := r.Add(topicIn)
	store.fail.Store(true)
	var se *StorageError
	if err := r.Delete(a.ID); !errors.As(err, &se) {
		t.Fatalf("err = %v", err)
	}
	if got := r.List(); len(got) != 1 || got[0].ID != a.ID {
		t.Errorf("favorite lost: %+v", got)
	}
	if len(store.saved) != 1 {
		t.Error("disk state changed")
	}
}

// U-F-21
func TestNewRepositoryLoadError(t *testing.T) {
	t.Parallel()
	if _, err := NewRepository(&memStore{loadErr: errInjected}); !errors.Is(err, errInjected) {
		t.Errorf("err = %v", err)
	}
	path := filepath.Join(t.TempDir(), "favorites.json")
	_ = os.WriteFile(path, []byte("{nope"), 0o644)
	if _, err := NewRepository(NewFileStore(path)); err == nil {
		t.Error("corrupt file must fail")
	}
}

// U-F-22
func TestConcurrentAdds(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "favorites.json")
	r, err := NewRepository(NewFileStore(path))
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	var created atomic.Int32
	for i := 0; i < 50; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			if _, c, err := r.Add(topicIn); err != nil {
				t.Error(err)
			} else if c {
				created.Add(1)
			}
		}()
		go func(i int) {
			defer wg.Done()
			in := CreateInput{Type: TypeVerse, Book: "Salmos", Chapter: 119, Verse: i + 1, Text: "x", Version: bible.NVI}
			if _, _, err := r.Add(in); err != nil {
				t.Error(err)
			}
			_ = r.List()
		}(i)
	}
	wg.Wait()
	if created.Load() != 1 {
		t.Errorf("topic created %d times", created.Load())
	}
	if n := len(r.List()); n != 51 {
		t.Errorf("list = %d, want 51", n)
	}
	reloaded, err := NewFileStore(path).Load()
	if err != nil || len(reloaded) != 51 || !reflect.DeepEqual(reloaded, r.List()) {
		t.Errorf("file not coherent: %d %v", len(reloaded), err)
	}
}

// U-F-23
func TestListEmptyIsNotNil(t *testing.T) {
	t.Parallel()
	r := newRepo(t, &memStore{})
	got := r.List()
	if got == nil {
		t.Fatal("List must not return nil")
	}
	b, _ := json.Marshal(got)
	if string(b) != "[]" {
		t.Errorf("serialized as %s", b)
	}
}

func TestNewUUID(t *testing.T) {
	t.Parallel()
	re := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
	seen := map[string]bool{}
	for i := 0; i < 1000; i++ {
		id := NewUUID()
		if !re.MatchString(id) {
			t.Fatalf("not a v4 UUID: %s", id)
		}
		if seen[id] {
			t.Fatalf("duplicate %s", id)
		}
		seen[id] = true
	}
}

// U-F-27 (F-02): the catalog rule applies only when creating. A file written
// before the rule, with a verse outside the catalog (Salmos 150:176), still
// loads, is listed and can be deleted.
func TestLoadVerseOutsideCatalog(t *testing.T) {
	t.Parallel()
	const id = "5d0c7a1e-2b3f-4a6c-9d8e-7f1a2b3c4d5e"
	path := filepath.Join(t.TempDir(), "favorites.json")
	data := `{"schemaVersion":1,"favorites":[{"id":"` + id + `","type":"verse","createdAt":"2026-12-01T10:00:00Z",` +
		`"book":"Salmos","chapter":150,"verse":176,"text":"cualquier texto","version":"nvi"}]}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	want := []Favorite{{ID: id, Type: TypeVerse, CreatedAt: time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		Book: "Salmos", Chapter: 150, Verse: 176, Text: "cualquier texto", Version: bible.NVI}}

	loaded, err := NewFileStore(path).Load()
	if err != nil || !reflect.DeepEqual(loaded, want) {
		t.Fatalf("Load = %+v, %v", loaded, err)
	}
	repo, err := NewRepository(NewFileStore(path))
	if err != nil {
		t.Fatalf("startup with an old out-of-catalog favorite: %v", err)
	}
	if got := repo.List(); !reflect.DeepEqual(got, want) {
		t.Errorf("List = %+v", got)
	}
	if err := repo.Delete(id); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if reloaded, err := NewFileStore(path).Load(); err != nil || len(reloaded) != 0 {
		t.Errorf("after delete: %+v, %v", reloaded, err)
	}
}
