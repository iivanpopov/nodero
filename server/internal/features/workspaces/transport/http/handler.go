package http

import (
	"net/http"
	"server/internal/core/transport/http/middleware"
	workspacesservice "server/internal/features/workspaces/service"

	"github.com/danielgtaylor/huma/v2"
)

type WorkspacesHTTPHandler struct {
	workspacesService *workspacesservice.WorkspacesService
}

func NewWorkspacesHTTPHandler(workspacesService *workspacesservice.WorkspacesService) *WorkspacesHTTPHandler {
	return &WorkspacesHTTPHandler{
		workspacesService: workspacesService,
	}
}

func (h *WorkspacesHTTPHandler) Register(api huma.API, authMiddleware *middleware.AuthMiddleware) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"Workspace"},
		Path:          "/workspaces",
		Summary:       "Create new workspace",
		DefaultStatus: http.StatusCreated,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.CreateWorkspace)

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Workspace"},
		Path:          "/workspaces",
		Summary:       "Get current user's workspaces",
		DefaultStatus: http.StatusOK,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.GetMyWorkspaces)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPatch,
		Tags:          []string{"Workspace"},
		Path:          "/workspaces/{id}",
		Summary:       "Update workspace",
		DefaultStatus: http.StatusOK,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.UpdateWorkspace)

	huma.Register(api, huma.Operation{
		Method:        http.MethodDelete,
		Tags:          []string{"Workspace"},
		Path:          "/workspaces/{id}",
		Summary:       "Delete workspace",
		DefaultStatus: http.StatusNoContent,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.DeleteWorkspace)
}
