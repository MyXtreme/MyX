// Command realtime serves the live races: a WebSocket for every player, and the
// rooms, which live in this process only. Without it there are no live races;
// everything else works.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/MyXtreme/MyX/services/core/internal/app"
	"github.com/MyXtreme/MyX/services/core/internal/competition/live"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("realtime", "err", err)
		os.Exit(1)
	}
	slog.Info("realtime stopped")
}

func run() error {
	// Ctrl+C locally, SIGTERM from Docker. A second one ends the process at once.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	core, err := app.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer core.Close()

	hub := live.NewHub(ctx, core.Races, core.Typing, core.Accounts)
	defer func() {
		stop() // also when the server failed
		hub.Wait()
	}()
	return httpx.Serve(ctx, cfg.RealtimePort, httpx.NewMux(core.Pool,
		live.NewHandler(hub, core.Limits, cfg.AppOrigin(), cfg.TrustProxy),
	))
}
