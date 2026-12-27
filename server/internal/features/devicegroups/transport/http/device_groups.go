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

type GetDeviceGroupsRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
}

type GetDeviceGroupsResponse struct {
	Body []DeviceGroupDTO
}

func (h *DeviceGroupsHTTPHandler) GetDeviceGroups(ctx context.Context, req *GetDeviceGroupsRequest) (*GetDeviceGroupsResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	groups, err := h.service.GetDeviceGroups(ctx, req.WorkspaceID, session.UserID)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "workspace not found")
		default:
			return nil, response.Error(ctx, err, "failed to get device groups")
		}
	}

	return &GetDeviceGroupsResponse{
		Body: deviceGroupsDTOFromDomain(groups),
	}, nil
}

type CreateDeviceGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	Body        struct {
		Name string `json:"name" minLength:"1" maxLength:"128" example:"Home lab"`
	}
}

func (r *CreateDeviceGroupRequest) Resolve(_ huma.Context) []error {
	if strings.TrimSpace(r.Body.Name) == "" {
		return []error{&huma.ErrorDetail{
			Location: "body.name",
			Message:  "name can't be empty",
			Value:    r.Body.Name,
		}}
	}
	return nil
}

var _ huma.Resolver = (*CreateDeviceGroupRequest)(nil)

type CreateDeviceGroupBody DeviceGroupDTO

type CreateDeviceGroupResponse struct {
	Body CreateDeviceGroupBody
}

func (h *DeviceGroupsHTTPHandler) CreateDeviceGroup(ctx context.Context, req *CreateDeviceGroupRequest) (*CreateDeviceGroupResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	group, err := h.service.CreateDeviceGroup(ctx, req.WorkspaceID, session.UserID, req.Body.Name)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid device group name")
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "workspace not found")
		default:
			return nil, response.Error(ctx, err, "failed to create device group")
		}
	}

	return &CreateDeviceGroupResponse{
		Body: CreateDeviceGroupBody(deviceGroupDTOFromDomain(group)),
	}, nil
}

type UpdateDeviceGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	ID          int64 `path:"id" minimum:"1" doc:"Device group ID"`
	Body        struct {
		Name string `json:"name" minLength:"1" maxLength:"128" example:"Office"`
	}
}

func (r *UpdateDeviceGroupRequest) Resolve(_ huma.Context) []error {
	if strings.TrimSpace(r.Body.Name) == "" {
		return []error{&huma.ErrorDetail{
			Location: "body.name",
			Message:  "name can't be empty",
			Value:    r.Body.Name,
		}}
	}
	return nil
}

var _ huma.Resolver = (*UpdateDeviceGroupRequest)(nil)

type UpdateDeviceGroupBody DeviceGroupDTO

type UpdateDeviceGroupResponse struct {
	Body UpdateDeviceGroupBody
}

func (h *DeviceGroupsHTTPHandler) UpdateDeviceGroup(ctx context.Context, req *UpdateDeviceGroupRequest) (*UpdateDeviceGroupResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	group, err := h.service.UpdateDeviceGroup(ctx, req.WorkspaceID, req.ID, session.UserID, req.Body.Name)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid device group name")
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "device group not found")
		default:
			return nil, response.Error(ctx, err, "failed to update device group")
		}
	}

	return &UpdateDeviceGroupResponse{
		Body: UpdateDeviceGroupBody(deviceGroupDTOFromDomain(group)),
	}, nil
}

type DeleteDeviceGroupRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	ID          int64 `path:"id" minimum:"1" doc:"Device group ID"`
}

func (h *DeviceGroupsHTTPHandler) DeleteDeviceGroup(ctx context.Context, req *DeleteDeviceGroupRequest) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.service.DeleteDeviceGroup(ctx, req.WorkspaceID, req.ID, session.UserID); err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "device group not found")
		default:
			return nil, response.Error(ctx, err, "failed to delete device group")
		}
	}

	return nil, nil
}
