// Package topics implements slice 1: the embedded topic catalog and the
// verses-by-topic use case (docs/topics/plan.md).
package topics

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strconv"

	"innovasis-bible-api/internal/bible"
)

//go:embed catalog.json
var catalogJSON []byte

// Reference is one passage of a topic: verses From..To of Book Chapter.
type Reference struct {
	Book    bible.Book
	Chapter int
	From    int
	To      int
}

// Label renders "Juan 15:16" or "1 Corintios 11:23-26".
func (r Reference) Label() string {
	s := r.Book.Name + " " + strconv.Itoa(r.Chapter) + ":" + strconv.Itoa(r.From)
	if r.To != r.From {
		s += "-" + strconv.Itoa(r.To)
	}
	return s
}

// Topic is a catalog entry.
type Topic struct {
	ID         string
	Name       string
	References []Reference
}

// Catalog is the immutable, validated list of topics in documented order.
type Catalog struct {
	topics []Topic
	byID   map[string]int
}

type rawReference struct {
	Book    string `json:"book"`
	Chapter int    `json:"chapter"`
	From    int    `json:"from"`
	To      int    `json:"to"`
}

type rawTopic struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	References []rawReference `json:"references"`
}

// LoadCatalog parses and validates the embedded catalog.
func LoadCatalog() (*Catalog, error) { return parseCatalog(catalogJSON) }

func parseCatalog(data []byte) (*Catalog, error) {
	var raw []rawTopic
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("catalog: invalid JSON: %w", err)
	}
	if len(raw) == 0 {
		return nil, fmt.Errorf("catalog: no topics")
	}
	c := &Catalog{byID: make(map[string]int, len(raw))}
	for _, rt := range raw {
		if rt.ID == "" || rt.Name == "" {
			return nil, fmt.Errorf("catalog: topic with empty id or name")
		}
		if _, dup := c.byID[rt.ID]; dup {
			return nil, fmt.Errorf("catalog: duplicate topic %q", rt.ID)
		}
		if n := len(rt.References); n < 2 || n > 4 {
			return nil, fmt.Errorf("catalog: topic %q must have 2-4 references, has %d", rt.ID, n)
		}
		t := Topic{ID: rt.ID, Name: rt.Name}
		for _, rr := range rt.References {
			if !isASCII(rr.Book) {
				return nil, fmt.Errorf("catalog: topic %q: book slug %q must be ASCII", rt.ID, rr.Book)
			}
			book, ok := bible.BookBySlug(rr.Book)
			if !ok || book.Slug != rr.Book {
				return nil, fmt.Errorf("catalog: topic %q: unknown book slug %q", rt.ID, rr.Book)
			}
			if rr.Chapter < 1 || rr.Chapter > book.Chapters {
				return nil, fmt.Errorf("catalog: topic %q: %s has no chapter %d", rt.ID, book.Name, rr.Chapter)
			}
			if rr.From < 1 || rr.From > rr.To {
				return nil, fmt.Errorf("catalog: topic %q: invalid verse range %d-%d", rt.ID, rr.From, rr.To)
			}
			t.References = append(t.References, Reference{Book: book, Chapter: rr.Chapter, From: rr.From, To: rr.To})
		}
		c.byID[t.ID] = len(c.topics)
		c.topics = append(c.topics, t)
	}
	return c, nil
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// All returns the topics in catalog order.
func (c *Catalog) All() []Topic {
	out := make([]Topic, len(c.topics))
	copy(out, c.topics)
	return out
}

// Get returns a topic by id.
func (c *Catalog) Get(id string) (Topic, bool) {
	i, ok := c.byID[id]
	if !ok {
		return Topic{}, false
	}
	return c.topics[i], true
}

// TopicName returns the display name of a topic. Together with HasVerse it
// satisfies favorites.CatalogLookup (structurally: topics never imports
// favorites).
func (c *Catalog) TopicName(id string) (string, bool) {
	t, ok := c.Get(id)
	return t.Name, ok
}

// HasVerse reports whether book chapter:verse lies inside a reference of any
// topic, i.e. whether GET /topics/{id}/verses can return it (F-02, contract
// E17). Books are compared by slug. The catalog is the same for every Bible
// version, so the version plays no part. A linear scan is enough: the catalog
// has about 20 references and is immutable, so this is safe for concurrent use.
func (c *Catalog) HasVerse(book bible.Book, chapter, verse int) bool {
	for _, t := range c.topics {
		for _, r := range t.References {
			if r.Book.Slug == book.Slug && r.Chapter == chapter && r.From <= verse && verse <= r.To {
				return true
			}
		}
	}
	return false
}
