// Package fakeprovider is a stand-in for the four verse providers, used by
// tests and local demos: Bible API (GET /api/read/…), bolls.life
// (POST /get-verses/), YouVersion Platform (GET /v1/bibles/…) and API Biblia en
// español (GET /api/books/…), on the same port. It mimics the upstream response
// shapes and markup, but only ever returns PLACEHOLDER text: it must never
// contain real Bible text (RV1960 and NVI are copyrighted).
package fakeprovider

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"innovasis-bible-api/internal/bible"
)

// Options tune the fake provider.
type Options struct {
	// Delay is applied before answering every Bible API read (to demo 504).
	Delay time.Duration
	// FailStatus, when non-zero, makes every Bible API read answer that status (to demo 502).
	FailStatus int
	// Empty makes every Bible API read answer 200 [], like the real host
	// since 2026-12-09 (to demo the fallback without network).
	Empty bool
	// BollsDelay is applied before answering every bolls.life request.
	BollsDelay time.Duration
	// BollsFailStatus, when non-zero, makes every bolls.life request answer that status.
	BollsFailStatus int
	// YVDelay is applied before answering every YouVersion request (/v1/…),
	// after the key check. It honours the cancellation of the request.
	YVDelay time.Duration
	// YVFailStatus, when non-zero, makes every YouVersion request answer that
	// status, with YouVersion's body for it (docs/topics/plan.md §12.4.7).
	YVFailStatus int
	// YVCacheControl, when non-empty, is the Cache-Control header of every 200
	// of /v1/… (to demo the response cache).
	YVCacheControl string
	// SBDelay is applied before answering every API Biblia en español request
	// (/api/books/…). It honours the cancellation of the request.
	SBDelay time.Duration
	// SBFailStatus, when non-zero, makes every API Biblia en español request
	// answer that status (docs/topics/plan.md §14.4.7).
	SBFailStatus int
	// SBCacheControl, when non-empty, is the Cache-Control header of every 200
	// of /api/books/… (to demo the response cache).
	SBCacheControl string
	// SBOtherTranslation makes every valid NVI request of API Biblia en español
	// get the ids and the texts of RVR1960 (to demo that it is never served as
	// nvi).
	SBOtherTranslation bool
	// Hook, when set, is called for every incoming request (tests use it to count calls).
	Hook func(*http.Request)
}

// DefaultAddr is the default listen address of cmd/fakeprovider.
const DefaultAddr = ":8081"

// BollsNotice is the synthetic stand-in for the notice that bolls.life
// serves instead of every NVI verse (docs/topics/plan.md §10.2, finding 6).
// Its <a> tag makes the fallback reject it, as it rejects the real one.
const BollsNotice = "Aviso de marcador: traducción retirada por el operador.<br><br>Más información en <a href=\"https://example.invalid/\">example.invalid</a>"

// maxVerse is the largest verse number of any chapter (Salmos 119).
const maxVerse = 176

// Config is the cmd/fakeprovider configuration.
type Config struct {
	Addr    string
	Options Options
}

// ConfigFromEnv parses FAKE_PROVIDER_ADDR, FAKE_PROVIDER_DELAY,
// FAKE_PROVIDER_FAIL_STATUS, FAKE_PROVIDER_EMPTY, FAKE_BOLLS_DELAY,
// FAKE_BOLLS_FAIL_STATUS, FAKE_YV_DELAY, FAKE_YV_FAIL_STATUS,
// FAKE_YV_CACHE_CONTROL, FAKE_SB_DELAY, FAKE_SB_FAIL_STATUS,
// FAKE_SB_CACHE_CONTROL and FAKE_SB_OTHER_TRANSLATION (docs/contract.md §6).
func ConfigFromEnv(getenv func(string) string) (Config, error) {
	cfg := Config{Addr: DefaultAddr}
	if v := strings.TrimSpace(getenv("FAKE_PROVIDER_ADDR")); v != "" {
		cfg.Addr = v
	}
	var err error
	if cfg.Options.Delay, err = delay(getenv, "FAKE_PROVIDER_DELAY"); err != nil {
		return Config{}, err
	}
	if cfg.Options.FailStatus, err = status(getenv, "FAKE_PROVIDER_FAIL_STATUS"); err != nil {
		return Config{}, err
	}
	if cfg.Options.Empty, err = boolean(getenv, "FAKE_PROVIDER_EMPTY"); err != nil {
		return Config{}, err
	}
	if cfg.Options.BollsDelay, err = delay(getenv, "FAKE_BOLLS_DELAY"); err != nil {
		return Config{}, err
	}
	if cfg.Options.BollsFailStatus, err = status(getenv, "FAKE_BOLLS_FAIL_STATUS"); err != nil {
		return Config{}, err
	}
	if cfg.Options.YVDelay, err = delay(getenv, "FAKE_YV_DELAY"); err != nil {
		return Config{}, err
	}
	if cfg.Options.YVFailStatus, err = status(getenv, "FAKE_YV_FAIL_STATUS"); err != nil {
		return Config{}, err
	}
	cfg.Options.YVCacheControl = strings.TrimSpace(getenv("FAKE_YV_CACHE_CONTROL"))
	if cfg.Options.SBDelay, err = delay(getenv, "FAKE_SB_DELAY"); err != nil {
		return Config{}, err
	}
	if cfg.Options.SBFailStatus, err = status(getenv, "FAKE_SB_FAIL_STATUS"); err != nil {
		return Config{}, err
	}
	cfg.Options.SBCacheControl = strings.TrimSpace(getenv("FAKE_SB_CACHE_CONTROL"))
	if cfg.Options.SBOtherTranslation, err = boolean(getenv, "FAKE_SB_OTHER_TRANSLATION"); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func delay(getenv func(string) string, name string) (time.Duration, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return 0, nil
	}
	d, err := time.ParseDuration(v)
	if err != nil || d < 0 {
		return 0, fmt.Errorf("invalid %s %q: must be a non-negative duration", name, v)
	}
	return d, nil
}

func status(getenv func(string) string, name string) (int, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return 0, nil
	}
	s, err := strconv.Atoi(v)
	if err != nil || s < 100 || s > 599 {
		return 0, fmt.Errorf("invalid %s %q: must be an HTTP status code", name, v)
	}
	return s, nil
}

func boolean(getenv func(string) string, name string) (bool, error) {
	v := strings.TrimSpace(getenv(name))
	if v == "" {
		return false, nil
	}
	b, err := strconv.ParseBool(v)
	if err != nil {
		return false, fmt.Errorf("invalid %s %q: must be true or false", name, v)
	}
	return b, nil
}

// PlaceholderText is the deterministic marker text of a Bible API verse.
func PlaceholderText(version string, book bible.Book, chapter, verse int) string {
	return fmt.Sprintf("[%s] %s %d:%d — texto de prueba", version, book.Name, chapter, verse)
}

// BollsPlaceholderText is the RAW marker text of a bolls.life RV1960 verse.
// Like the real text it has two spaces after a punctuation sign (pattern P1)
// and a <br> with no space after it (pattern P2), so the client has to clean
// it: once clean it reads "[RV1960] Juan 15:16 — texto de prueba, respaldo bolls".
func BollsPlaceholderText(book bible.Book, chapter, verse int) string {
	return fmt.Sprintf("[RV1960] %s %d:%d —  texto de prueba,<br>respaldo bolls", book.Name, chapter, verse)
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
	// {$}: exactly this path, with its trailing slash, like the real endpoint.
	mux.HandleFunc("POST /get-verses/{$}", func(w http.ResponseWriter, r *http.Request) {
		getVerses(w, r, opts)
	})
	mux.HandleFunc("GET /v1/bibles/{id}", func(w http.ResponseWriter, r *http.Request) {
		youVersion(w, r, opts, yvBibleRoute)
	})
	mux.HandleFunc("GET /v1/bibles/{id}/passages/{passage}", func(w http.ResponseWriter, r *http.Request) {
		youVersion(w, r, opts, yvPassageRoute)
	})
	mux.HandleFunc("GET /api/books/{book}/verses/{range}", func(w http.ResponseWriter, r *http.Request) {
		spanishBible(w, r, opts)
	})
	if opts.Hook == nil {
		return mux
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		opts.Hook(r)
		mux.ServeHTTP(w, r)
	})
}

// wait sleeps d, or less if the request is cancelled; it reports whether the
// request is still alive.
func wait(r *http.Request, d time.Duration) bool {
	if d <= 0 {
		return true
	}
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-r.Context().Done():
		return false
	}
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

// read emulates Bible API: GET /api/read/{version}/{book}/{chapter}/{verse|start-end}.
func read(w http.ResponseWriter, r *http.Request, opts Options) {
	if !wait(r, opts.Delay) {
		return
	}
	if opts.FailStatus != 0 {
		writeJSON(w, opts.FailStatus, map[string]string{"error": "fake failure"})
		return
	}
	if opts.Empty {
		writeJSON(w, http.StatusOK, []rangeVerse{})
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
	enc := json.NewEncoder(w)
	// Markup goes out as is ("<br>", not "<br>"), like bolls.life sends it.
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func writeHTML(w http.ResponseWriter, status int, body string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = io.WriteString(w, body)
}

// versesItem is one element of the body of POST /get-verses/; pointers tell
// a missing field from a zero one.
type versesItem struct {
	Translation *string `json:"translation"`
	Book        *int    `json:"book"`
	Chapter     *int    `json:"chapter"`
	Verses      *[]int  `json:"verses"`
}

// bollsVerse is one verse object of a bolls.life answer.
type bollsVerse struct {
	PK          int    `json:"pk"`
	Translation string `json:"translation"`
	Book        int    `json:"book"`
	Chapter     int    `json:"chapter"`
	Verse       int    `json:"verse"`
	Text        string `json:"text"`
}

// getVerses emulates bolls.life's POST /get-verses/ (docs/topics/plan.md
// §11.3.2): one inner array per element of the body, in order, and in each
// one an object per requested verse number, in the requested order. Like the
// real endpoint, it omits what does not exist: another translation, or a book,
// chapter or verse out of range (an inner [] when nothing is left).
func getVerses(w http.ResponseWriter, r *http.Request, opts Options) {
	// The body is read before waiting: the server only notices a client that
	// went away, and cancels r.Context(), once the request body is consumed.
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if !wait(r, opts.BollsDelay) {
		return
	}
	if opts.BollsFailStatus != 0 {
		writeHTML(w, opts.BollsFailStatus, "fake failure")
		return
	}

	var items []versesItem
	if err != nil || json.Unmarshal(body, &items) != nil || len(items) == 0 {
		writeHTML(w, http.StatusBadRequest, "Body json is incorrect")
		return
	}
	for _, it := range items {
		if it.Translation == nil || it.Book == nil || it.Chapter == nil || it.Verses == nil {
			writeHTML(w, http.StatusBadRequest, "Body json is incorrect")
			return
		}
	}

	out := make([][]bollsVerse, 0, len(items))
	for _, it := range items {
		inner := make([]bollsVerse, 0, len(*it.Verses))
		code, chapter := *it.Translation, *it.Chapter
		book, ok := bible.BookByNumber(*it.Book)
		if ok && chapter >= 1 && chapter <= book.Chapters && (code == "RV1960" || code == "NVI") {
			for _, n := range *it.Verses {
				if n < 1 || n > maxVerse {
					continue
				}
				text := BollsPlaceholderText(book, chapter, n)
				if code == "NVI" {
					text = BollsNotice
				}
				inner = append(inner, bollsVerse{
					PK: book.Number*1000000 + chapter*1000 + n, Translation: code,
					Book: book.Number, Chapter: chapter, Verse: n, Text: text,
				})
			}
		}
		out = append(out, inner)
	}
	writeJSON(w, http.StatusOK, out)
}
