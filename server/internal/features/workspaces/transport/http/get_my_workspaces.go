package http

import (
	"context"

	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

type GetMyWorkspacesRequest struct{}

type GetMyWorkspacesResponse struct {
	Body []WorkspaceDTO
}

func (h *WorkspacesHTTPHandler) GetMyWorkspaces(ctx context.Context, _ *GetMyWorkspacesRequest) (*GetMyWorkspacesResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	workspaces, err := h.workspacesService.GetWorkspaces(ctx, session.UserID)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to get workspaces")
	}

	return &GetMyWorkspacesResponse{
		Body: workspacesDTOFromDomain(workspaces),
	}, nil
}
