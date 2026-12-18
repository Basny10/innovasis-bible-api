package youversion

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// maxDeltaSeconds is the largest delta-seconds value that is kept (RFC 9111
// §1.2.2): a longer one counts as this many seconds.
const maxDeltaSeconds = 2147483648

// responseCache keeps the clean value of valid 200 answers for as long as
// their Cache-Control allows, and no longer (D25, rules C1–C7 of
// docs/topics/plan.md §12.4.5). The key is the full URL of the request, with
// its query (C1). It lives in memory only (C7): nothing goes to disk or to a
// log, and it is lost on restart. It holds at most one entry per verse of the
// catalog plus the metadata of the edition, so it needs no size limit.
type responseCache struct {
	mu      sync.Mutex
	entries map[string]cacheEntry
}

type cacheEntry struct {
	value   string
	expires time.Time
}

func newResponseCache() *responseCache {
	return &responseCache{entries: make(map[string]cacheEntry)}
}

// get returns the value stored for url if it is still fresh at now. An
// expired entry is deleted, so that the URL is asked again (C6).
func (c *responseCache) get(url string, now time.Time) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.entries[url]
	if !ok {
		return "", false
	}
	if !now.Before(e.expires) {
		delete(c.entries, url)
		return "", false
	}
	return e.value, true
}

// put stores value for url until expires.
func (c *responseCache) put(url, value string, expires time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[url] = cacheEntry{value: value, expires: expires}
}

// lifetime says for how long a valid 200 answer with header h may be reused
// (C3–C5); ok is false when it must not be stored:
//
//   - C3: it needs a max-age of whole seconds in Cache-Control, and neither
//     no-store, no-cache nor private (directive names ignore case); a max-age
//     of any other form ("60", abc, -1) counts as absent, and so does a
//     repeated one;
//   - C4: the lifetime is max-age minus Age (if Age is a whole number of
//     seconds); a valid and smaller s-maxage wins, but s-maxage alone is not
//     enough; a lifetime of 0 or less is not stored;
//   - C5: Vary: * is not stored. Any other Vary holds by itself, because every
//     request of the process to a URL carries the same headers.
func lifetime(h http.Header) (time.Duration, bool) {
	var maxAge, sMaxAge int64 = -1, -1
	seen := map[string]int{}
	for _, line := range h.Values("Cache-Control") {
		for _, directive := range strings.Split(line, ",") {
			name, value, _ := strings.Cut(strings.TrimSpace(directive), "=")
			name = strings.ToLower(strings.TrimSpace(name))
			seen[name]++
			switch name {
			case "no-store", "no-cache", "private":
				return 0, false
			case "max-age":
				maxAge = deltaSeconds(value)
			case "s-maxage":
				sMaxAge = deltaSeconds(value)
			}
		}
	}
	if maxAge < 0 || seen["max-age"] > 1 {
		return 0, false
	}
	life := maxAge
	if sMaxAge >= 0 && seen["s-maxage"] == 1 && sMaxAge < life {
		life = sMaxAge
	}
	if age := deltaSeconds(h.Get("Age")); age >= 0 {
		life -= age
	}
	for _, line := range h.Values("Vary") {
		for _, field := range strings.Split(line, ",") {
			if strings.TrimSpace(field) == "*" {
				return 0, false
			}
		}
	}
	if life <= 0 {
		return 0, false
	}
	return time.Duration(life) * time.Second, true
}

// deltaSeconds parses a whole number of seconds, digits only; -1 if it is not
// one. A huge value counts as maxDeltaSeconds.
func deltaSeconds(v string) int64 {
	v = strings.TrimSpace(v)
	if v == "" {
		return -1
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return -1
		}
	}
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil || n > maxDeltaSeconds {
		return maxDeltaSeconds
	}
	return n
}
