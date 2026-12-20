package topics

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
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

type topicRefDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// versesResponse is the body of GET /topics/{id}/verses (contract §2.3).
// Provider names the single provider of every verse, and Attribution is the
// credit that must be shown next to the text: present in every nvi response,
// whoever serves it, and in no rv1960 one (D36). Neither is repeated in each
// verse, so that a verse can still be saved as a favorite as is.
type versesResponse struct {
	Topic       topicRefDTO   `json:"topic"`
	Version     bible.Version `json:"version"`
	Provider    string        `json:"provider"`
	Attribution string        `json:"attribution,omitempty"`
	Verses      []VerseDTO    `json:"verses"`
}

type handler struct {
	catalog *Catalog
	svc     *Service
}

// RegisterRoutes mounts the topics endpoints on rg (expected: /api/v1).
// The verses endpoint is only mounted when svc is non-nil.
func RegisterRoutes(rg *gin.RouterGroup, catalog *Catalog, svc *Service) {
	h := &handler{catalog: catalog, svc: svc}
	rg.GET("/topics", h.list)
	if svc != nil {
		rg.GET("/topics/:topicId/verses", h.verses)
	}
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

// verses validates topicId (404) before version (400); neither calls the provider.
func (h *handler) verses(c *gin.Context) {
	topicID := c.Param("topicId")
	if _, ok := h.catalog.Get(topicID); !ok {
		apierr.Write(c, apierr.TopicNotFound(topicID))
		return
	}

	version := bible.RV1960
	if raw, present := c.GetQuery("version"); present {
		v, ok := bible.ParseVersion(raw)
		if !ok {
			apierr.Write(c, apierr.InvalidVersion(raw, bible.VersionStrings()))
			return
		}
		version = v
	}

	res, err := h.svc.Verses(c.Request.Context(), topicID, version)
	if err != nil {
		apierr.Write(c, err)
		return
	}
	c.JSON(http.StatusOK, versesResponse{
		Topic:       topicRefDTO{ID: res.Topic.ID, Name: res.Topic.Name},
		Version:     version,
		Provider:    res.Provider,
		Attribution: res.Attribution,
		Verses:      res.Verses,
	})
}
