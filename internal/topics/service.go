package topics

import (
	"context"
	"errors"
	"log/slog"
	"time"

	"golang.org/x/sync/errgroup"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

// VerseProvider fetches a passage; *bibleapi.Client implements it. Failures
// should be *provider.Error so that they are classified (anything else is
// treated as a network failure).
type VerseProvider interface {
	Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)
}

// VerseDTO is one verse in GET /topics/{id}/verses. It has the same shape as
// the body of a "verse" favorite (minus "type").
type VerseDTO struct {
	Book    string        `json:"book"`
	Chapter int           `json:"chapter"`
	Verse   int           `json:"verse"`
	Text    string        `json:"text"`
	Version bible.Version `json:"version"`
}

// Service resolves the verses of a topic.
type Service struct {
	catalog  *Catalog
	provider VerseProvider
	timeout  time.Duration
}

// NewService builds the service; timeout is the total budget per request.
func NewService(catalog *Catalog, provider VerseProvider, timeout time.Duration) *Service {
	return &Service{catalog: catalog, provider: provider, timeout: timeout}
}

// Verses fetches every reference of the topic in parallel within the total
// timeout. All-or-nothing: any failure fails the whole request.
func (s *Service) Verses(ctx context.Context, topicID string, v bible.Version) (Topic, []VerseDTO, error) {
	topic, ok := s.catalog.Get(topicID)
	if !ok {
		return Topic{}, nil, apierr.TopicNotFound(topicID)
	}

	ctx, cancel := context.WithTimeout(ctx, s.timeout)
	defer cancel()

	results := make([][]provider.Verse, len(topic.References))
	g, gctx := errgroup.WithContext(ctx)
	for i, ref := range topic.References {
		g.Go(func() error {
			verses, err := s.provider.Passage(gctx, v, ref.Book, ref.Chapter, ref.From, ref.To)
			if err != nil {
				return err
			}
			results[i] = verses
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return Topic{}, nil, s.mapError(ctx, topicID, v, err)
	}

	out := make([]VerseDTO, 0)
	for i, ref := range topic.References {
		for _, vv := range results[i] {
			out = append(out, VerseDTO{Book: ref.Book.Name, Chapter: ref.Chapter, Verse: vv.Number, Text: vv.Text, Version: v})
		}
	}
	return topic, out, nil
}

func (s *Service) mapError(ctx context.Context, topicID string, v bible.Version, err error) error {
	var perr *provider.Error
	isProviderErr := errors.As(err, &perr)
	if errors.Is(ctx.Err(), context.DeadlineExceeded) || (isProviderErr && perr.Kind == provider.KindTimeout) {
		slog.Warn("provider timeout", "topic", topicID, "version", v, "timeout", s.timeout.String(), "error", err)
		return apierr.ProviderTimeout(s.timeout.String())
	}
	if isProviderErr {
		slog.Warn("provider error", "topic", topicID, "version", v, "ref", perr.Ref, "kind", perr.Kind, "error", err)
		return apierr.ProviderError(string(perr.Kind), perr.UpstreamStatus)
	}
	slog.Warn("provider error", "topic", topicID, "version", v, "error", err)
	return apierr.ProviderError(string(provider.KindNetwork), 0)
}
