package fakeprovider

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"innovasis-bible-api/internal/bible"
)

// API Biblia en español emulation (docs/topics/plan.md §14.4.7, D39): the
// verses of one range, with placeholder text only.

// sbTranslations are the translations of the real API.
var sbTranslations = map[string]bool{"RVR1960": true, "LBLA": true, "NVI": true}

// SBTitle is the placeholder title in the "text" field of the first verse of
// an answer. Like the real field, it never holds the verse itself.
const SBTitle = `<h2 class="ms">Título de marcador</h2>`

// SBPlaceholderText is the RAW marker "cleanText" of a verse of translation
// (NVI, RVR1960 or LBLA). It starts with the verse number stuck to the text,
// like the real one. Its two spaces, which the real one does not have, are
// there so that the client has to apply L5: once clean it reads "[NVI] Juan
// 15:16 — texto de prueba, API Biblia en español".
func SBPlaceholderText(translation string, book bible.Book, chapter, verse int) string {
	return fmt.Sprintf("%d[%s] %s %d:%d —  texto de prueba, API Biblia en español", verse, translation, book.Name, chapter, verse)
}

// sbVerse is one verse, in the field order of the real API.
type sbVerse struct {
	ID            string `json:"id"`
	Reference     string `json:"reference"`
	ChapterID     string `json:"chapterId"`
	ChapterNumber int    `json:"chapterNumber"`
	VerseNumber   int    `json:"verseNumber"`
	Text          string `json:"text"`
	CleanText     string `json:"cleanText"`
}

// sbProblem writes an error like the real API: application/problem+json.
func sbProblem(w http.ResponseWriter, status int) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Title  string `json:"title"`
		Status int    `json:"status"`
		Detail string `json:"detail"`
	}{http.StatusText(status), status, "detalle de marcador"})
}

// sbRange is the only range form the client uses, {chapter}:{from}-{to}. The
// real API admits others: "15:16", without an end, is the rest of the chapter.
var sbRange = regexp.MustCompile(`^([0-9]{1,9}):([0-9]{1,9})-([0-9]{1,9})$`)

// spanishBible emulates GET /api/books/{book}/verses/{range}?version=NVI. In
// this order: SBDelay, SBFailStatus (a 429 has no Retry-After, because the
// real API has not been seen to send one), the checks of the request, with
// the statuses of the real API, and the verses.
func spanishBible(w http.ResponseWriter, r *http.Request, opts Options) {
	if !wait(r, opts.SBDelay) {
		return
	}
	if opts.SBFailStatus != 0 {
		sbProblem(w, opts.SBFailStatus)
		return
	}

	// {book} is spa-{translation}:{OSIS}. Without version, the real API
	// assumes RVR1960, and the id of another translation is then not found.
	id, isSpanish := strings.CutPrefix(r.PathValue("book"), "spa-")
	translation, code, _ := strings.Cut(id, ":")
	book, knownBook := bible.BookByOSIS(code)
	version := "RVR1960"
	if v, ok := r.URL.Query()["version"]; ok {
		version = v[0]
	}
	if !isSpanish || !knownBook || !sbTranslations[translation] || !sbTranslations[version] {
		sbProblem(w, http.StatusUnprocessableEntity)
		return
	}
	if version != translation {
		sbProblem(w, http.StatusNotFound)
		return
	}

	m := sbRange.FindStringSubmatch(r.PathValue("range"))
	if m == nil {
		sbProblem(w, http.StatusUnprocessableEntity)
		return
	}
	chapter, _ := strconv.Atoi(m[1])
	from, _ := strconv.Atoi(m[2])
	to, _ := strconv.Atoi(m[3])
	if from > to {
		sbProblem(w, http.StatusUnprocessableEntity)
		return
	}
	if chapter < 1 || chapter > book.Chapters || from < 1 || to > maxVerse {
		sbProblem(w, http.StatusNotFound)
		return
	}

	if opts.SBOtherTranslation && translation == "NVI" {
		translation = "RVR1960"
	}
	chapterID := fmt.Sprintf("spa-%s:%s.%d", translation, book.OSIS, chapter)
	out := make([]sbVerse, 0, to-from+1)
	for n := from; n <= to; n++ {
		title := ""
		if n == from {
			title = SBTitle
		}
		out = append(out, sbVerse{
			ID:        fmt.Sprintf("%s.%d", chapterID, n),
			Reference: fmt.Sprintf("%s %d:%d", book.Name, chapter, n),
			ChapterID: chapterID, ChapterNumber: chapter, VerseNumber: n,
			Text: title, CleanText: SBPlaceholderText(translation, book, chapter, n),
		})
	}
	if opts.SBCacheControl != "" {
		w.Header().Set("Cache-Control", opts.SBCacheControl)
	}
	writeJSON(w, http.StatusOK, out)
}
