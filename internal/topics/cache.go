package topics

import (
	"slices"
	"sync"
	"time"

	"innovasis-bible-api/internal/bible"
)

// cacheKey identifies a cached fallback result: a topic in a version, from one
// fallback. A version may have several fallbacks, and each one only serves
// again what it served itself: the answer names the provider.
type cacheKey struct {
	fallback string // Source.Name
	topicID  string
	version  bible.Version
}

type cacheEntry struct {
	verses  []VerseDTO
	expires time.Time
}

// resultCache keeps the successes of the fallbacks in memory, per fallback,
// topic and version (decision D14 of docs/topics/plan.md §11.3.3). Only a
// Source with a positive CacheTTL uses it: today bolls.life, with one entry
// per topic (5). So it needs no size limit nor cleanup goroutine: an expired
// entry is replaced by the next success. Errors are never stored. It stores
// and returns copies, so no caller can change what the next one gets.
type resultCache struct {
	mu      sync.Mutex
	entries map[cacheKey]cacheEntry
}

func newResultCache() *resultCache {
	return &resultCache{entries: map[cacheKey]cacheEntry{}}
}

// get returns a copy of the verses stored for key, if they are still valid
// at now (now before the expiry).
func (c *resultCache) get(key cacheKey, now time.Time) ([]VerseDTO, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[key]
	if !ok || !now.Before(e.expires) {
		return nil, false
	}
	return slices.Clone(e.verses), true
}

// put stores a copy of verses for key until expires.
func (c *resultCache) put(key cacheKey, verses []VerseDTO, expires time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = cacheEntry{verses: slices.Clone(verses), expires: expires}
}
