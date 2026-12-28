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

	"askep/backend/internal/config"
	"askep/backend/internal/database"
	"askep/backend/internal/modules/keuangan"
	"askep/backend/internal/scheduler"
	"askep/backend/internal/server"
	"github.com/gin-gonic/gin"
)

const (
	shutdownTimeout      = 10 * time.Second
	readHeaderTimeout    = 5 * time.Second
	startupCommandLength = 2
)

func main() {
	if len(os.Args) > 1 {
		if len(os.Args) > startupCommandLength || os.Args[1] != "migrate" {
			slog.Error("perintah tidak dikenal", "args", os.Args[1:])
			os.Exit(1)
		}
		if err := runMigrate(); err != nil {
			slog.Error("migrate gagal", "error", err)
			os.Exit(1)
		}
		return
	}

	if err := runAPI(); err != nil {
		slog.Error("server gagal", "error", err)
		os.Exit(1)
	}
}

func runMigrate() error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	db, err := database.Connect(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			slog.Warn("menutup koneksi database", "error", err)
		}
	}()

	if err := database.Migrate(ctx, db); err != nil {
		return err
	}
	if err := database.Seed(ctx, db, cfg); err != nil {
		return err
	}
	slog.Info("migrate dan seed selesai")
	return nil
}

func runAPI() error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.Connect(ctx, cfg)
	if err != nil {
		return err
	}
	defer func() {
		if err := database.Close(db); err != nil {
			slog.Warn("menutup koneksi database", "error", err)
		}
	}()

	sched := scheduler.New(cfg.SchedulerEnabled, cfg.SchedulerLocation)
	if err := sched.AddDaily(func(ctx context.Context) error {
		_, err := keuangan.GenerateTagihan(ctx, db, time.Now(), cfg.SchedulerLocation)
		return err
	}); err != nil {
		return fmt.Errorf("mendaftarkan job tagihan: %w", err)
	}
	sched.Start()
	defer func() {
		stopCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := sched.Stop(stopCtx); err != nil {
			slog.Warn("menghentikan scheduler", "error", err)
		}
	}()

	httpServer := &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           server.NewRouter(cfg, db),
		ReadHeaderTimeout: readHeaderTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		slog.Info("API berjalan", "port", cfg.AppPort, "env", cfg.AppEnv)
		errCh <- httpServer.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()
		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("shutdown server: %w", err)
		}
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("menjalankan API: %w", err)
	}
}
