// Package config reads the server's settings from the environment.
package config

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
)

// Config is everything cmd/api and cmd/worker need to start.
type Config struct {
	Port        string
	DatabaseURL string
	RedisURL    string
	// RunWorker makes cmd/api run the background jobs too, so a small
	// deployment needs no second process. cmd/worker ignores it.
	RunWorker bool
	// AppURL is where the client lives; links in emails point to it.
	AppURL string
	// RealtimeURL is where the client opens its WebSocket for a live race.
	RealtimeURL string
	// TrustProxy reads the client's address from X-Forwarded-For. Only safe
	// when every request comes through our own proxy.
	TrustProxy bool
	// SMTP is nil when emails go to the log (development only).
	SMTP *SMTP
}

// SMTP is the transactional email provider.
type SMTP struct {
	Addr, Username, Password, From string
}

// SecureCookies says whether the client is served over HTTPS.
func (c Config) SecureCookies() bool { return strings.HasPrefix(c.AppURL, "https://") }

// Load reads the config through getenv (os.Getenv). Development has a default
// for everything; production refuses to start on a missing or unsafe setting.
func Load(getenv func(string) string) (Config, error) {
	production := false
	switch env := getenv("APP_ENV"); env {
	case "", "development":
	case "production":
		production = true
	default:
		return Config{}, fmt.Errorf("APP_ENV: unknown value %q", env)
	}

	var problems []error
	get := func(key, fallback string) string {
		if value := getenv(key); value != "" {
			return value
		}
		if production {
			problems = append(problems, fmt.Errorf("%s is required in production", key))
		}
		return fallback
	}

	cfg := Config{
		Port:        getenv("PORT"),
		DatabaseURL: get("DATABASE_URL", "postgres://myxtreme:1234@localhost:5432/myx"),
		RedisURL:    get("REDIS_URL", "redis://localhost:6379"),
		RunWorker:   getenv("RUN_WORKER") != "false",
		AppURL:      strings.TrimRight(get("APP_URL", "http://localhost:5173"), "/"),
		RealtimeURL: get("REALTIME_URL", "ws://localhost:8081/rt"),
		TrustProxy:  getenv("TRUST_PROXY") == "true",
	}
	if cfg.Port == "" {
		cfg.Port = "8080"
	}
	// On by default: without any worker, emails would silently stay unsent.
	if value := getenv("RUN_WORKER"); value != "" && value != "true" && value != "false" {
		problems = append(problems, fmt.Errorf("RUN_WORKER: %q is neither true nor false", value))
	}
	if u, err := url.Parse(cfg.AppURL); err != nil || u.Host == "" {
		problems = append(problems, fmt.Errorf("APP_URL: %q is not an absolute URL", cfg.AppURL))
	} else if production && u.Scheme != "https" {
		problems = append(problems, errors.New("APP_URL must be https in production"))
	}
	// A page served over https can't open a ws address.
	if u, err := url.Parse(cfg.RealtimeURL); err != nil || u.Host == "" || (u.Scheme != "wss" && (production || u.Scheme != "ws")) {
		problems = append(problems, fmt.Errorf("REALTIME_URL: %q is not a WebSocket URL, which in production has to be wss", cfg.RealtimeURL))
	}
	if production || getenv("SMTP_ADDR") != "" {
		cfg.SMTP = &SMTP{
			Addr:     get("SMTP_ADDR", ""),
			Username: get("SMTP_USERNAME", ""),
			Password: get("SMTP_PASSWORD", ""),
			From:     get("MAIL_FROM", "MyX <no-reply@localhost>"),
		}
	}
	return cfg, errors.Join(problems...)
}
