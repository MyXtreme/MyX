package httpx

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

// shutdownTimeout is how long open requests get to finish.
const shutdownTimeout = 10 * time.Second

// Module is a part of a server that registers its own routes.
type Module interface {
	Routes(mux *http.ServeMux)
}

// Pinger says whether the database answers; the connection pool does.
type Pinger interface {
	Ping(ctx context.Context) error
}

// NewMux builds the routes of a server: its modules', and /healthz and /readyz
// for whoever watches it.
func NewMux(db Pinger, modules ...Module) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = fmt.Fprintln(w, "ok")
	})
	mux.HandleFunc("GET /readyz", func(w http.ResponseWriter, r *http.Request) {
		if err := db.Ping(r.Context()); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			_, _ = fmt.Fprintln(w, "db down")
			return
		}
		_, _ = fmt.Fprintln(w, "ready")
	})
	for _, m := range modules {
		m.Routes(mux)
	}
	return mux
}

// Serve answers requests on the port until ctx ends, then lets those that are
// open finish.
func Serve(ctx context.Context, port string, handler http.Handler) error {
	srv := &http.Server{
		Addr:              ":" + port,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}
	failed := make(chan error, 1)
	go func() {
		slog.InfoContext(ctx, "application started", "addr", srv.Addr)
		failed <- srv.ListenAndServe()
	}()
	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.ErrorContext(ctx, "graceful shutdown timed out", "err", err)
		return srv.Close()
	}
	return nil
}
