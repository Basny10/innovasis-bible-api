package favorites

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"innovasis-bible-api/internal/bible"
)

var t0 = time.Date(2026, 12, 7, 18, 0, 0, 0, time.UTC)

func sampleFavorites() []Favorite {
	return []Favorite{
		{ID: "3f1c9a2e-8b4d-4c6a-9f10-2d7e5b8a1c34", Type: TypeTopic, CreatedAt: t0, TopicID: "baptism", Name: "Bautismo"},
		{ID: "b7e2d4f1-0a9c-4e3b-8d21-6c5f9e7a3b02", Type: TypeVerse, CreatedAt: t0.Add(time.Minute),
			Book: "Juan", Chapter: 3, Verse: 16, Text: "[rv1960] Juan 3:16 — texto de prueba", Version: bible.RV1960},
	}
}

// U-F-10
func TestLoadMissingFile(t *testing.T) {
	t.Parallel()
	favs, err := NewFileStore(filepath.Join(t.TempDir(), "nope", "favorites.json")).Load()
	if favs != nil || err != nil {
		t.Errorf("got %v, %v", favs, err)
	}
}

// U-F-11
func TestSaveLoadRoundTrip(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "favorites.json")
	s := NewFileStore(path)
	if s.Path() != path {
		t.Errorf("path = %s", s.Path())
	}
	want := sampleFavorites()
	if err := s.Save(want); err != nil {
		t.Fatal(err)
	}
	got, err := s.Load()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip mismatch:\n got %+v\nwant %+v", got, want)
	}
	raw, _ := os.ReadFile(path)
	if !bytes.HasPrefix(raw, []byte("{\n  \"schemaVersion\": 1,\n  \"favorites\": [\n    {")) || !bytes.HasSuffix(raw, []byte("}\n")) {
		t.Errorf("unexpected file layout:\n%s", raw)
	}
	// an empty list is written as [] (never null)
	if err := s.Save(nil); err != nil {
		t.Fatal(err)
	}
	raw, _ = os.ReadFile(path)
	var doc map[string]any
	_ = json.Unmarshal(raw, &doc)
	if favs, ok := doc["favorites"].([]any); !ok || len(favs) != 0 {
		t.Errorf("empty list written as %s", raw)
	}
}

// U-F-12
func TestLoadCorrupt(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"broken json":      `{"schemaVersion":1,"favorites":[`,
		"empty file":       ``,
		"schema 2":         `{"schemaVersion":2,"favorites":[]}`,
		"no schema":        `{"favorites":[]}`,
		"not an object":    `[]`,
		"duplicate ids":    `{"schemaVersion":1,"favorites":[{"id":"a","type":"topic","createdAt":"2026-12-07T18:00:00Z","topicId":"soul","name":"Alma"},{"id":"a","type":"topic","createdAt":"2026-12-07T18:00:00Z","topicId":"baptism","name":"Bautismo"}]}`,
		"missing id":       `{"schemaVersion":1,"favorites":[{"type":"topic","createdAt":"2026-12-07T18:00:00Z","topicId":"soul","name":"Alma"}]}`,
		"unknown type":     `{"schemaVersion":1,"favorites":[{"id":"a","type":"chapter","createdAt":"2026-12-07T18:00:00Z"}]}`,
		"bad created date": `{"schemaVersion":1,"favorites":[{"id":"a","type":"topic","createdAt":"yesterday","topicId":"soul","name":"Alma"}]}`,
	}
	for name, content := range cases {
		path := filepath.Join(t.TempDir(), "favorites.json")
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
		if _, err := NewFileStore(path).Load(); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestLoadUnreadable(t *testing.T) {
	t.Parallel()
	dir := t.TempDir() // a directory cannot be read as a file
	if _, err := NewFileStore(dir).Load(); err == nil {
		t.Error("expected error")
	}
}

// U-F-13
func TestSaveCreatesParentDirectories(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "dir", "sub", "favorites.json")
	if err := NewFileStore(path).Save(sampleFavorites()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Errorf("file not created: %v", err)
	}
}

// faultyFS wraps the real file system and fails at one step.
type faultyFS struct {
	osFS
	failAt string
}

var errInjected = errors.New("injected failure")

func (f faultyFS) MkdirAll(path string, perm os.FileMode) error {
	if f.failAt == "MkdirAll" {
		return errInjected
	}
	return f.osFS.MkdirAll(path, perm)
}

func (f faultyFS) CreateTemp(dir, pattern string) (tempFile, error) {
	if f.failAt == "CreateTemp" {
		return nil, errInjected
	}
	tf, err := f.osFS.CreateTemp(dir, pattern)
	if err != nil {
		return nil, err
	}
	return &faultyTemp{tempFile: tf, failAt: f.failAt}, nil
}

func (f faultyFS) Rename(oldpath, newpath string) error {
	if f.failAt == "Rename" {
		return errInjected
	}
	return f.osFS.Rename(oldpath, newpath)
}

type faultyTemp struct {
	tempFile
	failAt string
}

func (t *faultyTemp) Write(p []byte) (int, error) {
	if t.failAt == "Write" {
		// simulate a partial write before failing
		_, _ = t.tempFile.Write(p[:len(p)/2])
		return len(p) / 2, errInjected
	}
	return t.tempFile.Write(p)
}

func (t *faultyTemp) Sync() error {
	if t.failAt == "Sync" {
		return errInjected
	}
	return t.tempFile.Sync()
}

func (t *faultyTemp) Close() error {
	if t.failAt == "Close" {
		_ = t.tempFile.Close()
		return errInjected
	}
	return t.tempFile.Close()
}

// U-F-14
func TestSaveFailureKeepsPreviousFile(t *testing.T) {
	t.Parallel()
	for _, step := range []string{"MkdirAll", "CreateTemp", "Write", "Sync", "Close", "Rename"} {
		t.Run(step, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			path := filepath.Join(dir, "favorites.json")
			good := NewFileStore(path)
			if err := good.Save(sampleFavorites()[:1]); err != nil {
				t.Fatal(err)
			}
			before, _ := os.ReadFile(path)

			bad := &FileStore{path: path, fs: faultyFS{failAt: step}}
			err := bad.Save(sampleFavorites())
			if !errors.Is(err, errInjected) {
				t.Fatalf("Save error = %v", err)
			}
			after, _ := os.ReadFile(path)
			if !bytes.Equal(before, after) {
				t.Errorf("target file changed:\nbefore %s\nafter  %s", before, after)
			}
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".favorites-") {
					t.Errorf("temp file left behind: %s", e.Name())
				}
			}
			if favs, err := good.Load(); err != nil || len(favs) != 1 {
				t.Errorf("previous content unreadable: %v %v", favs, err)
			}
		})
	}
}
