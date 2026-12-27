package http

import (
	"context"
	"errors"

	"server/internal/core/apperr"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

type GetAPIKeysRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	GroupID     int64 `path:"group_id" minimum:"1" doc:"Device group ID"`
}

type GetAPIKeysResponse struct {
	Body []APIKeyDTO
}

func (h *DeviceGroupsHTTPHandler) GetAPIKeys(ctx context.Context, req *GetAPIKeysRequest) (*GetAPIKeysResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	keys, err := h.service.GetAPIKeys(ctx, req.WorkspaceID, req.GroupID, session.UserID)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "device group not found")
		default:
			return nil, response.Error(ctx, err, "failed to get api keys")
		}
	}

	return &GetAPIKeysResponse{
		Body: apiKeysDTOFromDomain(keys),
	}, nil
}

type CreateAPIKeyRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	GroupID     int64 `path:"group_id" minimum:"1" doc:"Device group ID"`
	Body        struct {
		Note string `json:"note,omitempty" maxLength:"255" example:"Main router master agent"`
	}
}

type CreateAPIKeyBody CreatedAPIKeyDTO

type CreateAPIKeyResponse struct {
	Body CreateAPIKeyBody
}

func (h *DeviceGroupsHTTPHandler) CreateAPIKey(ctx context.Context, req *CreateAPIKeyRequest) (*CreateAPIKeyResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	created, err := h.service.CreateAPIKey(ctx, req.WorkspaceID, req.GroupID, session.UserID, req.Body.Note)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid api key note")
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "device group not found")
		default:
			return nil, response.Error(ctx, err, "failed to create api key")
		}
	}

	return &CreateAPIKeyResponse{
		Body: CreateAPIKeyBody(createdAPIKeyDTOFromDomain(created)),
	}, nil
}

type DeleteAPIKeyRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	GroupID     int64 `path:"group_id" minimum:"1" doc:"Device group ID"`
	KeyID       int64 `path:"key_id" minimum:"1" doc:"API key ID"`
}

func (h *DeviceGroupsHTTPHandler) DeleteAPIKey(ctx context.Context, req *DeleteAPIKeyRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.service.DeleteAPIKey(ctx, req.WorkspaceID, req.GroupID, req.KeyID, session.UserID); err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "api key not found")
		default:
			return nil, response.Error(ctx, err, "failed to delete api key")
		}
	}

	return nil, nil
}
