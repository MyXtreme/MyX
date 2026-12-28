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

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
	"github.com/MyXtreme/MyX/services/core/internal/platform/httpx"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/profile"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
)

func main() {
	//logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	//settings from the environment
	cfg, err := config.Load(os.Getenv)
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}
	addr := ":" + cfg.Port

	sender, err := newMailSender(cfg.SMTP)
	if err != nil {
		slog.Error("mail config", "err", err)
		os.Exit(1)
	}

	//setting database connection
	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL)
	if err != nil {
		slog.Error("db config", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	//pinging db
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		slog.Error("db unreachable", "err", err)
		os.Exit(1)
	}
	slog.Info("db connected")

	//set router
	accounts := identity.NewService(pool, sender, cfg.AppURL)
	accountsHandler := identity.NewHandler(accounts, cfg.SecureCookies(), cfg.TrustProxy)
	profiles := profile.NewHandler(profile.NewService(pool), accountsHandler.RequireUser)
	runs := typing.NewHandler(typing.NewService(pool), accountsHandler.RequireUser)
	mux := newMux(pool, accountsHandler, profiles, runs)
	//server
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpx.Guard(mux),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	//Ctrl+C locally, SIGTERM from Docker
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		slog.Info("application started", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			slog.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	stop()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("gracefull shutdown with timeout", "err", err)
		if closeErr := srv.Close(); closeErr != nil {
			slog.Error("force close error", "error", closeErr)
		}
	}

	accounts.Wait()

	slog.Info("server stopped")

}

// newMailSender sends through SMTP when it is configured, else to the log.
func newMailSender(smtp *config.SMTP) (mail.Sender, error) {
	if smtp == nil {
		return mail.LogSender{}, nil
	}
	return mail.NewSMTPSender(smtp.Addr, smtp.Username, smtp.Password, smtp.From)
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

