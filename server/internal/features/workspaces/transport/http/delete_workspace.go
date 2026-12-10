package http

import (
	"context"

	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

type DeleteWorkspaceRequest struct {
	ID int64 `path:"id" minimum:"1" doc:"Workspace ID"`
}

func (h *WorkspacesHTTPHandler) DeleteWorkspace(ctx context.Context, req *DeleteWorkspaceRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.workspacesService.DeleteWorkspace(ctx, req.ID, session.UserID); err != nil {
		return nil, response.Error(ctx, err, "failed to delete workspace")
	}

	return nil, nil
}
