// Command fakeprovider serves placeholder verses with the same API shapes as
// Bible API and bolls.life, on one port, for local demos and manual tests
// (never real Bible text).
package main

import (
	"log/slog"
	"net/http"
	"os"
	"time"

	"innovasis-bible-api/internal/fakeprovider"
)

func main() {
	cfg, err := fakeprovider.ConfigFromEnv(os.Getenv)
	if err != nil {
		slog.Error("fake provider config", "error", err)
		os.Exit(1)
	}
	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           fakeprovider.NewHandler(cfg.Options),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("fake provider listening", "addr", cfg.Addr,
		"delay", cfg.Options.Delay.String(), "failStatus", cfg.Options.FailStatus, "empty", cfg.Options.Empty,
		"bollsDelay", cfg.Options.BollsDelay.String(), "bollsFailStatus", cfg.Options.BollsFailStatus)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("fake provider stopped", "error", err)
		os.Exit(1)
	}
}
