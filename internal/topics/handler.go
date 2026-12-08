package topics

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type referenceDTO struct {
	Book       string `json:"book"`
	Chapter    int    `json:"chapter"`
	VerseStart int    `json:"verseStart"`
	VerseEnd   int    `json:"verseEnd"`
	Label      string `json:"label"`
}

type topicDTO struct {
	ID         string         `json:"id"`
	Name       string         `json:"name"`
	References []referenceDTO `json:"references"`
}

type handler struct {
	catalog *Catalog
}

// RegisterRoutes mounts the topics endpoints on rg (expected: /api/v1).
func RegisterRoutes(rg *gin.RouterGroup, catalog *Catalog) {
	h := &handler{catalog: catalog}
	rg.GET("/topics", h.list)
}

func (h *handler) list(c *gin.Context) {
	all := h.catalog.All()
	out := make([]topicDTO, 0, len(all))
	for _, t := range all {
		dto := topicDTO{ID: t.ID, Name: t.Name, References: make([]referenceDTO, 0, len(t.References))}
		for _, r := range t.References {
			dto.References = append(dto.References, referenceDTO{
				Book: r.Book.Name, Chapter: r.Chapter, VerseStart: r.From, VerseEnd: r.To, Label: r.Label(),
			})
		}
		out = append(out, dto)
	}
	c.JSON(http.StatusOK, gin.H{"topics": out})
}
