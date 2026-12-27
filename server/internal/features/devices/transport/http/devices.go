package http

import (
	"context"
	"errors"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"

	"github.com/google/uuid"
)

type GetDevicesRequest struct {
	WorkspaceID int64 `path:"workspace_id" minimum:"1" doc:"Workspace ID"`
	GroupID     int64 `path:"group_id" minimum:"1" doc:"Device group ID"`
}

type GetDevicesResponse struct {
	Body []DeviceDTO
}

func (h *DevicesHTTPHandler) GetDevices(ctx context.Context, req *GetDevicesRequest) (*GetDevicesResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	devices, err := h.service.GetDevices(ctx, req.WorkspaceID, req.GroupID, session.UserID)
	if err != nil {
		switch {
		case errors.Is(err, apperr.ErrNotFound):
			return nil, response.Error(ctx, err, "device group not found")
		default:
			return nil, response.Error(ctx, err, "failed to get devices")
		}
	}

	return &GetDevicesResponse{
		Body: devicesDTOFromDomain(devices),
	}, nil
}

type DeviceStatusItemDTO struct {
	DeviceID uuid.UUID           `json:"device_id" format:"uuid" example:"550e8400-e29b-41d4-a716-446655440000"`
	Status   domain.DeviceStatus `json:"status" enum:"online,offline" example:"online"`
}

type UpdateDeviceStatusesRequest struct {
	Body struct {
		Devices []DeviceStatusItemDTO `json:"devices"`
	}
}

func (h *DevicesHTTPHandler) UpdateDeviceStatuses(ctx context.Context, req *UpdateDeviceStatusesRequest) (*struct{}, error) {
	apiKey, err := middleware.RequireAPIKey(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	items := make([]domain.DeviceStatusUpdate, 0, len(req.Body.Devices))
	for _, item := range req.Body.Devices {
		items = append(items, domain.DeviceStatusUpdate{
			DeviceID: item.DeviceID,
			Status:   item.Status,
		})
	}

	if err := h.service.SyncDeviceStatuses(ctx, apiKey.DeviceGroupID, items); err != nil {
		switch {
		case errors.Is(err, apperr.ErrInvalidArgument):
			return nil, response.Error(ctx, err, "invalid device status payload")
		default:
			return nil, response.Error(ctx, err, "failed to sync device statuses")
		}
	}

	return nil, nil
}
