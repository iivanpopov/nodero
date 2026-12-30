package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"server/internal/app"
	"server/internal/core/config"
	"server/internal/core/logger"
	"server/internal/core/repository/db/postgres"
	authgoogle "server/internal/features/auth/repository/google"
)

func main() {
	if err := run(); err != nil {
		slog.Error("application stopped with error", "err", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.NewConfig()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	log, logCloser, err := logger.New(logger.Config(cfg.Logger))
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer logCloser.Close()
	slog.SetDefault(log)

	dbPool, err := postgres.NewPool(ctx, postgres.Config{
		DSN:             cfg.DB.DSN,
		OpTimeout:       cfg.DB.OpTimeout,
		MaxConnLifetime: cfg.DB.MaxConnLifetime,
		MaxConns:        int32(cfg.DB.MaxConns),
		MinConns:        int32(cfg.DB.MinConns),
	})
	if err != nil {
		return fmt.Errorf("init postgres pool: %w", err)
	}
	defer dbPool.Close()

	pingCtx, cancelPing := context.WithTimeout(ctx, dbPool.OpTimeout())
	defer cancelPing()
	if err := dbPool.Ping(pingCtx); err != nil {
		return fmt.Errorf("ping postgres: %w", err)
	}

	googleProvider := authgoogle.NewProvider(authgoogle.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  fmt.Sprintf("%s/auth/google/callback", cfg.OAuth.FrontendURL),
	})

	application := app.New(
		app.Config{
			Port:            cfg.Server.Port,
			ShutdownTimeout: cfg.Server.ShutdownTimeout,
		},
		app.Deps{
			Logger:        log,
			DB:            dbPool,
			OAuthProvider: googleProvider,
		},
	)

	return application.Run(ctx)
}
