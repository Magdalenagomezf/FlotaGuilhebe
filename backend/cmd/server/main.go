// Command server starts the Guilhebe fleet API and serves the embedded frontend.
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

	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/config"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/database"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/internal/servidor"
	"github.com/Magdalenagomezf/FlotaGuilhebe/backend/web"
)

func main() {
	if err := run(); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}

func run() error {
	cfg := config.Load()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Apply pending migrations on startup so a fresh container only needs DATABASE_URL.
	if err := database.Migrate(ctx, cfg.DatabaseURL); err != nil {
		return err
	}
	// For now the pool only proves the database answers before we start listening;
	// the domain handlers will receive it as they are added (Sprint 1 onwards).
	pool, err := database.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	srv := &http.Server{
		Addr:              cfg.Addr,
		Handler:           servidor.NewRouter(web.Files()),
		ReadHeaderTimeout: 10 * time.Second,
	}

	errc := make(chan error, 1)
	go func() {
		slog.Info("server listening", "addr", cfg.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errc <- err
		}
		close(errc)
	}()

	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}

	slog.Info("shutting down")
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
