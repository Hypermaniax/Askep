package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
)

type Config struct {
	AppEnv                 string         `validate:"required,oneof=development production"`
	AppPort                string         `validate:"required"`
	DatabaseURL            string         `validate:"required,url"`
	JWTSecret              string         `validate:"required,min=32"`
	JWTTTL                 time.Duration  `validate:"-"`
	CookieSecure           bool           `validate:"-"`
	CORSOrigin             string         `validate:"required,url"`
	UploadDir              string         `validate:"required"`
	MaxUploadMB            int            `validate:"-"`
	SchedulerEnabled       bool           `validate:"-"`
	SchedulerTZ            string         `validate:"required"`
	SeedSuperAdminEmail    string         `validate:"omitempty,email"`
	SeedSuperAdminPassword string         `validate:"-"`
	SchedulerLocation      *time.Location `validate:"-"`
}

func Load() (Config, error) {
	ttl, err := time.ParseDuration(envOrDefault("JWT_TTL", "24h"))
	if err != nil {
		return Config{}, fmt.Errorf("JWT_TTL tidak valid: %w", err)
	}

	maxUploadMB, err := strconv.Atoi(envOrDefault("MAX_UPLOAD_MB", "5"))
	if err != nil || maxUploadMB < 1 {
		return Config{}, errors.New("MAX_UPLOAD_MB harus bilangan bulat positif")
	}

	schedulerEnabled, err := strconv.ParseBool(envOrDefault("SCHEDULER_ENABLED", "true"))
	if err != nil {
		return Config{}, fmt.Errorf("SCHEDULER_ENABLED tidak valid: %w", err)
	}

	cookieSecure, err := strconv.ParseBool(envOrDefault("COOKIE_SECURE", "false"))
	if err != nil {
		return Config{}, fmt.Errorf("COOKIE_SECURE tidak valid: %w", err)
	}

	cfg := Config{
		AppEnv:                 os.Getenv("APP_ENV"),
		AppPort:                envOrDefault("APP_PORT", "8080"),
		DatabaseURL:            os.Getenv("DATABASE_URL"),
		JWTSecret:              os.Getenv("JWT_SECRET"),
		JWTTTL:                 ttl,
		CookieSecure:           cookieSecure,
		CORSOrigin:             os.Getenv("CORS_ORIGIN"),
		UploadDir:              envOrDefault("UPLOAD_DIR", "/data/uploads"),
		MaxUploadMB:            maxUploadMB,
		SchedulerEnabled:       schedulerEnabled,
		SchedulerTZ:            envOrDefault("SCHEDULER_TZ", "Asia/Jakarta"),
		SeedSuperAdminEmail:    os.Getenv("SEED_SUPERADMIN_EMAIL"),
		SeedSuperAdminPassword: os.Getenv("SEED_SUPERADMIN_PASSWORD"),
	}

	if err := validator.New().Struct(cfg); err != nil {
		return Config{}, fmt.Errorf("validasi env gagal: %w", err)
	}
	if cfg.AppEnv == "production" && !cfg.CookieSecure {
		return Config{}, errors.New("COOKIE_SECURE harus true di production")
	}

	port, err := strconv.Atoi(cfg.AppPort)
	if err != nil || port < 1 || port > 65535 {
		return Config{}, errors.New("APP_PORT harus berupa port 1-65535")
	}

	location, err := time.LoadLocation(cfg.SchedulerTZ)
	if err != nil {
		return Config{}, fmt.Errorf("SCHEDULER_TZ tidak valid: %w", err)
	}
	cfg.SchedulerLocation = location

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
