// Command api serves the HTTP API. Unless RUN_WORKER=false it runs the
// background jobs too.
package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/MyXtreme/MyX/services/core/internal/app"
	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/profile"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
)

func main() {
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, nil)))
	if err := run(); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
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

	if cfg.RunWorker {
		worker, err := core.StartWorker(ctx)
		if err != nil {
			return err
		}
		defer func() {
			stop() // also when the server failed
			<-worker.Stopped()
		}()
	}

	accounts := identity.NewHandler(core.Accounts, core.Limits, cfg.SecureCookies(), cfg.TrustProxy)
	return httpx.Serve(ctx, cfg.Port, httpx.Guard(httpx.NewMux(core.Pool,
		accounts,
		profile.NewHandler(core.Profiles, accounts.RequireUser),
		typing.NewHandler(core.Typing, core.Limits, accounts.RequireUser),
		competition.NewHandler(core.Races, core.Limits, accounts.OptionalUser, cfg.TrustProxy),
	)))
}
