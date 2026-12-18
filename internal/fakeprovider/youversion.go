package fakeprovider

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"

	"innovasis-bible-api/internal/bible"
)

// YouVersion Platform emulation (docs/topics/plan.md §12.4.7, D29): the
// metadata of an edition and the passage of one verse, with placeholder text
// only.

// YVKeyHeader is the header that carries the App Key. The fake requires it,
// but accepts any non-empty value: demos use a placeholder key, never a real
// one.
const YVKeyHeader = "X-YVP-App-Key"

// YVAttribution and YVPromotional are the placeholder copyright and
// promotional_content of every edition the fake serves.
const (
	YVAttribution = "[NVI] Atribución de marcador del proveedor falso"
	YVPromotional = "https://example.invalid/"
)

// yvBibleIDs are the editions the fake serves: the three NVI editions of
// Biblica that the API accepts (D18).
var yvBibleIDs = map[string]bool{"128": true, "2664": true, "1637": true}

// YVPlaceholderText is the RAW marker content of a YouVersion verse. Its two
// spaces and its line break are there so that the client has to apply L5:
// once clean it reads "[NVI] Juan 15:16 — texto de prueba, YouVersion".
func YVPlaceholderText(book bible.Book, chapter, verse int) string {
	return fmt.Sprintf("[NVI] %s %d:%d —  texto de prueba,\nYouVersion", book.Name, chapter, verse)
}

// yvBible is the metadata of an edition, in YouVersion's field order.
type yvBible struct {
	ID                 int    `json:"id"`
	Abbreviation       string `json:"abbreviation"`
	Title              string `json:"title"`
	LanguageTag        string `json:"language_tag"`
	Copyright          string `json:"copyright"`
	PromotionalContent string `json:"promotional_content"`
	PublisherName      string `json:"publisher_name"`
}

// yvPassage is the answer for one passage.
type yvPassage struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	Reference string `json:"reference"`
}

type yvFault struct {
	Fault struct {
		FaultString string `json:"faultstring"`
	} `json:"fault"`
}

func newYVFault(s string) yvFault {
	var f yvFault
	f.Fault.FaultString = s
	return f
}

type yvMessage struct {
	Message string `json:"message"`
}

// youVersion runs what both routes share, in this order: the key check, then
// YVDelay, then YVFailStatus, then the route itself.
func youVersion(w http.ResponseWriter, r *http.Request, opts Options, route func(http.ResponseWriter, *http.Request, Options)) {
	if r.Header.Get(YVKeyHeader) == "" {
		writeJSON(w, http.StatusUnauthorized, newYVFault("Failed to resolve API Key variable"))
		return
	}
	if !wait(r, opts.YVDelay) {
		return
	}
	if opts.YVFailStatus != 0 {
		yvFailure(w, opts.YVFailStatus)
		return
	}
	route(w, r, opts)
}

// yvFailure answers status with YouVersion's body for it (§12.2); the client
// only looks at the status.
func yvFailure(w http.ResponseWriter, status int) {
	switch status {
	case http.StatusUnauthorized:
		writeJSON(w, status, newYVFault("Invalid ApiKey"))
	case http.StatusForbidden:
		writeJSON(w, status, yvMessage{"Forbidden"})
	case http.StatusNotFound:
		writeJSON(w, status, yvMessage{"Not Found"})
	case http.StatusUnprocessableEntity:
		writeJSON(w, status, yvMessage{"Request validation failed"})
	case http.StatusTooManyRequests:
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Retry-After", "30")
		w.WriteHeader(status)
		_, _ = io.WriteString(w, "Rate limit exceeded.")
	default:
		writeJSON(w, status, yvMessage{"fake failure"})
	}
}

// yvOK answers 200 with v and, if set, the YVCacheControl header.
func yvOK(w http.ResponseWriter, opts Options, v any) {
	if opts.YVCacheControl != "" {
		w.Header().Set("Cache-Control", opts.YVCacheControl)
	}
	writeJSON(w, http.StatusOK, v)
}

// yvBibleRoute emulates GET /v1/bibles/{id}.
func yvBibleRoute(w http.ResponseWriter, r *http.Request, opts Options) {
	id := r.PathValue("id")
	if !yvBibleIDs[id] {
		writeJSON(w, http.StatusNotFound, yvMessage{"Not Found"})
		return
	}
	n, _ := strconv.Atoi(id)
	yvOK(w, opts, yvBible{
		ID: n, Abbreviation: "NVI-S", Title: "[marcador] NVI " + id, LanguageTag: "es",
		Copyright: YVAttribution, PromotionalContent: YVPromotional, PublisherName: "Editorial de marcador",
	})
}

// yvPassageRoute emulates GET /v1/bibles/{id}/passages/{passage} for one
// verse, {USFM}.{chapter}.{verse}, in its canonical form. The client only
// asks for single verses, so ranges and chapters are not emulated: they get
// 404, like an unknown book, a chapter or verse out of range, or an unknown
// edition. A format other than text gets 422.
func yvPassageRoute(w http.ResponseWriter, r *http.Request, opts Options) {
	if f, ok := r.URL.Query()["format"]; ok && (len(f) != 1 || f[0] != "text") {
		writeJSON(w, http.StatusUnprocessableEntity, yvMessage{"Request validation failed"})
		return
	}
	passage := r.PathValue("passage")
	book, chapter, verse, ok := parseVerseID(passage)
	if !ok || !yvBibleIDs[r.PathValue("id")] {
		writeJSON(w, http.StatusNotFound, yvMessage{"Not Found"})
		return
	}
	yvOK(w, opts, yvPassage{
		ID:        passage,
		Content:   YVPlaceholderText(book, chapter, verse),
		Reference: fmt.Sprintf("%s %d:%d", book.Name, chapter, verse),
	})
}

// parseVerseID parses "JHN.15.16": a USFM code, a chapter of that book and a
// verse from 1 to 176, written canonically (no sign, no leading zero).
func parseVerseID(s string) (bible.Book, int, int, bool) {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return bible.Book{}, 0, 0, false
	}
	book, ok := bible.BookByUSFM(parts[0])
	chapter, errC := strconv.Atoi(parts[1])
	verse, errV := strconv.Atoi(parts[2])
	if !ok || errC != nil || errV != nil || chapter < 1 || chapter > book.Chapters || verse < 1 || verse > maxVerse ||
		fmt.Sprintf("%s.%d.%d", book.USFM, chapter, verse) != s {
		return bible.Book{}, 0, 0, false
	}
	return book, chapter, verse, true
}

// LogRequests wraps h to write one log line per request (D29): "fake request"
// with the method, the path and the status, so that the manual tests can count
// requests. It never logs headers, the query or bodies.
func LogRequests(h http.Handler, logger *slog.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		h.ServeHTTP(sw, r)
		logger.Info("fake request", "method", r.Method, "path", r.URL.Path, "status", sw.status)
	})
}

// statusWriter records the status of a response; 200 if the handler wrote
// nothing, as net/http does.
type statusWriter struct {
	http.ResponseWriter
	status int
	wrote  bool
}

func (s *statusWriter) WriteHeader(code int) {
	if !s.wrote {
		s.status, s.wrote = code, true
	}
	s.ResponseWriter.WriteHeader(code)
}

func (s *statusWriter) Write(b []byte) (int, error) {
	s.wrote = true
	return s.ResponseWriter.Write(b)
}

func (s *statusWriter) Unwrap() http.ResponseWriter { return s.ResponseWriter }
