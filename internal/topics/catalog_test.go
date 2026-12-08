package topics

import (
	"strings"
	"testing"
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
