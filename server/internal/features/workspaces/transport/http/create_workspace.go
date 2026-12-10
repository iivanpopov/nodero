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

type CreateWorkspaceRequest struct {
	Body struct {
		Name string `json:"name" minLength:"1" maxLength:"128" example:"My Team"`
	}
}

func (r *CreateWorkspaceRequest) Resolve(_ huma.Context) []error {
	if strings.TrimSpace(r.Body.Name) == "" {
		return []error{&huma.ErrorDetail{
			Location: "body.name",
			Message:  "name can't be empty",
			Value:    r.Body.Name,
		}}
	}
	return nil
}

var _ huma.Resolver = (*CreateWorkspaceRequest)(nil)

type CreateWorkspaceBody WorkspaceDTO

type CreateWorkspaceResponse struct {
	Body CreateWorkspaceBody
}

func (h *WorkspacesHTTPHandler) CreateWorkspace(ctx context.Context, req *CreateWorkspaceRequest) (*CreateWorkspaceResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	workspace, err := h.workspacesService.CreateWorkspace(ctx, session.UserID, req.Body.Name)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrConflict):
			return nil, response.Error(ctx, err, "workspace limit reached")
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid workspace name")
		default:
			return nil, response.Error(ctx, err, "failed to create workspace")
		}
	}

	return &CreateWorkspaceResponse{
		Body: CreateWorkspaceBody(workspaceDTOFromDomain(workspace)),
	}, nil
}
