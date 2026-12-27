package service

import (
	"context"
	"server/internal/core/domain"
)

type DevicesRepository interface {
	GetDevicesByDeviceGroupID(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.Device, error)
	UpdateDeviceNote(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64, note string) (*domain.Device, error)
	DeleteDevice(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64) error
	UpsertDeviceStatuses(ctx context.Context, deviceGroupID int64, items []domain.DeviceStatusUpdate) error
	MarkStaleDevicesOffline(ctx context.Context) (int64, error)
}

type DevicesService struct {
	repo DevicesRepository
}

func NewDevicesService(repo DevicesRepository) *DevicesService {
	return &DevicesService{repo: repo}
}
