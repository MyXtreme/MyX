package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	//logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	//setting port
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	addr := ":" + port

	//setting database connection
	dbURL, exists := os.LookupEnv("DATABASE_URL")
	if !exists || dbURL == "" {
		dbURL = "postgres://myxtreme:1234@localhost:5432/myx"
	}

	pool, err := pgxpool.New(context.Background(), dbURL) 
	if err != nil {
		slog.Error("db config", "err", err)
		os.Exit(1)
	}
	defer pool.Close()

	//pinging db
	pingCtx, cancelPing := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancelPing()
	if err := pool.Ping(pingCtx); err != nil {
		slog.Error("db unreachable", "err", err)
		os.Exit(1)
	}
	slog.Info("db connected")

	//set router
	mux := newMux(pool)
	//server
	srv := &http.Server{
		Addr:        addr,
		Handler:     mux,
		IdleTimeout: 60 * time.Second,
		ErrorLog:    slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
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

	slog.Info("server stopped")

}


type pinger interface {
	Ping(ctx context.Context) error
}

func newMux(db pinger) *http.ServeMux {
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

	return mux
}

