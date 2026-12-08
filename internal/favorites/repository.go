package favorites

import (
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"
)

// ErrNotFound is returned by Delete for an unknown id.
var ErrNotFound = errors.New("favorite not found")

// StorageError wraps a persistence failure; the in-memory state is unchanged.
type StorageError struct {
	Op  string
	Err error
}

func (e *StorageError) Error() string { return "favorites " + e.Op + ": " + e.Err.Error() }
func (e *StorageError) Unwrap() error { return e.Err }

// Repository holds the favorites in memory (creation order) and persists
// every change before committing it ("persist then commit"): a failed write
// leaves memory and disk exactly as they were (AC4).
type Repository struct {
	mu    sync.Mutex
	favs  []Favorite
	store Persister
	newID func() string
	now   func() time.Time
}

// Option customizes a Repository (tests inject ids and clock).
type Option func(*Repository)

// WithIDGenerator overrides the UUID v4 generator.
func WithIDGenerator(f func() string) Option { return func(r *Repository) { r.newID = f } }

// WithClock overrides time.Now.
func WithClock(f func() time.Time) Option { return func(r *Repository) { r.now = f } }

// NewRepository loads the current favorites from store.
func NewRepository(store Persister, opts ...Option) (*Repository, error) {
	r := &Repository{store: store, newID: NewUUID, now: time.Now}
	for _, o := range opts {
		o(r)
	}
	favs, err := store.Load()
	if err != nil {
		return nil, err
	}
	r.favs = favs
	return r, nil
}

// List returns a copy of every favorite, oldest first; never nil.
func (r *Repository) List() []Favorite {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := slices.Clone(r.favs)
	if out == nil {
		out = []Favorite{}
	}
	return out
}

// Add stores a new favorite. If one with the same natural key exists it is
// returned unchanged with created=false and nothing is written.
func (r *Repository) Add(in CreateInput) (Favorite, bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	key := in.Key()
	for _, f := range r.favs {
		if f.Key() == key {
			return f, false, nil
		}
	}

	fav := in.favorite()
	fav.ID = r.newID()
	fav.CreatedAt = r.now().UTC().Truncate(time.Second)

	next := append(slices.Clone(r.favs), fav)
	if err := r.store.Save(next); err != nil {
		return Favorite{}, false, &StorageError{Op: "save", Err: err}
	}
	r.favs = next
	return fav, true, nil
}

// Delete removes a favorite by id; ErrNotFound if absent, *StorageError if
// the file could not be written (the favorite is then kept).
func (r *Repository) Delete(id string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	idx := slices.IndexFunc(r.favs, func(f Favorite) bool { return f.ID == id })
	if idx < 0 {
		return ErrNotFound
	}
	next := slices.Delete(slices.Clone(r.favs), idx, idx+1)
	if err := r.store.Save(next); err != nil {
		return &StorageError{Op: "save", Err: err}
	}
	r.favs = next
	return nil
}

// NewUUID returns a random RFC 4122 version 4 UUID.
func NewUUID() string {
	var b [16]byte
	_, _ = rand.Read(b[:]) // crypto/rand.Read never returns an error
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
