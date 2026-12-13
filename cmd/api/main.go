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

	// Bible API first; bolls.life (rv1960 only) when FALLBACK_ENABLED.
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
		slog.Info("api listening", "addr", srv.Addr, "bibleApiBaseUrl", cfg.BibleAPIBaseURL,
			"bibleApiTimeout", cfg.BibleAPITimeout.String(), "fallbackEnabled", cfg.FallbackEnabled,
			"fallbackBaseUrl", cfg.FallbackBaseURL, "fallbackTimeout", cfg.FallbackTimeout.String(),
			"fallbackCacheTtl", cfg.FallbackCacheTTL.String(),
			"favoritesFile", cfg.FavoritesFile)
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
