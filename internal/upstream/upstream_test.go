package upstream

import (
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

var t0 = time.Date(2026, 12, 18, 10, 0, 0, 0, time.UTC)

func header(kv ...string) http.Header {
	h := http.Header{}
	for i := 0; i < len(kv); i += 2 {
		h.Add(kv[i], kv[i+1])
	}
	return h
}

// U-UP-1: the exact lifetime that each Cache-Control header gives (C3–C5).
func TestLifetime(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		h    http.Header
		life time.Duration // 0: not stored
	}{
		{"max-age=60", header("Cache-Control", "max-age=60"), 60 * time.Second},
		{"public, max-age=60", header("Cache-Control", "public, max-age=60"), 60 * time.Second},
		{"Max-Age=60", header("Cache-Control", "Max-Age=60"), 60 * time.Second},
		{"Age: 50", header("Cache-Control", "max-age=60", "Age", "50"), 10 * time.Second},
		{"s-maxage=10", header("Cache-Control", "max-age=60, s-maxage=10"), 10 * time.Second},
		{"Vary: Accept-Language", header("Cache-Control", "max-age=60", "Vary", "Accept-Language"), 60 * time.Second},
		{"today's API Biblia en español", header("Cache-Control", "public, max-age=14400", "Age", "400"), 14000 * time.Second},
		{"two lines", header("Cache-Control", "public", "Cache-Control", "max-age=60"), 60 * time.Second},
		{"larger s-maxage", header("Cache-Control", "max-age=60, s-maxage=90"), 60 * time.Second},
		{"Age that is not a number", header("Cache-Control", "max-age=60", "Age", "x"), 60 * time.Second},
		{"huge max-age", header("Cache-Control", "max-age=99999999999999999999"), maxDeltaSeconds * time.Second},
		{"no header", header(), 0},
		{"s-maxage alone", header("Cache-Control", "s-maxage=60"), 0},
		{"private", header("Cache-Control", "private, max-age=60"), 0},
		{"no-store", header("Cache-Control", "no-store"), 0},
		{"no-cache", header("Cache-Control", "no-cache, max-age=60"), 0},
		{"no-store on another line", header("Cache-Control", "max-age=60", "Cache-Control", "no-store"), 0},
		{"max-age=0", header("Cache-Control", "max-age=0"), 0},
		{"max-age=abc", header("Cache-Control", "max-age=abc"), 0},
		{`max-age="60"`, header("Cache-Control", `max-age="60"`), 0},
		{"max-age=-1", header("Cache-Control", "max-age=-1"), 0},
		{"two max-age", header("Cache-Control", "max-age=60, max-age=30"), 0},
		{"Age >= max-age", header("Cache-Control", "max-age=60", "Age", "60"), 0},
		{"Vary: *", header("Cache-Control", "max-age=60", "Vary", "*"), 0},
	}
	for _, tc := range cases {
		life, ok := Lifetime(tc.h)
		if life != tc.life || ok != (tc.life > 0) {
			t.Errorf("%s: %v, %v; want %v", tc.name, life, ok, tc.life)
		}
	}
}

// U-UP-2: an entry holds until 1 ns before it expires, and each URL is an
// entry of its own.
func TestCache(t *testing.T) {
	t.Parallel()
	c := NewCache[[]string]()
	const a, b = "https://example.invalid/a?version=NVI", "https://example.invalid/a?version=RVR1960"
	if _, ok := c.Get(a, t0); ok {
		t.Error("an empty cache has no entry")
	}
	c.Put(a, []string{"A"}, t0.Add(time.Minute))
	c.Put(b, []string{"B"}, t0.Add(time.Hour))
	for url, want := range map[string]string{a: "A", b: "B"} {
		if v, ok := c.Get(url, t0); !ok || len(v) != 1 || v[0] != want {
			t.Errorf("%s: %v, %v; want %s", url, v, ok, want)
		}
	}
	if _, ok := c.Get(a, t0.Add(time.Minute-time.Nanosecond)); !ok {
		t.Error("1 ns before it expires, the entry must hold")
	}
	if v, ok := c.Get(a, t0.Add(time.Minute)); ok || v != nil {
		t.Errorf("at the expiry: %v, %v; want no entry", v, ok)
	}
	if _, ok := c.Get(a, t0); ok {
		t.Error("an expired entry must be deleted (C6)")
	}
	if _, ok := c.Get(b, t0.Add(time.Minute)); !ok {
		t.Error("the other URL has its own expiry")
	}
	c.Put(a, []string{"A2"}, t0.Add(2*time.Minute))
	if v, ok := c.Get(a, t0.Add(time.Minute)); !ok || v[0] != "A2" {
		t.Errorf("stored again: %v, %v", v, ok)
	}
}

// U-UP-2: 20 goroutines use the same Cache and the same Pause (-race).
func TestConcurrentUse(t *testing.T) {
	t.Parallel()
	c := NewCache[string]()
	var p Pause
	var wg sync.WaitGroup
	for g := range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range 100 {
				url := fmt.Sprintf("https://example.invalid/%d", i%7)
				c.Put(url, url, t0.Add(time.Duration(g+1)*time.Second))
				if v, ok := c.Get(url, t0); ok && v != url {
					t.Errorf("%s: got %s", url, v)
				}
				c.Get(url, t0.Add(time.Duration(i)*time.Second))
				p.Extend(t0, time.Duration(g)*time.Second)
				p.Left(t0)
			}
		}()
	}
	wg.Wait()
	if left := p.Left(t0); left != 19*time.Second {
		t.Errorf("Left = %v, want the longest pause, 19s", left)
	}
}

// U-UP-2: the values of a Retry-After. It only counts as whole seconds, from
// 1 to 86 400.
func TestRetryAfter(t *testing.T) {
	t.Parallel()
	for v, want := range map[string]time.Duration{
		"30": 30 * time.Second, "1": time.Second, " 7 ": 7 * time.Second, "0030": 30 * time.Second,
		"86400": 24 * time.Hour, "86401": 24 * time.Hour, "999999": 24 * time.Hour,
	} {
		if d, ok := RetryAfter(header("Retry-After", v)); !ok || d != want {
			t.Errorf("Retry-After %q: %v, %v; want %v", v, d, ok, want)
		}
	}
	for _, v := range []string{"", "-", "abc", "-1", "0", "000", "1.5", "+30", "30s", "Wed, 21 Oct 2026 07:28:00 GMT"} {
		if d, ok := RetryAfter(header("Retry-After", v)); ok || d != 0 {
			t.Errorf("Retry-After %q: %v, %v; want none", v, d, ok)
		}
	}
	if _, ok := RetryAfter(header()); ok {
		t.Error("no header: want none")
	}
}

// U-UP-2: Left counts down to 0, and Extend never shortens a pause.
func TestPause(t *testing.T) {
	t.Parallel()
	var p Pause
	if left := p.Left(t0); left != 0 {
		t.Errorf("no pause yet: Left = %v", left)
	}
	p.Extend(t0, 30*time.Second)
	for after, want := range map[time.Duration]time.Duration{
		0: 30 * time.Second, 10 * time.Second: 20 * time.Second, 30*time.Second - 1: 1, 30 * time.Second: 0, time.Hour: 0,
	} {
		if left := p.Left(t0.Add(after)); left != want {
			t.Errorf("after %v: Left = %v, want %v", after, left, want)
		}
	}
	p.Extend(t0.Add(5*time.Second), 10*time.Second) // until 15 s: earlier
	if left := p.Left(t0); left != 30*time.Second {
		t.Errorf("a shorter pause shortened it: Left = %v", left)
	}
	p.Extend(t0.Add(5*time.Second), 40*time.Second) // until 45 s: later
	if left := p.Left(t0); left != 45*time.Second {
		t.Errorf("a longer pause did not extend it: Left = %v", left)
	}
}
