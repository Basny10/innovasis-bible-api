// Package bible holds the static Bible metadata shared by every slice: the
// supported versions and the registry of the 66 books (docs/topics/plan.md §4.1).
package bible

import "strings"

// Version is a Bible translation identifier as used by the provider.
type Version string

// Supported versions. RV1960 is the default.
const (
	RV1960 Version = "rv1960"
	NVI    Version = "nvi"
)

// Versions lists the supported versions in documented order.
var Versions = []Version{RV1960, NVI}

// VersionStrings returns Versions as plain strings (for error details).
func VersionStrings() []string {
	out := make([]string, len(Versions))
	for i, v := range Versions {
		out[i] = string(v)
	}
	return out
}

// ParseVersion matches s exactly (case-sensitive, no trimming).
func ParseVersion(s string) (Version, bool) {
	for _, v := range Versions {
		if string(v) == s {
			return v, true
		}
	}
	return "", false
}

// Book describes one book: Slug is what the provider expects, Name is the
// canonical Spanish name returned by this API.
type Book struct {
	Slug     string
	Name     string
	Chapters int
}

// Data from upstream src/constants.ts (Spanish versification).
var books = []Book{
	{"genesis", "Génesis", 50},
	{"exodo", "Éxodo", 40},
	{"levitico", "Levítico", 27},
	{"numeros", "Números", 36},
	{"deuteronomio", "Deuteronomio", 34},
	{"josue", "Josué", 24},
	{"jueces", "Jueces", 21},
	{"rut", "Rut", 4},
	{"1-samuel", "1 Samuel", 31},
	{"2-samuel", "2 Samuel", 24},
	{"1-reyes", "1 Reyes", 22},
	{"2-reyes", "2 Reyes", 25},
	{"1-cronicas", "1 Crónicas", 29},
	{"2-cronicas", "2 Crónicas", 36},
	{"esdras", "Esdras", 10},
	{"nehemias", "Nehemías", 13},
	{"ester", "Ester", 10},
	{"job", "Job", 42},
	{"salmos", "Salmos", 150},
	{"proverbios", "Proverbios", 31},
	{"eclesiastes", "Eclesiastés", 12},
	{"cantares", "Cantares", 8},
	{"isaías", "Isaías", 66},
	{"jeremias", "Jeremías", 52},
	{"lamentaciones", "Lamentaciones", 5},
	{"ezequiel", "Ezequiel", 48},
	{"daniel", "Daniel", 12},
	{"oseas", "Oseas", 14},
	{"joel", "Joel", 3},
	{"amos", "Amós", 9},
	{"abdias", "Abdías", 1},
	{"jonas", "Jonás", 4},
	{"miqueas", "Miqueas", 7},
	{"nahum", "Nahúm", 3},
	{"habacuc", "Habacuc", 3},
	{"sofonias", "Sofonías", 3},
	{"hageo", "Hageo", 2},
	{"zacarias", "Zacarías", 14},
	{"malaquias", "Malaquías", 4},
	{"mateo", "Mateo", 28},
	{"marcos", "Marcos", 16},
	{"lucas", "Lucas", 24},
	{"juan", "Juan", 21},
	{"hechos", "Hechos", 28},
	{"romanos", "Romanos", 16},
	{"1-corintios", "1 Corintios", 16},
	{"2-corintios", "2 Corintios", 13},
	{"galatas", "Gálatas", 6},
	{"efesios", "Efesios", 6},
	{"filipenses", "Filipenses", 4},
	{"colosenses", "Colosenses", 4},
	{"1-tesalonicenses", "1 Tesalonicenses", 5},
	{"2-tesalonicenses", "2 Tesalonicenses", 3},
	{"1-timoteo", "1 Timoteo", 6},
	{"2-timoteo", "2 Timoteo", 4},
	{"tito", "Tito", 3},
	{"filemon", "Filemón", 1},
	{"hebreos", "Hebreos", 13},
	{"santiago", "Santiago", 5},
	{"1-pedro", "1 Pedro", 5},
	{"2-pedro", "2 Pedro", 3},
	{"1-juan", "1 Juan", 5},
	{"2-juan", "2 Juan", 1},
	{"3-juan", "3 Juan", 1},
	{"judas", "Judas", 1},
	{"apocalipsis", "Apocalipsis", 22},
}

var (
	bySlug = map[string]Book{}
	byAny  = map[string]Book{}
)

func init() {
	for _, b := range books {
		bySlug[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Name)] = b
	}
}

// Books returns a copy of the registry in canonical order.
func Books() []Book {
	out := make([]Book, len(books))
	copy(out, books)
	return out
}

// BookBySlug finds a book by its provider slug, case-insensitively.
func BookBySlug(slug string) (Book, bool) {
	b, ok := bySlug[strings.ToLower(slug)]
	return b, ok
}

// LookupBook finds a book by canonical name ("1 Corintios") or slug
// ("1-corintios"), case-insensitively. Accents must match.
func LookupBook(s string) (Book, bool) {
	b, ok := byAny[strings.ToLower(s)]
	return b, ok
}
