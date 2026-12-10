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

// Book describes one book: Number is its canonical position (1 Génesis …
// 66 Apocalipsis, column # of docs/topics/plan.md §4.1, which is also the
// bookid of bolls.life), Slug is what Bible API expects and Name is the
// canonical Spanish name returned by this API.
type Book struct {
	Number   int
	Slug     string
	Name     string
	Chapters int
}

// Data from upstream src/constants.ts (Spanish versification). Number is
// explicit in every entry and must equal the position in this list.
var books = []Book{
	{1, "genesis", "Génesis", 50},
	{2, "exodo", "Éxodo", 40},
	{3, "levitico", "Levítico", 27},
	{4, "numeros", "Números", 36},
	{5, "deuteronomio", "Deuteronomio", 34},
	{6, "josue", "Josué", 24},
	{7, "jueces", "Jueces", 21},
	{8, "rut", "Rut", 4},
	{9, "1-samuel", "1 Samuel", 31},
	{10, "2-samuel", "2 Samuel", 24},
	{11, "1-reyes", "1 Reyes", 22},
	{12, "2-reyes", "2 Reyes", 25},
	{13, "1-cronicas", "1 Crónicas", 29},
	{14, "2-cronicas", "2 Crónicas", 36},
	{15, "esdras", "Esdras", 10},
	{16, "nehemias", "Nehemías", 13},
	{17, "ester", "Ester", 10},
	{18, "job", "Job", 42},
	{19, "salmos", "Salmos", 150},
	{20, "proverbios", "Proverbios", 31},
	{21, "eclesiastes", "Eclesiastés", 12},
	{22, "cantares", "Cantares", 8},
	{23, "isaías", "Isaías", 66},
	{24, "jeremias", "Jeremías", 52},
	{25, "lamentaciones", "Lamentaciones", 5},
	{26, "ezequiel", "Ezequiel", 48},
	{27, "daniel", "Daniel", 12},
	{28, "oseas", "Oseas", 14},
	{29, "joel", "Joel", 3},
	{30, "amos", "Amós", 9},
	{31, "abdias", "Abdías", 1},
	{32, "jonas", "Jonás", 4},
	{33, "miqueas", "Miqueas", 7},
	{34, "nahum", "Nahúm", 3},
	{35, "habacuc", "Habacuc", 3},
	{36, "sofonias", "Sofonías", 3},
	{37, "hageo", "Hageo", 2},
	{38, "zacarias", "Zacarías", 14},
	{39, "malaquias", "Malaquías", 4},
	{40, "mateo", "Mateo", 28},
	{41, "marcos", "Marcos", 16},
	{42, "lucas", "Lucas", 24},
	{43, "juan", "Juan", 21},
	{44, "hechos", "Hechos", 28},
	{45, "romanos", "Romanos", 16},
	{46, "1-corintios", "1 Corintios", 16},
	{47, "2-corintios", "2 Corintios", 13},
	{48, "galatas", "Gálatas", 6},
	{49, "efesios", "Efesios", 6},
	{50, "filipenses", "Filipenses", 4},
	{51, "colosenses", "Colosenses", 4},
	{52, "1-tesalonicenses", "1 Tesalonicenses", 5},
	{53, "2-tesalonicenses", "2 Tesalonicenses", 3},
	{54, "1-timoteo", "1 Timoteo", 6},
	{55, "2-timoteo", "2 Timoteo", 4},
	{56, "tito", "Tito", 3},
	{57, "filemon", "Filemón", 1},
	{58, "hebreos", "Hebreos", 13},
	{59, "santiago", "Santiago", 5},
	{60, "1-pedro", "1 Pedro", 5},
	{61, "2-pedro", "2 Pedro", 3},
	{62, "1-juan", "1 Juan", 5},
	{63, "2-juan", "2 Juan", 1},
	{64, "3-juan", "3 Juan", 1},
	{65, "judas", "Judas", 1},
	{66, "apocalipsis", "Apocalipsis", 22},
}

var (
	bySlug   = map[string]Book{}
	byAny    = map[string]Book{}
	byNumber = map[int]Book{}
)

func init() {
	for _, b := range books {
		bySlug[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Name)] = b
		byNumber[b.Number] = b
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

// BookByNumber finds a book by its canonical number (1–66).
func BookByNumber(n int) (Book, bool) {
	b, ok := byNumber[n]
	return b, ok
}

// LookupBook finds a book by canonical name ("1 Corintios") or slug
// ("1-corintios"), case-insensitively. Accents must match.
func LookupBook(s string) (Book, bool) {
	b, ok := byAny[strings.ToLower(s)]
	return b, ok
}
