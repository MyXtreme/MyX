package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/MyXtreme/MyX/services/core/internal/app"
	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/profile"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)
	if err := run(logger); err != nil {
		slog.Error("server", "err", err)
		os.Exit(1)
	}
	slog.Info("server stopped")
}

func run(logger *slog.Logger) error {
	//Ctrl+C locally, SIGTERM from Docker
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	//settings from the environment
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	core, err := app.New(ctx, cfg)
	if err != nil {
		return err
	}
	defer core.Close()

	//background jobs, unless cmd/worker runs them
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

	//set router
	accounts := identity.NewHandler(core.Accounts, core.Limits, cfg.SecureCookies(), cfg.TrustProxy)
	profiles := profile.NewHandler(core.Profiles, accounts.RequireUser)
	runs := typing.NewHandler(core.Typing, core.Limits, accounts.RequireUser)
	races := competition.NewHandler(core.Races, core.Limits, accounts.OptionalUser, cfg.TrustProxy)
	mux := newMux(core.Pool, accounts, profiles, runs, races)
	//server
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpx.Guard(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	failed := make(chan error, 1)
	go func() {
		slog.Info("application started", "addr", srv.Addr)
		failed <- srv.ListenAndServe()
	}()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	stop() // a second Ctrl+C ends the process at once

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown timed out", "err", err)
		return srv.Close()
	}
	return nil
}

type pinger interface {
	Ping(ctx context.Context) error
}

// module is a part of the API that registers its own routes.
type module interface {
	Routes(mux *http.ServeMux)
}

func newMux(db pinger, modules ...module) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		_, _ = fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		err := db.Ping(r.Context())
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintln(w, "db down")
		} else {
			w.WriteHeader(http.StatusOK)
			_, _ = fmt.Fprintln(w, "ready")
		}
	})
	for _, m := range modules {
		m.Routes(mux)
	}

	return mux
}
