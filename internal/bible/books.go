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

// nviCredit is the fixed NVI credit (docs/contract.md §2.3, decision D36 of
// docs/topics/plan.md §14.3). It has no year, edition or permission, because
// they cannot be checked: the providers that send no credit do not say which
// edition they serve, nor under which license.
const nviCredit = "Texto bíblico tomado de la Santa Biblia, Nueva Versión Internacional (NVI). © Biblica, Inc."

// Credit is the line that must go with any text of v whose provider gives no
// attribution of its own; "" when v needs none. Every nvi text carries one,
// whoever serves it.
func (v Version) Credit() string {
	if v == NVI {
		return nviCredit
	}
	return ""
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
// bookid of bolls.life), USFM is its standard three-character code (GEN …
// REV, the book of a YouVersion passage id; plan §12.2), OSIS is its OSIS code
// (Gen … Rev, the book of an API Biblia en español id; plan §14.2), Slug is
// what Bible API expects and Name is the canonical Spanish name returned by
// this API.
type Book struct {
	Number   int
	USFM     string
	OSIS     string
	Slug     string
	Name     string
	Chapters int
}

// Data from upstream src/constants.ts (Spanish versification). Number is
// explicit in every entry and must equal the position in this list; the USFM
// and OSIS codes follow the same order (plan §12.2 and §14.2).
var books = []Book{
	{1, "GEN", "Gen", "genesis", "Génesis", 50},
	{2, "EXO", "Exod", "exodo", "Éxodo", 40},
	{3, "LEV", "Lev", "levitico", "Levítico", 27},
	{4, "NUM", "Num", "numeros", "Números", 36},
	{5, "DEU", "Deut", "deuteronomio", "Deuteronomio", 34},
	{6, "JOS", "Josh", "josue", "Josué", 24},
	{7, "JDG", "Judg", "jueces", "Jueces", 21},
	{8, "RUT", "Ruth", "rut", "Rut", 4},
	{9, "1SA", "1Sam", "1-samuel", "1 Samuel", 31},
	{10, "2SA", "2Sam", "2-samuel", "2 Samuel", 24},
	{11, "1KI", "1Kgs", "1-reyes", "1 Reyes", 22},
	{12, "2KI", "2Kgs", "2-reyes", "2 Reyes", 25},
	{13, "1CH", "1Chr", "1-cronicas", "1 Crónicas", 29},
	{14, "2CH", "2Chr", "2-cronicas", "2 Crónicas", 36},
	{15, "EZR", "Ezra", "esdras", "Esdras", 10},
	{16, "NEH", "Neh", "nehemias", "Nehemías", 13},
	{17, "EST", "Esth", "ester", "Ester", 10},
	{18, "JOB", "Job", "job", "Job", 42},
	{19, "PSA", "Ps", "salmos", "Salmos", 150},
	{20, "PRO", "Prov", "proverbios", "Proverbios", 31},
	{21, "ECC", "Eccl", "eclesiastes", "Eclesiastés", 12},
	{22, "SNG", "Song", "cantares", "Cantares", 8},
	{23, "ISA", "Isa", "isaías", "Isaías", 66},
	{24, "JER", "Jer", "jeremias", "Jeremías", 52},
	{25, "LAM", "Lam", "lamentaciones", "Lamentaciones", 5},
	{26, "EZK", "Ezek", "ezequiel", "Ezequiel", 48},
	{27, "DAN", "Dan", "daniel", "Daniel", 12},
	{28, "HOS", "Hos", "oseas", "Oseas", 14},
	{29, "JOL", "Joel", "joel", "Joel", 3},
	{30, "AMO", "Amos", "amos", "Amós", 9},
	{31, "OBA", "Obad", "abdias", "Abdías", 1},
	{32, "JON", "Jonah", "jonas", "Jonás", 4},
	{33, "MIC", "Mic", "miqueas", "Miqueas", 7},
	{34, "NAM", "Nah", "nahum", "Nahúm", 3},
	{35, "HAB", "Hab", "habacuc", "Habacuc", 3},
	{36, "ZEP", "Zeph", "sofonias", "Sofonías", 3},
	{37, "HAG", "Hag", "hageo", "Hageo", 2},
	{38, "ZEC", "Zech", "zacarias", "Zacarías", 14},
	{39, "MAL", "Mal", "malaquias", "Malaquías", 4},
	{40, "MAT", "Matt", "mateo", "Mateo", 28},
	{41, "MRK", "Mark", "marcos", "Marcos", 16},
	{42, "LUK", "Luke", "lucas", "Lucas", 24},
	{43, "JHN", "John", "juan", "Juan", 21},
	{44, "ACT", "Acts", "hechos", "Hechos", 28},
	{45, "ROM", "Rom", "romanos", "Romanos", 16},
	{46, "1CO", "1Cor", "1-corintios", "1 Corintios", 16},
	{47, "2CO", "2Cor", "2-corintios", "2 Corintios", 13},
	{48, "GAL", "Gal", "galatas", "Gálatas", 6},
	{49, "EPH", "Eph", "efesios", "Efesios", 6},
	{50, "PHP", "Phil", "filipenses", "Filipenses", 4},
	{51, "COL", "Col", "colosenses", "Colosenses", 4},
	{52, "1TH", "1Thess", "1-tesalonicenses", "1 Tesalonicenses", 5},
	{53, "2TH", "2Thess", "2-tesalonicenses", "2 Tesalonicenses", 3},
	{54, "1TI", "1Tim", "1-timoteo", "1 Timoteo", 6},
	{55, "2TI", "2Tim", "2-timoteo", "2 Timoteo", 4},
	{56, "TIT", "Titus", "tito", "Tito", 3},
	{57, "PHM", "Phlm", "filemon", "Filemón", 1},
	{58, "HEB", "Heb", "hebreos", "Hebreos", 13},
	{59, "JAS", "Jas", "santiago", "Santiago", 5},
	{60, "1PE", "1Pet", "1-pedro", "1 Pedro", 5},
	{61, "2PE", "2Pet", "2-pedro", "2 Pedro", 3},
	{62, "1JN", "1John", "1-juan", "1 Juan", 5},
	{63, "2JN", "2John", "2-juan", "2 Juan", 1},
	{64, "3JN", "3John", "3-juan", "3 Juan", 1},
	{65, "JUD", "Jude", "judas", "Judas", 1},
	{66, "REV", "Rev", "apocalipsis", "Apocalipsis", 22},
}

var (
	bySlug   = map[string]Book{}
	byAny    = map[string]Book{}
	byNumber = map[int]Book{}
	byUSFM   = map[string]Book{}
	byOSIS   = map[string]Book{}
)

func init() {
	for _, b := range books {
		bySlug[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Slug)] = b
		byAny[strings.ToLower(b.Name)] = b
		byNumber[b.Number] = b
		byUSFM[b.USFM] = b
		byOSIS[b.OSIS] = b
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

// BookByUSFM finds a book by its USFM code ("JHN"). The match is exact: the
// codes are upper case, so "jhn" is not found.
func BookByUSFM(code string) (Book, bool) {
	b, ok := byUSFM[code]
	return b, ok
}

// BookByOSIS finds a book by its OSIS code ("John"). The match is exact:
// neither "john" nor the USFM code "JHN" is found.
func BookByOSIS(code string) (Book, bool) {
	b, ok := byOSIS[code]
	return b, ok
}

// LookupBook finds a book by canonical name ("1 Corintios") or slug
// ("1-corintios"), case-insensitively. Accents must match.
func LookupBook(s string) (Book, bool) {
	b, ok := byAny[strings.ToLower(s)]
	return b, ok
}
