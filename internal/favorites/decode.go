package favorites

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"unicode/utf8"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
)

// MaxBodyBytes is the request body limit of POST /favorites (64 KiB).
const MaxBodyBytes int64 = 64 << 10

// Limits from the JSON Schema in docs/contract.md §3.
const (
	maxBookLen  = 40
	maxChapter  = 150
	maxVerse    = 176
	maxTextLen  = 2000
	issueNotAll = "campo no permitido"
	issueReq    = "es obligatorio"
	issueString = "debe ser una cadena"
	issueInt    = "debe ser un entero"
)

var topicIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]{0,63}$`)

var allowedFields = map[Type][]string{
	TypeTopic: {"type", "topicId"},
	TypeVerse: {"type", "book", "chapter", "verse", "text", "version"},
}

// utf8BOM is the UTF-8 byte order mark (F-01, contract §1).
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}

// DecodeCreateRequest reads and validates the body of POST /favorites,
// applying the precedence E2 (413, on the received bytes, BOM included) →
// leading BOM ignored → E1 (INVALID_JSON) → E3 (UNKNOWN_FAVORITE_TYPE) → E4
// and E17 (one VALIDATION_ERROR). Topic existence (E6) is checked by the
// handler. cat decides which verses can be saved (F-02) and must not be nil.
func DecodeCreateRequest(w http.ResponseWriter, r *http.Request, cat CatalogLookup) (CreateInput, error) {
	if r.Body == nil {
		return CreateInput{}, apierr.InvalidJSON()
	}
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, MaxBodyBytes))
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return CreateInput{}, apierr.PayloadTooLarge(MaxBodyBytes)
		}
		return CreateInput{}, apierr.InvalidJSON()
	}
	return DecodeCreate(body, cat)
}

// DecodeCreate validates a raw JSON body (without the size check). A verse
// is only accepted if cat.HasVerse says the API can return it (F-02).
func DecodeCreate(body []byte, cat CatalogLookup) (CreateInput, error) {
	// F-01: ignore exactly one UTF-8 BOM, and only at byte 0 (RFC 8259 §8.1).
	// TrimPrefix removes at most one, so a second BOM, a BOM after whitespace,
	// a BOM-only body or a UTF-16 body still fail below as INVALID_JSON.
	body = bytes.TrimPrefix(body, utf8BOM)
	obj, err := decodeObject(body)
	if err != nil {
		return CreateInput{}, apierr.InvalidJSON()
	}

	typ, ok := decodeType(obj)
	if !ok {
		return CreateInput{}, apierr.UnknownFavoriteType()
	}

	v := &validator{obj: obj}
	v.rejectUnknown(allowedFields[typ])

	in := CreateInput{Type: typ}
	switch typ {
	case TypeTopic:
		if s, ok := v.str("topicId"); ok {
			if topicIDPattern.MatchString(s) {
				in.TopicID = s
			} else {
				v.add("topicId", "formato inválido: debe cumplir ^[a-z][a-z0-9-]{0,63}$")
			}
		}
	case TypeVerse:
		// Each *OK flag is true only when the field is present, has the right
		// type and passed its own rule; the catalog check (E17) needs all three.
		book, bookOK := bible.Book{}, false
		if s, ok := v.str("book"); ok {
			switch n := utf8.RuneCountInString(s); {
			case n == 0:
				v.add("book", "es obligatorio y no puede estar vacío")
			case n > maxBookLen:
				v.add("book", fmt.Sprintf("debe tener como máximo %d caracteres", maxBookLen))
			default:
				if book, bookOK = bible.LookupBook(s); !bookOK {
					v.add("book", "libro desconocido: use el nombre en español (p. ej. \"1 Corintios\") o su slug (\"1-corintios\")")
				}
			}
		}
		chapterOK := false
		if n, ok := v.integer("chapter"); ok {
			switch {
			case bookOK && (n < 1 || n > book.Chapters):
				v.add("chapter", fmt.Sprintf("debe ser un entero entre 1 y %d para %s", book.Chapters, book.Name))
			case !bookOK && (n < 1 || n > maxChapter):
				v.add("chapter", fmt.Sprintf("debe ser un entero entre 1 y %d", maxChapter))
			default:
				chapterOK = true
			}
			in.Chapter = n
		}
		verseOK := false
		if n, ok := v.integer("verse"); ok {
			if n < 1 || n > maxVerse {
				v.add("verse", fmt.Sprintf("debe ser un entero entre 1 y %d", maxVerse))
			} else {
				verseOK = true
			}
			in.Verse = n
		}
		if s, ok := v.str("text"); ok {
			if strings.TrimSpace(s) == "" {
				v.add("text", "es obligatorio y no puede estar vacío")
			} else if utf8.RuneCountInString(s) > maxTextLen {
				v.add("text", fmt.Sprintf("debe tener como máximo %d caracteres", maxTextLen))
			}
			in.Text = strings.TrimSpace(s)
		}
		if s, ok := v.str("version"); ok {
			if ver, ok := bible.ParseVersion(s); ok {
				in.Version = ver
			} else {
				v.add("version", "debe ser \"rv1960\" o \"nvi\"")
			}
		}
		// F-02 (E17): only verses the API can return may be saved. Checked
		// only when book, chapter and verse have no other issue, so "verse"
		// never gets two entries; it accumulates with text, version and
		// unknown-field issues. The version plays no part and there is no
		// network call.
		if bookOK && chapterOK && verseOK && !cat.HasVerse(book, in.Chapter, in.Verse) {
			v.add("verse", fmt.Sprintf("no es un versículo devuelto por la API: %s %d:%d no está en ninguna referencia del catálogo (ver GET /api/v1/topics)", book.Name, in.Chapter, in.Verse))
		}
		in.Book = book.Name
	}

	if len(v.issues) > 0 {
		sort.SliceStable(v.issues, func(i, j int) bool { return v.issues[i].Field < v.issues[j].Field })
		return CreateInput{}, apierr.Validation(v.issues)
	}
	return in, nil
}

// decodeObject requires exactly one JSON object and nothing after it.
func decodeObject(body []byte) (map[string]json.RawMessage, error) {
	dec := json.NewDecoder(bytes.NewReader(body))
	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil {
		return nil, err
	}
	if obj == nil { // literal null
		return nil, errors.New("not an object")
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, errors.New("trailing data after JSON object")
	}
	return obj, nil
}

func decodeType(obj map[string]json.RawMessage) (Type, bool) {
	raw, ok := obj["type"]
	if !ok || isNull(raw) {
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", false
	}
	switch Type(s) {
	case TypeTopic, TypeVerse:
		return Type(s), true
	}
	return "", false
}

func isNull(raw json.RawMessage) bool { return string(bytes.TrimSpace(raw)) == "null" }

type validator struct {
	obj    map[string]json.RawMessage
	issues []apierr.FieldIssue
}

func (v *validator) add(field, issue string) {
	v.issues = append(v.issues, apierr.FieldIssue{Field: field, Issue: issue})
}

func (v *validator) rejectUnknown(allowed []string) {
	keys := make([]string, 0, len(v.obj))
	for k := range v.obj {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		known := false
		for _, a := range allowed {
			if k == a {
				known = true
				break
			}
		}
		if !known {
			v.add(k, issueNotAll)
		}
	}
}

// str returns the string value of a required field, recording an issue when
// it is absent, null or not a string.
func (v *validator) str(field string) (string, bool) {
	raw, ok := v.obj[field]
	if !ok || isNull(raw) {
		v.add(field, issueReq)
		return "", false
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		v.add(field, issueString)
		return "", false
	}
	return s, true
}

// integer returns the integer value of a required field. Strings ("3") and
// numbers with a fractional part or exponent (3.5, 3.0) are type errors.
func (v *validator) integer(field string) (int, bool) {
	raw, ok := v.obj[field]
	if !ok || isNull(raw) {
		v.add(field, issueReq)
		return 0, false
	}
	var n int
	if err := json.Unmarshal(raw, &n); err != nil {
		v.add(field, issueInt)
		return 0, false
	}
	return n, true
}
