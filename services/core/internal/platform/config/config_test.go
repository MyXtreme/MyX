package config

import (
	"strings"
	"testing"
)

func env(values map[string]string) func(string) string {
	return func(key string) string { return values[key] }
}

func TestLoadDevelopmentDefaults(t *testing.T) {
	cfg, err := Load(env(nil))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Port != "8080" || cfg.RealtimePort != "8081" || cfg.AppOrigin() != "localhost:*" || cfg.SMTP != nil || cfg.SecureCookies() || cfg.TrustProxy || !cfg.RunWorker {
		t.Errorf("unexpected defaults: %+v", cfg)
	}
}

func TestLoadProductionRefusesMissingSettings(t *testing.T) {
	_, err := Load(env(map[string]string{"APP_ENV": "production", "APP_URL": "http://myx.example"}))
	if err == nil {
		t.Fatal("want an error")
	}
	for _, want := range []string{"DATABASE_URL", "REDIS_URL", "SMTP_ADDR", "MAIL_FROM", "APP_URL must be https", "REALTIME_URL"} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention %q: %v", want, err)
		}
	}
}

func TestLoadProduction(t *testing.T) {
	cfg, err := Load(env(map[string]string{
		"APP_ENV": "production", "APP_URL": "https://myx.example/", "DATABASE_URL": "postgres://db",
		"REDIS_URL": "redis://cache", "RUN_WORKER": "false", "REALTIME_URL": "wss://api.myx.example/rt",
		"SMTP_ADDR": "smtp.example:587", "SMTP_USERNAME": "u", "SMTP_PASSWORD": "p", "MAIL_FROM": "a@myx.example",
	}))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.AppOrigin() != "myx.example" || !cfg.SecureCookies() || cfg.AppURL != "https://myx.example" || cfg.SMTP == nil || cfg.RunWorker {
		t.Errorf("unexpected config: %+v", cfg)
	}
}

func TestLoadRejectsARealtimeURLThatBrowsersRefuse(t *testing.T) {
	for url, environment := range map[string]string{
		"ws://api.myx.example/rt":    "production", // from a page served over https
		"https://api.myx.example/rt": "development",
		"localhost:8081":             "development",
	} {
		_, err := Load(env(map[string]string{"APP_ENV": environment, "REALTIME_URL": url}))
		if err == nil || !strings.Contains(err.Error(), "REALTIME_URL: ") {
			t.Errorf("%s in %s: %v", url, environment, err)
		}
	}
}

func TestLoadRejectsUnknownEnvironment(t *testing.T) {
	if _, err := Load(env(map[string]string{"APP_ENV": "prod"})); err == nil {
		t.Error("a mistyped APP_ENV must not fall back to development")
	}
}

func TestLoadRejectsAMistypedRunWorker(t *testing.T) {
	if _, err := Load(env(map[string]string{"RUN_WORKER": "no"})); err == nil {
		t.Error("want an error")
	}
}
