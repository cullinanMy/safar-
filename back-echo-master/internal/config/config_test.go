package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadOverridesWithEnv(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://override")
	t.Setenv("AUTH_SIGNING_KEY", "override-key")
	t.Setenv("HTTP_PORT", "9090")
	t.Setenv("HTTP_RATE_LIMIT_AUTH_LOGIN_ENABLED", "true")
	t.Setenv("HTTP_RATE_LIMIT_AUTH_LOGIN_REQUESTS", "3")
	t.Setenv("HTTP_RATE_LIMIT_AUTH_LOGIN_WINDOW_SEC", "30")
	t.Setenv("ENV_FILE", "")

	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")
	content := []byte(`
app:
  name: sample
http:
  rate_limit:
    auth_login:
      enabled: false
      requests: 5
      window_sec: 60
database:
  dsn: postgres://initial
auth:
  signing_key: initial-key
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Database.DSN != "postgres://override" {
		t.Fatalf("expected env dsn override, got %s", cfg.Database.DSN)
	}

	if cfg.Auth.SigningKey != "override-key" {
		t.Fatalf("expected env signing key override, got %s", cfg.Auth.SigningKey)
	}

	if cfg.HTTP.Port != 9090 {
		t.Fatalf("expected env port override, got %d", cfg.HTTP.Port)
	}

	if !cfg.HTTP.RateLimit.AuthLogin.Enabled {
		t.Fatal("expected auth login rate limit enabled from env override")
	}
	if cfg.HTTP.RateLimit.AuthLogin.Requests != 3 {
		t.Fatalf("expected auth login requests override, got %d", cfg.HTTP.RateLimit.AuthLogin.Requests)
	}
	if cfg.HTTP.RateLimit.AuthLogin.WindowSec != 30 {
		t.Fatalf("expected auth login window override, got %d", cfg.HTTP.RateLimit.AuthLogin.WindowSec)
	}
}

func TestLoadReadsDotEnvFile(t *testing.T) {
	prevDSN, hadDSN := os.LookupEnv("DATABASE_DSN")
	prevKey, hadKey := os.LookupEnv("AUTH_SIGNING_KEY")
	_ = os.Unsetenv("DATABASE_DSN")
	_ = os.Unsetenv("AUTH_SIGNING_KEY")
	t.Cleanup(func() {
		if hadDSN {
			_ = os.Setenv("DATABASE_DSN", prevDSN)
		}
		if hadKey {
			_ = os.Setenv("AUTH_SIGNING_KEY", prevKey)
		}
	})

	dir := t.TempDir()
	envPath := filepath.Join(dir, ".env")
	cfgPath := filepath.Join(dir, "config.yml")

	if err := os.WriteFile(envPath, []byte("DATABASE_DSN=postgres://from-dotenv\nAUTH_SIGNING_KEY=dotenv-key\n"), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}
	if err := os.WriteFile(cfgPath, []byte("app:\n  name: sample\n"), 0o600); err != nil {
		t.Fatalf("write config file: %v", err)
	}

	t.Setenv("ENV_FILE", envPath)

	cfg, err := Load(cfgPath)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.Database.DSN != "postgres://from-dotenv" {
		t.Fatalf("expected dotenv dsn, got %s", cfg.Database.DSN)
	}
	if cfg.Auth.SigningKey != "dotenv-key" {
		t.Fatalf("expected dotenv signing key, got %s", cfg.Auth.SigningKey)
	}
}

func TestLoadReadsRateLimitConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yml")

	content := []byte(`
app:
  name: sample
database:
  dsn: postgres://initial
auth:
  signing_key: initial-key
http:
  rate_limit:
    global:
      enabled: true
      requests: 20
      window_sec: 60
    auth_login:
      enabled: true
      requests: 4
      window_sec: 120
    auth_refresh:
      enabled: false
      requests: 8
      window_sec: 45
`)
	if err := os.WriteFile(path, content, 0o600); err != nil {
		t.Fatalf("write config: %v", err)
	}

	t.Setenv("ENV_FILE", "")

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if !cfg.HTTP.RateLimit.Global.Enabled || cfg.HTTP.RateLimit.Global.Requests != 20 || cfg.HTTP.RateLimit.Global.WindowSec != 60 {
		t.Fatalf("unexpected global rate limit config: %+v", cfg.HTTP.RateLimit.Global)
	}
	if !cfg.HTTP.RateLimit.AuthLogin.Enabled || cfg.HTTP.RateLimit.AuthLogin.Requests != 4 || cfg.HTTP.RateLimit.AuthLogin.WindowSec != 120 {
		t.Fatalf("unexpected auth login rate limit config: %+v", cfg.HTTP.RateLimit.AuthLogin)
	}
	if cfg.HTTP.RateLimit.AuthRefresh.Enabled || cfg.HTTP.RateLimit.AuthRefresh.Requests != 8 || cfg.HTTP.RateLimit.AuthRefresh.WindowSec != 45 {
		t.Fatalf("unexpected auth refresh rate limit config: %+v", cfg.HTTP.RateLimit.AuthRefresh)
	}
}

func TestTelegramDevAuthOnlyInLocal(t *testing.T) {
	tg := Telegram{DevAuth: true}
	if !tg.DevAuthEnabled("local") {
		t.Fatal("expected dev auth in local")
	}
	if tg.DevAuthEnabled("production") || tg.DevAuthEnabled("staging") {
		t.Fatal("dev auth must never be enabled outside local")
	}
}

func TestTelegramBotTokenFromEnv(t *testing.T) {
	t.Setenv("DATABASE_DSN", "postgres://x")
	t.Setenv("AUTH_SIGNING_KEY", "k")
	t.Setenv("TELEGRAM_BOT_TOKEN", "123:ABC")
	t.Setenv("ENV_FILE", "")

	cfg, err := Load("")
	if err != nil {
		t.Fatalf("load: %v", err)
	}
	if cfg.Telegram.BotToken != "123:ABC" || cfg.Telegram.InitDataMaxAgeHours != 24 {
		t.Fatalf("unexpected telegram config: %+v", cfg.Telegram)
	}
}

func TestNotificationsNeedTokenAndWebAppURL(t *testing.T) {
	tg := Telegram{Notifications: true, BotToken: "1:x"}
	if tg.NotificationsEnabled() {
		t.Fatal("without web app url there is nowhere to point the button")
	}
	tg.WebAppURL = "https://safar.example.com"
	if !tg.NotificationsEnabled() {
		t.Fatal("expected notifications enabled")
	}
	tg.Notifications = false
	if tg.NotificationsEnabled() {
		t.Fatal("flag off must disable")
	}
}
