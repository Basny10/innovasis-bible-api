package upstream

import (
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// maxRetryAfter caps the pause that a 429 opens (D24).
const maxRetryAfter = 86400 * time.Second

// RetryAfter reads the Retry-After of h in seconds (D24): digits only and at
// least 1, capped at 86 400. A date, a decimal, a sign or 0 are not valid.
func RetryAfter(h http.Header) (time.Duration, bool) {
	v := strings.TrimSpace(h.Get("Retry-After"))
	if v == "" {
		return 0, false
	}
	for i := 0; i < len(v); i++ {
		if v[i] < '0' || v[i] > '9' {
			return 0, false
		}
	}
	v = strings.TrimLeft(v, "0")
	switch {
	case v == "":
		return 0, false
	case len(v) > 5: // 100000 s or more
		return maxRetryAfter, true
	}
	n, _ := strconv.Atoi(v)
	return min(time.Duration(n)*time.Second, maxRetryAfter), true
}

// Pause is the time during which a client sends no request, after a 429 with
// a valid Retry-After (D24). The zero value is no pause. It lives in memory
// only and is safe for concurrent use.
type Pause struct {
	mu    sync.Mutex
	until time.Time
}

// Left is what is left of the pause at now, or 0.
func (p *Pause) Left(now time.Time) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	if now.Before(p.until) {
		return p.until.Sub(now)
	}
	return 0
}

// Extend extends the pause to now+d, if that is later: it never shortens it.
func (p *Pause) Extend(now time.Time, d time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if until := now.Add(d); until.After(p.until) {
		p.until = until
	}
}
