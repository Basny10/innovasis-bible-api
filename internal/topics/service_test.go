package topics

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"innovasis-bible-api/internal/apierr"
	"innovasis-bible-api/internal/bible"
	"innovasis-bible-api/internal/provider"
)

func TestMain(m *testing.M) {
	gin.SetMode(gin.TestMode)
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}

type providerFunc func(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error)

func (f providerFunc) Passage(ctx context.Context, v bible.Version, book bible.Book, chapter, from, to int) ([]provider.Verse, error) {
	return f(ctx, v, book, chapter, from, to)
}

func placeholder(v bible.Version, slug string, chapter, from, to int) []provider.Verse {
	var out []provider.Verse
	for n := from; n <= to; n++ {
		out = append(out, provider.Verse{Number: n, Text: fmt.Sprintf("[%s] %s %d:%d", v, slug, chapter, n)})
	}
	return out
}

func mustCatalog(t *testing.T) *Catalog {
	t.Helper()
	c, err := LoadCatalog()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func asAPIErr(t *testing.T, err error) *apierr.Error {
	t.Helper()
	var e *apierr.Error
	if !errors.As(err, &e) {
		t.Fatalf("expected *apierr.Error, got %T %v", err, err)
	}
	return e
}

// U-SVC-1: references answered in reverse order with delays still come back in catalog order.
func TestVersesOrderAndFlatten(t *testing.T) {
	t.Parallel()
	c := mustCatalog(t)
	topic, _ := c.Get("holy-supper")
	delays := map[string]time.Duration{}
	for i, r := range topic.References {
		delays[fmt.Sprintf("%s/%d", r.Book.Slug, r.Chapter)] = time.Duration(len(topic.References)-i) * 15 * time.Millisecond
	}
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		// later references answer first
		time.Sleep(delays[fmt.Sprintf("%s/%d", book.Slug, ch)])
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	svc := NewService(c, p, time.Second)
	got, verses, err := svc.Verses(context.Background(), "holy-supper", bible.NVI)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != "holy-supper" || len(verses) != 11 {
		t.Fatalf("topic %s, %d verses", got.ID, len(verses))
	}
	want := []struct {
		book       string
		ch, verse  int
		textPrefix string
	}{
		{"1 Corintios", 11, 23, "[nvi] 1-corintios 11:23"},
		{"1 Corintios", 11, 24, ""}, {"1 Corintios", 11, 25, ""}, {"1 Corintios", 11, 26, ""},
		{"Lucas", 22, 19, ""}, {"Lucas", 22, 20, ""},
		{"Mateo", 26, 26, ""}, {"Mateo", 26, 27, ""}, {"Mateo", 26, 28, ""},
		{"1 Corintios", 10, 16, ""}, {"1 Corintios", 10, 17, "[nvi] 1-corintios 10:17"},
	}
	for i, w := range want {
		v := verses[i]
		if v.Book != w.book || v.Chapter != w.ch || v.Verse != w.verse || v.Version != bible.NVI {
			t.Errorf("verse %d = %+v, want %s %d:%d", i, v, w.book, w.ch, w.verse)
		}
		if w.textPrefix != "" && v.Text != w.textPrefix {
			t.Errorf("verse %d text = %q", i, v.Text)
		}
	}
}

// U-SVC-2: one failing reference fails the whole request, no partial list.
func TestVersesAllOrNothing(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		if book.Slug == "lucas" {
			return nil, &provider.Error{Kind: provider.KindUpstreamStatus, UpstreamStatus: 500, Ref: book.Slug}
		}
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	svc := NewService(mustCatalog(t), p, time.Second)
	_, verses, err := svc.Verses(context.Background(), "holy-supper", bible.RV1960)
	if verses != nil {
		t.Errorf("expected no verses, got %d", len(verses))
	}
	e := asAPIErr(t, err)
	if e.Status != 502 || e.Code != apierr.CodeProviderError || e.Details["reason"] != "upstream_status" || e.Details["upstreamStatus"] != 500 {
		t.Errorf("unexpected error %+v", e)
	}
}

func TestVersesErrorKinds(t *testing.T) {
	t.Parallel()
	for _, kind := range []provider.Kind{provider.KindInvalidPayload, provider.KindNetwork} {
		p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
			return nil, &provider.Error{Kind: kind}
		})
		_, _, err := NewService(mustCatalog(t), p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
		e := asAPIErr(t, err)
		if e.Status != 502 || e.Details["reason"] != string(kind) {
			t.Errorf("%s: %+v", kind, e)
		}
		if _, ok := e.Details["upstreamStatus"]; ok {
			t.Errorf("%s: upstreamStatus must be omitted", kind)
		}
	}
	p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, &provider.Error{Kind: provider.KindTimeout}
	})
	_, _, err := NewService(mustCatalog(t), p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 504 || e.Details["timeout"] != "1s" {
		t.Errorf("timeout kind: %+v", e)
	}
}

// U-SVC-3: references are fetched concurrently.
func TestVersesConcurrent(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		time.Sleep(100 * time.Millisecond)
		return placeholder(v, book.Slug, ch, from, to), nil
	})
	start := time.Now()
	_, verses, err := NewService(mustCatalog(t), p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if err != nil || len(verses) != 5 {
		t.Fatalf("%v, %d verses", err, len(verses))
	}
	if el := time.Since(start); el > 300*time.Millisecond {
		t.Errorf("4 refs x 100ms took %v: not parallel", el)
	}
}

// U-SVC-4: the first failure cancels the remaining calls.
func TestVersesFirstFailureCancels(t *testing.T) {
	t.Parallel()
	var cancelled atomic.Int32
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		if book.Slug == "genesis" {
			return nil, &provider.Error{Kind: provider.KindNetwork}
		}
		select {
		case <-ctx.Done():
			cancelled.Add(1)
			return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
		case <-time.After(2 * time.Second):
			return placeholder(v, book.Slug, ch, from, to), nil
		}
	})
	start := time.Now()
	_, _, err := NewService(mustCatalog(t), p, 5*time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "network" {
		t.Errorf("unexpected error %+v", e)
	}
	if el := time.Since(start); el > time.Second {
		t.Errorf("siblings not cancelled, took %v", el)
	}
	// soul has 4 refs; genesis 2:7 fails immediately, the other three must observe cancellation
	if cancelled.Load() == 0 {
		t.Error("no sibling observed cancellation")
	}
}

// U-SVC-5: a provider that blocks until ctx.Done() yields 504 with details.timeout.
func TestVersesTimeout(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(ctx context.Context, v bible.Version, book bible.Book, ch, from, to int) ([]provider.Verse, error) {
		<-ctx.Done()
		// a provider that misclassifies the deadline must still produce a 504
		return nil, &provider.Error{Kind: provider.KindNetwork, Err: ctx.Err()}
	})
	start := time.Now()
	_, _, err := NewService(mustCatalog(t), p, 50*time.Millisecond).Verses(context.Background(), "baptism", bible.NVI)
	e := asAPIErr(t, err)
	if e.Status != 504 || e.Code != apierr.CodeProviderTimeout || e.Details["timeout"] != "50ms" {
		t.Errorf("unexpected error %+v", e)
	}
	if el := time.Since(start); el > 500*time.Millisecond {
		t.Errorf("took %v", el)
	}
}

func TestVersesUnknownTopic(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
		calls.Add(1)
		return nil, nil
	})
	_, _, err := NewService(mustCatalog(t), p, time.Second).Verses(context.Background(), "love", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 404 || e.Code != apierr.CodeTopicNotFound {
		t.Errorf("unexpected %+v", e)
	}
	if calls.Load() != 0 {
		t.Error("provider must not be called")
	}
}

func TestVersesNonProviderErrorIsNetwork(t *testing.T) {
	t.Parallel()
	p := providerFunc(func(context.Context, bible.Version, bible.Book, int, int, int) ([]provider.Verse, error) {
		return nil, errors.New("boom")
	})
	_, _, err := NewService(mustCatalog(t), p, time.Second).Verses(context.Background(), "soul", bible.RV1960)
	if e := asAPIErr(t, err); e.Status != 502 || e.Details["reason"] != "network" {
		t.Errorf("unexpected %+v", e)
	}
}
