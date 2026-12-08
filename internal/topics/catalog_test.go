package topics

import (
	"fmt"
	"strings"
	"testing"

	"innovasis-bible-api/internal/bible"
)

// U-CAT-1
func TestLoadCatalogTopics(t *testing.T) {
	t.Parallel()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	want := []struct{ id, name string }{
		{"soul", "Alma"},
		{"election", "Elección"},
		{"baptism", "Bautismo"},
		{"holy-supper", "Santa Cena"},
		{"clothing", "Vestimenta"},
	}
	all := c.All()
	if len(all) != len(want) {
		t.Fatalf("got %d topics", len(all))
	}
	for i, w := range want {
		if all[i].ID != w.id || all[i].Name != w.name {
			t.Errorf("topic %d = %s/%s, want %s/%s", i, all[i].ID, all[i].Name, w.id, w.name)
		}
		if name, ok := c.TopicName(w.id); !ok || name != w.name {
			t.Errorf("TopicName(%s) = %q, %v", w.id, name, ok)
		}
	}
	if _, ok := c.Get("love"); ok {
		t.Error("unexpected topic love")
	}
}

// U-CAT-2
func TestCatalogInvariants(t *testing.T) {
	t.Parallel()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	totals := map[string]int{"soul": 5, "election": 6, "baptism": 5, "holy-supper": 11, "clothing": 6}
	for _, tp := range c.All() {
		if n := len(tp.References); n < 2 || n > 4 {
			t.Errorf("%s has %d references", tp.ID, n)
		}
		total := 0
		for _, r := range tp.References {
			if r.Chapter < 1 || r.Chapter > r.Book.Chapters || r.From < 1 || r.From > r.To {
				t.Errorf("%s: invalid reference %+v", tp.ID, r)
			}
			if !isASCII(r.Book.Slug) {
				t.Errorf("%s: non-ASCII slug %q", tp.ID, r.Book.Slug)
			}
			total += r.To - r.From + 1
		}
		if total != totals[tp.ID] {
			t.Errorf("%s: %d verses, want %d", tp.ID, total, totals[tp.ID])
		}
	}
}

func TestParseCatalogRejectsInvalid(t *testing.T) {
	t.Parallel()
	ref := `{"book":"juan","chapter":3,"from":16,"to":16}`
	cases := map[string]string{
		"bad json":       `[`,
		"empty":          `[]`,
		"one ref":        `[{"id":"a","name":"A","references":[` + ref + `]}]`,
		"five refs":      `[{"id":"a","name":"A","references":[` + strings.Repeat(ref+",", 4) + ref + `]}]`,
		"unknown book":   `[{"id":"a","name":"A","references":[` + ref + `,{"book":"xyz","chapter":1,"from":1,"to":1}]}]`,
		"non ascii slug": `[{"id":"a","name":"A","references":[` + ref + `,{"book":"isaías","chapter":1,"from":1,"to":1}]}]`,
		"chapter range":  `[{"id":"a","name":"A","references":[` + ref + `,{"book":"juan","chapter":22,"from":1,"to":1}]}]`,
		"from > to":      `[{"id":"a","name":"A","references":[` + ref + `,{"book":"juan","chapter":3,"from":5,"to":4}]}]`,
		"from zero":      `[{"id":"a","name":"A","references":[` + ref + `,{"book":"juan","chapter":3,"from":0,"to":4}]}]`,
		"duplicate id":   `[{"id":"a","name":"A","references":[` + ref + `,` + ref + `]},{"id":"a","name":"B","references":[` + ref + `,` + ref + `]}]`,
		"empty name":     `[{"id":"a","name":"","references":[` + ref + `,` + ref + `]}]`,
	}
	for name, data := range cases {
		if _, err := parseCatalog([]byte(data)); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

// U-CAT-3
func TestReferenceLabel(t *testing.T) {
	t.Parallel()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	election, _ := c.Get("election")
	if got := election.References[2].Label(); got != "Juan 15:16" {
		t.Errorf("label = %q", got)
	}
	supper, _ := c.Get("holy-supper")
	if got := supper.References[0].Label(); got != "1 Corintios 11:23-26" {
		t.Errorf("label = %q", got)
	}
}

// U-CAT-4 (F-02): HasVerse is true exactly for the verses inside a catalog
// reference, which are the verses GET /topics/{id}/verses can return.
func TestCatalogHasVerse(t *testing.T) {
	t.Parallel()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	book := func(slug string) bible.Book {
		b, ok := bible.BookBySlug(slug)
		if !ok {
			t.Fatalf("unknown slug %s", slug)
		}
		return b
	}
	cases := []struct {
		slug           string
		chapter, verse int
		want           bool
	}{
		{"1-corintios", 11, 23, true}, // first verse of 11:23-26
		{"1-corintios", 11, 25, true}, // middle
		{"1-corintios", 11, 26, true}, // last
		{"juan", 15, 16, true},        // single-verse reference
		{"salmos", 42, 2, true},
		{"1-corintios", 11, 22, false}, // just before the range
		{"1-corintios", 11, 27, false}, // just after the range
		{"1-corintios", 12, 23, false}, // same verse, other chapter
		{"juan", 3, 16, false},
		{"salmos", 150, 176, false},
		{"isaías", 53, 5, false}, // book not in the catalog
	}
	for _, tc := range cases {
		if got := c.HasVerse(book(tc.slug), tc.chapter, tc.verse); got != tc.want {
			t.Errorf("HasVerse(%s %d:%d) = %v, want %v", tc.slug, tc.chapter, tc.verse, got, tc.want)
		}
	}

	// Over every book, chapter and verse 1..176, exactly the 33 catalog tuples
	// are accepted, and each of them belongs to some reference.
	inRefs := map[string]bool{}
	for _, tp := range c.All() {
		for _, r := range tp.References {
			for v := r.From; v <= r.To; v++ {
				inRefs[fmt.Sprintf("%s:%d:%d", r.Book.Slug, r.Chapter, v)] = true
			}
		}
	}
	accepted := 0
	for _, b := range bible.Books() {
		for ch := 1; ch <= b.Chapters; ch++ {
			for v := 1; v <= 176; v++ {
				if c.HasVerse(b, ch, v) {
					accepted++
					if !inRefs[fmt.Sprintf("%s:%d:%d", b.Slug, ch, v)] {
						t.Errorf("HasVerse accepts %s %d:%d, which is in no reference", b.Name, ch, v)
					}
				}
			}
		}
	}
	if accepted != 33 || len(inRefs) != 33 {
		t.Errorf("accepted %d tuples, references cover %d; want 33", accepted, len(inRefs))
	}
}
