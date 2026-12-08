package favorites

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
)

// CatalogLookup is the view of the topic catalog that favorites needs. It is
// declared here, in the consumer: *topics.Catalog satisfies it structurally,
// so favorites never imports topics (docs/favorites/plan.md §8).
type CatalogLookup interface {
	// TopicName reports whether a topic exists, and its name (E6).
	TopicName(id string) (string, bool)
	// HasVerse reports whether book chapter:verse lies inside a reference of
	// any topic, i.e. whether the API can return it (F-02, E17).
	HasVerse(book bible.Book, chapter, verse int) bool
}

const (
	msgSaveFailed   = "No se pudo guardar el favorito; los favoritos anteriores se conservan."
	msgDeleteFailed = "No se pudo eliminar el favorito; los favoritos anteriores se conservan."
)

type handler struct {
	repo *Repository
	cat  CatalogLookup
}

// RegisterRoutes mounts the favorites endpoints on rg (expected: /api/v1).
// cat must not be nil.
func RegisterRoutes(rg *gin.RouterGroup, repo *Repository, cat CatalogLookup) {
	h := &handler{repo: repo, cat: cat}
	rg.GET("/favorites", h.list)
	rg.POST("/favorites", h.create)
	rg.DELETE("/favorites/:id", h.delete)
}

func (h *handler) list(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"favorites": h.repo.List()})
}

func (h *handler) create(c *gin.Context) {
	in, err := DecodeCreateRequest(c.Writer, c.Request, h.cat)
	if err != nil {
		apierr.Write(c, err)
		return
	}
	if in.Type == TypeTopic {
		name, ok := h.cat.TopicName(in.TopicID)
		if !ok {
			apierr.Write(c, apierr.TopicNotFound(in.TopicID))
			return
		}
		in.Name = name
	}

	fav, created, err := h.repo.Add(in)
	if err != nil {
		h.storageFailure(c, err, msgSaveFailed)
		return
	}
	status := http.StatusOK
	if created {
		status = http.StatusCreated
	}
	c.JSON(status, fav)
}

func (h *handler) delete(c *gin.Context) {
	id := c.Param("id")
	err := h.repo.Delete(id)
	switch {
	case err == nil:
		c.Status(http.StatusNoContent)
	case errors.Is(err, ErrNotFound):
		apierr.Write(c, apierr.FavoriteNotFound(id))
	default:
		h.storageFailure(c, err, msgDeleteFailed)
	}
}

func (h *handler) storageFailure(c *gin.Context, err error, msg string) {
	var se *StorageError
	if !errors.As(err, &se) {
		apierr.Write(c, err)
		return
	}
	slog.Error("favorites storage write failed", "method", c.Request.Method, "path", c.Request.URL.Path, "error", err)
	apierr.Write(c, apierr.StorageWriteFailed(msg))
}
