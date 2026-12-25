package http

import (
	"context"
	"errors"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"

	"github.com/danielgtaylor/huma/v2"
)

type UpdateWorkspaceRequest struct {
	ID   int64 `path:"id" minimum:"1" doc:"Workspace ID"`
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"128" example:"My Team"`
	}
}

func (r *UpdateWorkspaceRequest) Resolve(_ huma.Context) []error {
	if strings.TrimSpace(r.Body.Name) == "" {
		return []error{&huma.ErrorDetail{
			Location: "body.name",
			Message:  "name can't be empty",
			Value:    r.Body.Name,
		}}
	}
	return nil
}

var _ huma.Resolver = (*UpdateWorkspaceRequest)(nil)

type UpdateWorkspaceBody WorkspaceDTO

type UpdateWorkspaceResponse struct {
	Body UpdateWorkspaceBody
}

func (h *WorkspacesHTTPHandler) UpdateWorkspace(ctx context.Context, req *UpdateWorkspaceRequest) (*UpdateWorkspaceResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	workspace, err := h.workspacesService.UpdateWorkspace(ctx, req.ID, session.UserID, req.Body.Name)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid workspace name")
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "workspace not found")
		default:
			return nil, response.Error(ctx, err, "failed to update workspace")
		}
	}

	return &UpdateWorkspaceResponse{
		Body: UpdateWorkspaceBody(workspaceDTOFromDomain(workspace)),
	}, nil
}
