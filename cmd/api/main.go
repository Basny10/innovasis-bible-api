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

	// Bible API first; then, with FALLBACK_ENABLED, bolls.life for rv1960, and for
	// nvi YouVersion (only with the operator's key) and API Biblia en español.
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

// startupAttrs are the attributes of the "api listening" log line. They say
// whether each fallback of nvi is active and, for YouVersion, why not
// (docs/topics/plan.md §12.4.6 and §14.4.6), but never include the key nor
// anything derived from it, not even its length (D27).
func startupAttrs(cfg config.Config, addr string) []any {
	onOff := func(active bool) string {
		if active {
			return "on"
		}
		return "off"
	}
	attrs := []any{"addr", addr, "bibleApiBaseUrl", cfg.BibleAPIBaseURL,
		"bibleApiTimeout", cfg.BibleAPITimeout.String(), "fallbackEnabled", cfg.FallbackEnabled,
		"fallbackBaseUrl", cfg.FallbackBaseURL, "fallbackTimeout", cfg.FallbackTimeout.String(),
		"fallbackCacheTtl", cfg.FallbackCacheTTL.String(), "youversion", onOff(cfg.YouVersionActive())}
	if reason := cfg.YouVersionOffReason(); reason != "" {
		attrs = append(attrs, "youversionOff", reason)
	}
	return append(attrs, "youversionBaseUrl", cfg.YouVersionBaseURL, "youversionBibleId", cfg.YouVersionBibleID,
		"youversionTimeout", cfg.YouVersionTimeout.String(), "spanishBible", onOff(cfg.SpanishBibleActive()),
		"spanishBibleBaseUrl", cfg.SpanishBibleBaseURL, "spanishBibleTimeout", cfg.SpanishBibleTimeout.String(),
		"favoritesFile", cfg.FavoritesFile)
}
