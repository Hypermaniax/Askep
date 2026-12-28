package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("APP_ENV", "development")
	t.Setenv("APP_PORT", "8080")
	t.Setenv("DATABASE_URL", "postgres://askep:askep@localhost:5432/askep?sslmode=disable")
	t.Setenv("JWT_SECRET", strings.Repeat("a", 32))
	t.Setenv("JWT_TTL", "24h")
	t.Setenv("COOKIE_SECURE", "false")
	t.Setenv("CORS_ORIGIN", "http://localhost:5173")
	t.Setenv("UPLOAD_DIR", "./data/uploads")
	t.Setenv("MAX_UPLOAD_MB", "5")
	t.Setenv("SCHEDULER_ENABLED", "true")
	t.Setenv("SCHEDULER_TZ", "Asia/Jakarta")
	t.Setenv("SEED_SUPERADMIN_EMAIL", "superadmin@example.local")
	t.Setenv("SEED_SUPERADMIN_PASSWORD", "change-me")
}

func TestLoadValid(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.AppPort != "8080" {
		t.Fatalf("AppPort = %q, want 8080", cfg.AppPort)
	}
	if cfg.SchedulerLocation == nil || cfg.SchedulerLocation.String() != "Asia/Jakarta" {
		t.Fatalf("SchedulerLocation = %v, want Asia/Jakarta", cfg.SchedulerLocation)
	}
	if cfg.MaxUploadMB != 5 {
		t.Fatalf("MaxUploadMB = %d, want 5", cfg.MaxUploadMB)
	}
}

func TestLoadRejectsShortJWTSecret(t *testing.T) {
	setValidEnv(t)
	t.Setenv("JWT_SECRET", "pendek")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want validation error")
	}
}

func TestLoadRejectsInvalidTimezone(t *testing.T) {
	setValidEnv(t)
	t.Setenv("SCHEDULER_TZ", "Mars/Olympus")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want timezone error")
	}
}

func TestLoadRequiresSecureCookieInProduction(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_ENV", "production")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error karena COOKIE_SECURE false di production")
	}

	t.Setenv("COOKIE_SECURE", "true")
	if _, err := Load(); err != nil {
		t.Fatalf("Load() error = %v, want valid di production dengan COOKIE_SECURE=true", err)
	}
}

func TestLoadRejectsInvalidPort(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_PORT", "99999")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want port error")
	}
}
