// Package fakeprovider is a stand-in for Bible API (bible-api.deno.dev) used by
// tests and local demos. It mimics the upstream response shapes (object for a
// single verse, array for a range) but only ever returns PLACEHOLDER text:
// it must never contain real Bible text (RV1960 and NVI are copyrighted).
package fakeprovider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"innovasis-bible-api/internal/bible"
)

// Options tune the fake provider.
type Options struct {
	// Delay is applied before answering every /api/read request (to demo 504).
	Delay time.Duration
	// FailStatus, when non-zero, makes every /api/read request answer that status (to demo 502).
	FailStatus int
	// Hook, when set, is called for every incoming request (tests use it to count calls).
	Hook func(*http.Request)
}

// DefaultAddr is the default listen address of cmd/fakeprovider.
const DefaultAddr = ":8081"

// Config is the cmd/fakeprovider configuration.
type Config struct {
	Addr    string
	Options Options
}

// ConfigFromEnv parses FAKE_PROVIDER_ADDR, FAKE_PROVIDER_DELAY and FAKE_PROVIDER_FAIL_STATUS.
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{Addr: DefaultAddr}
	if v := strings.TrimSpace(getenv("FAKE_PROVIDER_ADDR")); v != "" {
		cfg.Addr = v
	}
	if v := strings.TrimSpace(getenv("FAKE_PROVIDER_DELAY")); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < 0 {
			return Config{}, fmt.Errorf("invalid FAKE_PROVIDER_DELAY %q: must be a non-negative duration", v)
		}
		cfg.Options.Delay = d
	}
	if v := strings.TrimSpace(getenv("FAKE_PROVIDER_FAIL_STATUS")); v != "" {
		s, err := strconv.Atoi(v)
		if err != nil || s < 100 || s > 599 {
			return Config{}, fmt.Errorf("invalid FAKE_PROVIDER_FAIL_STATUS %q: must be an HTTP status code", v)
		}
		cfg.Options.FailStatus = s
	}
	return cfg, nil
}

// PlaceholderText is the deterministic marker text returned for a verse.
func PlaceholderText(version string, book bible.Book, chapter, verse int) string {
	return fmt.Sprintf("[%s] %s %d:%d — texto de prueba", version, book.Name, chapter, verse)
}

// NewHandler returns the fake provider HTTP handler.
func NewHandler(opts Options) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/checkhealth", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]any{"ok": true})
	})
	mux.HandleFunc("GET /api/read/{version}/{book}/{chapter}/{verse}", func(w http.ResponseWriter, r *http.Request) {
		read(w, r, opts)
	})
	if opts.Hook == nil {
		return mux
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		opts.Hook(r)
		mux.ServeHTTP(w, r)
	})
}

type verseObject struct {
	Verse  string  `json:"verse"`
	Number int     `json:"number"`
	Study  *string `json:"study"`
	ID     int     `json:"id"`
}

type rangeVerse struct {
	Verse  string `json:"verse"`
	Number int    `json:"number"`
	ID     int    `json:"id"`
}

func read(w http.ResponseWriter, r *http.Request, opts Options) {
	if opts.Delay > 0 {
		t := time.NewTimer(opts.Delay)
		defer t.Stop()
		select {
		case <-t.C:
		case <-r.Context().Done():
			return
		}
	}
	if opts.FailStatus != 0 {
		writeJSON(w, opts.FailStatus, map[string]string{"error": "fake failure"})
		return
	}

	version := r.PathValue("version")
	if _, ok := bible.ParseVersion(version); !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid version"})
		return
	}
	book, ok := bible.BookBySlug(r.PathValue("book"))
	if !ok {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid book"})
		return
	}
	chapter, err := strconv.Atoi(r.PathValue("chapter"))
	if err != nil || chapter < 1 || chapter > book.Chapters {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid chapter"})
		return
	}

	seg := r.PathValue("verse")
	if from, to, isRange := strings.Cut(seg, "-"); isRange {
		a, errA := strconv.Atoi(from)
		b, errB := strconv.Atoi(to)
		if errA != nil || errB != nil || a < 1 || a >= b {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid range"})
			return
		}
		out := make([]rangeVerse, 0, b-a+1)
		for n := a; n <= b; n++ {
			out = append(out, rangeVerse{Verse: PlaceholderText(version, book, chapter, n), Number: n, ID: n})
		}
		writeJSON(w, http.StatusOK, out)
		return
	}
	n, err := strconv.Atoi(seg)
	if err != nil || n < 1 {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "Invalid range"})
		return
	}
	writeJSON(w, http.StatusOK, verseObject{Verse: PlaceholderText(version, book, chapter, n), Number: n, ID: n})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
