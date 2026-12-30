package app

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"server/internal/core/repository/db/postgres"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/server"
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

const livenessCheckInterval = 30 * time.Second

type Config struct {
	Port            string
	ShutdownTimeout time.Duration
}

type Deps struct {
	Logger        *slog.Logger
	DB            *postgres.Pool
	OAuthProvider authservice.OAuthProvider
}

type App struct {
	httpServer     *server.HTTPServer
	devicesService *devicesservice.DevicesService
}

func New(cfg Config, deps Deps) *App {
	srv := server.NewHTTPServer(
		server.Config{
			Port:            cfg.Port,
			ShutdownTimeout: cfg.ShutdownTimeout,
			Title:           "Nodero API",
			Version:         "1.0.0",
		},
		deps.Logger,
		middleware.RequestID(),
		middleware.Logger(deps.Logger),
		middleware.Trace(),
		middleware.CORS(),
		middleware.Panic(),
	)

	v1 := srv.APIVersionGroup("/api/v1")

	usersRepo := userspostgres.NewUsersRepository(deps.DB)
	usersSvc := usersservice.NewUsersService(usersRepo)
	usersHandler := usershttp.NewUsersHTTPHandler(usersSvc)
	usersHandler.Register(v1)

	authRepo := authpostgres.NewAuthRepository(deps.DB)
	authSvc := authservice.NewAuthService(deps.DB, authRepo, usersSvc, deps.OAuthProvider)
	authMiddleware := middleware.NewAuthMiddleware(v1, authSvc)
	authHandler := authhttp.NewAuthHTTPHandler(authSvc)
	authHandler.Register(v1, authMiddleware)

	workspacesRepo := workspacespostgres.NewWorkspacesRepository(deps.DB)
	workspacesSvc := workspacesservice.NewWorkspacesService(deps.DB, workspacesRepo)
	workspacesHandler := workspaceshttp.NewWorkspacesHTTPHandler(workspacesSvc)
	workspacesHandler.Register(v1, authMiddleware)

	deviceGroupsRepo := devicegroupspostgres.NewDeviceGroupsRepository(deps.DB)
	deviceGroupsSvc := devicegroupsservice.NewDeviceGroupsService(deviceGroupsRepo)
	deviceGroupsHandler := devicegroupshttp.NewDeviceGroupsHTTPHandler(deviceGroupsSvc)
	deviceGroupsHandler.Register(v1, authMiddleware)

	apiKeyAuthMiddleware := middleware.NewAPIKeyAuthMiddleware(v1, deviceGroupsSvc)

	devicesRepo := devicespostgres.NewDevicesRepository(deps.DB)
	devicesSvc := devicesservice.NewDevicesService(devicesRepo)
	devicesHandler := deviceshttp.NewDevicesHTTPHandler(devicesSvc)
	devicesHandler.Register(v1, authMiddleware, apiKeyAuthMiddleware)

	rulesRepo := rulespostgres.NewRulesRepository(deps.DB)
	rulesSvc := rulesservice.NewRulesService(rulesRepo)
	rulesHandler := ruleshttp.NewRulesHTTPHandler(rulesSvc)
	rulesHandler.Register(v1, authMiddleware)

	return &App{
		httpServer:     srv,
		devicesService: devicesSvc,
	}
}

func (a *App) Handler() http.Handler {
	return a.httpServer.Handler()
}

func (a *App) Run(ctx context.Context) error {
	monitorCtx, cancelMonitor := context.WithCancel(ctx)
	monitorDone := make(chan struct{})
	go func() {
		defer close(monitorDone)
		a.devicesService.RunLivenessMonitor(monitorCtx, livenessCheckInterval)
	}()
	defer func() {
		cancelMonitor()
		<-monitorDone
	}()

	return a.httpServer.Run(ctx)
}
