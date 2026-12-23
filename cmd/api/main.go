// Command api runs the Bible topics and favorites REST API.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"innovasis-bible-api/internal/app"
	"innovasis-bible-api/internal/config"
	"innovasis-bible-api/internal/favorites"
	"innovasis-bible-api/internal/topics"
)

func main() {
	if err := run(); err != nil {
		slog.Error("api stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	catalog, err := topics.LoadCatalog()
	if err != nil {
		return err
	}

	// Bible API first; then, with FALLBACK_ENABLED, bolls.life for rv1960 and
	// API Biblia en español for nvi.
	topicsSvc := app.NewTopicsService(catalog, cfg)

	favRepo, err := favorites.NewRepository(favorites.NewFileStore(cfg.FavoritesFile))
	if err != nil {
		return fmt.Errorf("cannot load favorites (the file is left untouched): %w", err)
	}

	router := app.NewRouter(app.Deps{Catalog: catalog, Topics: topicsSvc, Favorites: favRepo})

	srv := &http.Server{
		Addr:              cfg.Addr(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	errCh := make(chan error, 1)
	go func() {
		slog.Info("api listening", startupAttrs(cfg, srv.Addr)...)
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}

// startupAttrs are the attributes of the "api listening" log line: the
// address, the settings of each provider and whether the fallback of nvi is
// active (docs/topics/plan.md §14.4.6 and §16).
func startupAttrs(cfg config.Config, addr string) []any {
	onOff := func(active bool) string {
		if active {
			return "on"
		}
		return "off"
	}
	return []any{"addr", addr, "bibleApiBaseUrl", cfg.BibleAPIBaseURL,
		"bibleApiTimeout", cfg.BibleAPITimeout.String(), "fallbackEnabled", cfg.FallbackEnabled,
		"fallbackBaseUrl", cfg.FallbackBaseURL, "fallbackTimeout", cfg.FallbackTimeout.String(),
		"fallbackCacheTtl", cfg.FallbackCacheTTL.String(), "spanishBible", onOff(cfg.SpanishBibleActive()),
		"spanishBibleBaseUrl", cfg.SpanishBibleBaseURL, "spanishBibleTimeout", cfg.SpanishBibleTimeout.String(),
		"favoritesFile", cfg.FavoritesFile}
}
