package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"server/internal/core/config"
	"server/internal/core/logger"
	"server/internal/core/repository/db/postgres"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/server"
	authgoogle "server/internal/features/auth/repository/google"
	authpostgres "server/internal/features/auth/repository/postgres"
	authservice "server/internal/features/auth/service"
	authhttp "server/internal/features/auth/transport/http"
	devicegroupspostgres "server/internal/features/devicegroups/repository/postgres"
	devicegroupsservice "server/internal/features/devicegroups/service"
	devicegroupshttp "server/internal/features/devicegroups/transport/http"
	devicespostgres "server/internal/features/devices/repository/postgres"
	devicesservice "server/internal/features/devices/service"
	deviceshttp "server/internal/features/devices/transport/http"
	rulespostgres "server/internal/features/rules/repository/postgres"
	rulesservice "server/internal/features/rules/service"
	ruleshttp "server/internal/features/rules/transport/http"
	userspostgres "server/internal/features/users/repository/postgres"
	usersservice "server/internal/features/users/service"
	usershttp "server/internal/features/users/transport/http"
	workspacespostgres "server/internal/features/workspaces/repository/postgres"
	workspacesservice "server/internal/features/workspaces/service"
	workspaceshttp "server/internal/features/workspaces/transport/http"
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

	srv := server.NewHTTPServer(
		server.Config{
			Port:            cfg.Server.Port,
			ShutdownTimeout: cfg.Server.ShutdownTimeout,
			Title:           "Nodero API",
			Version:         "1.0.0",
		},
		log,
		middleware.RequestID(),
		middleware.Logger(log),
		middleware.Trace(),
		middleware.CORS(),
		middleware.Panic(),
	)

	v1 := srv.APIVersionGroup("/api/v1")

	usersRepo := userspostgres.NewUsersRepository(dbPool)
	usersSvc := usersservice.NewUsersService(usersRepo)
	usersHandler := usershttp.NewUsersHTTPHandler(usersSvc)
	usersHandler.Register(v1)

	googleProvider := authgoogle.NewProvider(authgoogle.Config{
		ClientID:     cfg.OAuth.Google.ClientID,
		ClientSecret: cfg.OAuth.Google.ClientSecret,
		RedirectURL:  fmt.Sprintf("%s/auth/google/callback", cfg.OAuth.FrontendURL),
	})
	authRepo := authpostgres.NewAuthRepository(dbPool)
	authSvc := authservice.NewAuthService(dbPool, authRepo, usersSvc, googleProvider)
	authMiddleware := middleware.NewAuthMiddleware(v1, authSvc)
	authHandler := authhttp.NewAuthHTTPHandler(authSvc)
	authHandler.Register(v1, authMiddleware)

	workspacesRepo := workspacespostgres.NewWorkspacesRepository(dbPool)
	workspacesSvc := workspacesservice.NewWorkspacesService(dbPool, workspacesRepo)
	workspacesHandler := workspaceshttp.NewWorkspacesHTTPHandler(workspacesSvc)
	workspacesHandler.Register(v1, authMiddleware)

	deviceGroupsRepo := devicegroupspostgres.NewDeviceGroupsRepository(dbPool)
	deviceGroupsSvc := devicegroupsservice.NewDeviceGroupsService(deviceGroupsRepo)
	deviceGroupsHandler := devicegroupshttp.NewDeviceGroupsHTTPHandler(deviceGroupsSvc)
	deviceGroupsHandler.Register(v1, authMiddleware)

	apiKeyAuthMiddleware := middleware.NewAPIKeyAuthMiddleware(v1, deviceGroupsSvc)

	devicesRepo := devicespostgres.NewDevicesRepository(dbPool)
	devicesSvc := devicesservice.NewDevicesService(devicesRepo)
	devicesHandler := deviceshttp.NewDevicesHTTPHandler(devicesSvc)
	devicesHandler.Register(v1, authMiddleware, apiKeyAuthMiddleware)

	rulesRepo := rulespostgres.NewRulesRepository(dbPool)
	rulesSvc := rulesservice.NewRulesService(rulesRepo)
	rulesHandler := ruleshttp.NewRulesHTTPHandler(rulesSvc)
	rulesHandler.Register(v1, authMiddleware)

	monitorCtx, cancelMonitor := context.WithCancel(ctx)
	monitorDone := make(chan struct{})
	go func() {
		defer close(monitorDone)
		devicesSvc.RunLivenessMonitor(monitorCtx, 30*time.Second)
	}()
	defer func() {
		cancelMonitor()
		<-monitorDone
	}()

	return srv.Run(ctx)
}
