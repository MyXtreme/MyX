// Command worker runs the background jobs, and nothing else. Use it once the
// API should no longer run them itself (RUN_WORKER=false there).
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/MyXtreme/MyX/services/core/internal/app"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("worker", "err", err)
		os.Exit(1)
	}
	slog.Info("worker stopped")
}

func run() error {
	// Ctrl+C locally, SIGTERM from Docker
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	core, err := app.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer core.Close()
	worker, err := core.StartWorker(ctx)
	if err != nil {
		return err
	}
	<-worker.Stopped()
	return nil
}
