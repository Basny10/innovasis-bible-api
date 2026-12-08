package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

// schemaVersion is the only file format version this build understands.
const schemaVersion = 1

// Persister abstracts the disk so tests can force failures (AC4).
type Persister interface {
	// Load returns the stored favorites; a missing file yields (nil, nil).
	Load() ([]Favorite, error)
	// Save atomically replaces the stored list: all or nothing.
	Save(favs []Favorite) error
}

// tempFile is the subset of *os.File used by an atomic write.
type tempFile interface {
	Write(p []byte) (int, error)
	Sync() error
	Close() error
	Name() string
}

// fileSystem is the seam used to inject failures at every step of Save.
type fileSystem interface {
	MkdirAll(path string, perm os.FileMode) error
	CreateTemp(dir, pattern string) (tempFile, error)
	Rename(oldpath, newpath string) error
	Remove(name string) error
	ReadFile(name string) ([]byte, error)
}

type osFS struct{}

func (osFS) MkdirAll(path string, perm os.FileMode) error { return os.MkdirAll(path, perm) }
func (osFS) CreateTemp(dir, pattern string) (tempFile, error) {
	f, err := os.CreateTemp(dir, pattern)
	if err != nil {
		return nil, err
	}
	return f, nil
}
func (osFS) Rename(oldpath, newpath string) error { return os.Rename(oldpath, newpath) }
func (osFS) Remove(name string) error             { return os.Remove(name) }
func (osFS) ReadFile(name string) ([]byte, error) { return os.ReadFile(name) }

// FileStore persists favorites in a JSON document (docs/contract.md §7).
type FileStore struct {
	path string
	fs   fileSystem
}

// NewFileStore returns a store for the given file path.
func NewFileStore(path string) *FileStore { return &FileStore{path: path, fs: osFS{}} }

// Path returns the file location.
func (s *FileStore) Path() string { return s.path }

type fileDoc struct {
	SchemaVersion int        `json:"schemaVersion"`
	Favorites     []Favorite `json:"favorites"`
}

// Load reads the file. A missing file is an empty list; an unreadable,
// corrupt or unknown-version file is an error (the process must not start).
func (s *FileStore) Load() ([]Favorite, error) {
	data, err := s.fs.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read favorites file %s: %w", s.path, err)
	}
	var doc struct {
		SchemaVersion *int       `json:"schemaVersion"`
		Favorites     []Favorite `json:"favorites"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("favorites file %s is corrupt: %w", s.path, err)
	}
	if doc.SchemaVersion == nil || *doc.SchemaVersion != schemaVersion {
		return nil, fmt.Errorf("favorites file %s is corrupt: unsupported or missing schemaVersion (want %d)", s.path, schemaVersion)
	}
	seen := make(map[string]bool, len(doc.Favorites))
	for i, f := range doc.Favorites {
		if f.ID == "" {
			return nil, fmt.Errorf("favorites file %s is corrupt: favorite #%d has no id", s.path, i)
		}
		if f.Type != TypeTopic && f.Type != TypeVerse {
			return nil, fmt.Errorf("favorites file %s is corrupt: favorite %s has unknown type %q", s.path, f.ID, f.Type)
		}
		if seen[f.ID] {
			return nil, fmt.Errorf("favorites file %s is corrupt: duplicate id %s", s.path, f.ID)
		}
		seen[f.ID] = true
	}
	return doc.Favorites, nil
}

// Save writes favs atomically: temp file in the same directory → write →
// Sync → Close → Rename over the target. On any failure the temp file is
// removed and the previous target file is left untouched.
func (s *FileStore) Save(favs []Favorite) (err error) {
	if favs == nil {
		favs = []Favorite{}
	}
	data, err := json.MarshalIndent(fileDoc{SchemaVersion: schemaVersion, Favorites: favs}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode favorites: %w", err)
	}
	data = append(data, '\n')

	dir := filepath.Dir(s.path)
	if err := s.fs.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("create directory: %w", err)
	}
	tmp, err := s.fs.CreateTemp(dir, ".favorites-*.tmp")
	if err != nil {
		return fmt.Errorf("create temp file: %w", err)
	}
	tmpName := tmp.Name()
	closed := false
	defer func() {
		if err != nil {
			if !closed {
				_ = tmp.Close()
			}
			_ = s.fs.Remove(tmpName)
		}
	}()

	if _, err = tmp.Write(data); err != nil {
		return fmt.Errorf("write temp file: %w", err)
	}
	if err = tmp.Sync(); err != nil {
		return fmt.Errorf("sync temp file: %w", err)
	}
	closed = true
	if err = tmp.Close(); err != nil {
		return fmt.Errorf("close temp file: %w", err)
	}
	if err = s.fs.Rename(tmpName, s.path); err != nil {
		return fmt.Errorf("rename temp file: %w", err)
	}
	syncDir(dir)
	return nil
}

// syncDir makes the rename durable on POSIX systems; failures are ignored.
func syncDir(dir string) {
	if runtime.GOOS == "windows" {
		return
	}
	if d, err := os.Open(dir); err == nil {
		_ = d.Sync()
		_ = d.Close()
	}
}
