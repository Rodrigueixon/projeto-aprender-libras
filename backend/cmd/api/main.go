package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/config"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/database"
	httpapi "github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http"
	"github.com/Rodrigueixon/projeto-aprender-libras/backend/internal/http/middleware"
)

var (
	buildVersion = ""
	buildCommit  = ""
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.New(slog.NewJSONHandler(os.Stderr, nil)).Error("config_load_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	if buildVersion != "" {
		cfg.AppVersion = buildVersion
	}
	if buildCommit != "" {
		cfg.GitCommit = buildCommit
	}

	logger := newLogger(cfg.LogLevel)
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := database.New(ctx, cfg)
	if err != nil {
		logger.Error("database_connect_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}
	defer db.Close()

	rateLimiter := middleware.NewRateLimiter(ctx, 120, time.Minute)

	router := httpapi.NewRouter(httpapi.Dependencies{
		Config:           cfg,
		Logger:           logger,
		DB:               db,
		ReadinessChecker: db,
		RateLimiter:      rateLimiter,
	})

	srv := &http.Server{
		Addr:              cfg.Address(),
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       cfg.HTTPReadTimeout,
		WriteTimeout:      cfg.HTTPWriteTimeout,
		IdleTimeout:       cfg.HTTPIdleTimeout,
	}

	errCh := make(chan error, 1)
	go func() {
		logger.Info("http_server_starting",
			slog.String("addr", srv.Addr),
			slog.String("env", cfg.AppEnv),
			slog.String("version", cfg.AppVersion),
		)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
		}
		close(errCh)
	}()

	select {
	case <-ctx.Done():
		logger.Info("shutdown_signal_received")
	case err := <-errCh:
		if err != nil {
			logger.Error("http_server_failed", slog.String("error", err.Error()))
			os.Exit(1)
		}
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTPShutdownTimeout)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("http_server_shutdown_failed", slog.String("error", err.Error()))
		os.Exit(1)
	}

	logger.Info("http_server_stopped_cleanly")
}

func newLogger(level string) *slog.Logger {
	var slogLevel slog.Level
	switch level {
	case "debug":
		slogLevel = slog.LevelDebug
	case "warn":
		slogLevel = slog.LevelWarn
	case "error":
		slogLevel = slog.LevelError
	default:
		slogLevel = slog.LevelInfo
	}

	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slogLevel,
	}))
}
