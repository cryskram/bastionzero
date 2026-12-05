package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/cryskram/bastionzero/internal/checker"
	"github.com/cryskram/bastionzero/internal/config"
	"github.com/cryskram/bastionzero/internal/store"
	"github.com/cryskram/bastionzero/internal/web"
)

var version = "dev" // overwritten at build time with -ldflags "-X main.version=..."

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load(env("OPSBEACON_CONFIG_FILE", "./configs/monitors.yaml"))
	if err != nil {
		return err
	}
	db, err := store.Open(env("OPSBEACON_DB_PATH", "./data/opsbeacon.db"))
	if err != nil {
		return err
	}
	defer db.Close()

	app, err := web.New(cfg.Monitors, db, logger, version)
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	checker.New(cfg.Monitors, db, logger).Run(ctx)

	addr := env("OPSBEACON_LISTEN_ADDR", "127.0.0.1:8080")
	srv := &http.Server{Addr: addr, Handler: app.Handler(), ReadHeaderTimeout: 5 * time.Second}
	errc := make(chan error, 1)
	go func() {
		logger.Info("listening", "addr", addr, "version", version)
		errc <- srv.ListenAndServe()
	}()

	select {
	case <-ctx.Done(): // SIGTERM from systemd, Docker or Kubernetes
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdownCtx)
	case err := <-errc:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return err
	}
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
