// Command fakeprovider serves placeholder verses with the same API shapes as
// Bible API, bolls.life, YouVersion Platform and API Biblia en español, on one
// port, for local demos and manual tests (never real Bible text). It writes one
// log line per request, with the method, the path and the status (never headers
// or bodies), so that the manual tests can count requests.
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
		Handler:           fakeprovider.LogRequests(fakeprovider.NewHandler(cfg.Options), slog.Default()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	slog.Info("fake provider listening", "addr", cfg.Addr,
		"delay", cfg.Options.Delay.String(), "failStatus", cfg.Options.FailStatus, "empty", cfg.Options.Empty,
		"bollsDelay", cfg.Options.BollsDelay.String(), "bollsFailStatus", cfg.Options.BollsFailStatus,
		"yvDelay", cfg.Options.YVDelay.String(), "yvFailStatus", cfg.Options.YVFailStatus,
		"yvCacheControl", cfg.Options.YVCacheControl,
		"sbDelay", cfg.Options.SBDelay.String(), "sbFailStatus", cfg.Options.SBFailStatus,
		"sbCacheControl", cfg.Options.SBCacheControl, "sbOtherTranslation", cfg.Options.SBOtherTranslation)
	if err := srv.ListenAndServe(); err != nil {
		slog.Error("fake provider stopped", "error", err)
		os.Exit(1)
	}
}
