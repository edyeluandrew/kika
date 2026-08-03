package main

import (
	"log/slog"
	"os"

	"github.com/kika-app/kika/services/api/internal/config"
	"github.com/kika-app/kika/services/api/internal/observability"
)

// Phase 1 ships a worker entrypoint stub so the process layout is ready
// for provider ingestion schedules in later phases.
func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger := observability.NewLogger(cfg.LogLevel)
	logger.Info("kika_worker_bootstrap",
		"env", cfg.AppEnv,
		"status", "phase1_stub",
		"message", "Ingestion schedules will be enabled in Phase 4+",
	)

	slog.SetDefault(logger)
	os.Exit(0)
}
