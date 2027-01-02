// Package app builds the server from its modules, once for every binary: the
// API serves them, the worker runs their jobs.
package app

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"

	"github.com/MyXtreme/MyX/services/core/internal/competition"
	"github.com/MyXtreme/MyX/services/core/internal/identity"
	"github.com/MyXtreme/MyX/services/core/internal/leaderboard"
	"github.com/MyXtreme/MyX/services/core/internal/platform/config"
	"github.com/MyXtreme/MyX/services/core/internal/platform/jobs"
	"github.com/MyXtreme/MyX/services/core/internal/platform/mail"
	"github.com/MyXtreme/MyX/services/core/internal/platform/ratelimit"
	"github.com/MyXtreme/MyX/services/core/internal/profile"
	"github.com/MyXtreme/MyX/services/core/internal/typing"
)

const (
	connectTimeout = 5 * time.Second
	// redisTimeout is short: Redis answers in about a millisecond or is down.
	redisTimeout = time.Second

	// redisPrefix keeps our keys apart in a shared Redis.
	redisPrefix = "myx:"
)

// App is the modules and what they share.
type App struct {
	Pool   *pgxpool.Pool
	Redis  *redis.Client
	Limits *ratelimit.Limits

	Accounts *identity.Service
	Profiles *profile.Service
	Boards   *leaderboard.Service
	Races    *competition.Service
	Typing   *typing.Service
}

// New connects and builds the modules. Without Postgres nothing works, so it
// fails; without Redis only leaderboards and live races don't, so it only warns.
func New(ctx context.Context, cfg config.Config) (*App, error) {
	sender, err := newMailSender(cfg.SMTP)
	if err != nil {
		return nil, fmt.Errorf("mail config: %w", err)
	}
	redisOptions, err := redis.ParseURL(cfg.RedisURL)
	if err != nil {
		return nil, fmt.Errorf("REDIS_URL: %w", err)
	}
	redisOptions.DialTimeout = redisTimeout
	redisOptions.DialerRetries = 1 // while Redis is down, requests should not wait for it
	redisOptions.ReadTimeout = redisTimeout
	redisOptions.WriteTimeout = redisTimeout

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("db config: %w", err)
	}
	pingCtx, cancel := context.WithTimeout(ctx, connectTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("db unreachable: %w", err)
	}
	client := redis.NewClient(redisOptions)
	if err := client.Ping(pingCtx).Err(); err != nil {
		slog.WarnContext(ctx, "redis unreachable: no leaderboards or live races, and rate limits count per process", "err", err)
	}
	queue, err := jobs.NewQueue(pool)
	if err != nil {
		pool.Close()
		_ = client.Close()
		return nil, fmt.Errorf("job queue: %w", err)
	}

	a := &App{Pool: pool, Redis: client, Limits: ratelimit.New(client, redisPrefix)}
	a.Accounts = identity.NewService(pool, queue, sender, cfg.AppURL)
	a.Profiles = profile.NewService(pool)
	a.Boards = leaderboard.NewService(pool, queue, client, redisPrefix, a.Accounts)
	a.Races = competition.NewService(pool, client, redisPrefix, cfg.RealtimeURL)
	a.Typing = typing.NewService(pool, queue, a.Boards, a.Races)
	return a, nil
}

// StartWorker runs the modules' jobs until ctx is cancelled. Wait for Stopped
// before Close: the running jobs still finish.
func (a *App) StartWorker(ctx context.Context) (*jobs.Runner, error) {
	runner, err := jobs.NewRunner(a.Pool, a.Accounts, a.Boards, a.Typing)
	if err != nil {
		return nil, err
	}
	if err := runner.Start(ctx); err != nil {
		return nil, err
	}
	slog.InfoContext(ctx, "worker started")
	return runner, nil
}

// Close ends the connections.
func (a *App) Close() {
	a.Pool.Close()
	_ = a.Redis.Close()
}

// newMailSender sends through SMTP when it is configured, else to the log.
func newMailSender(smtp *config.SMTP) (mail.Sender, error) {
	if smtp == nil {
		return mail.LogSender{}, nil
	}
	return mail.NewSMTPSender(smtp.Addr, smtp.Username, smtp.Password, smtp.From)
}
