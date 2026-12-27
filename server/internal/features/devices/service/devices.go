package service

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"

	"github.com/google/uuid"
)

func (s *DevicesService) GetDevices(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.Device, error) {
	return s.repo.GetDevicesByDeviceGroupID(ctx, workspaceID, groupID, userID)
}

func (s *DevicesService) SyncDeviceStatuses(ctx context.Context, deviceGroupID int64, items []domain.DeviceStatusUpdate) error {
	if len(items) == 0 {
		return nil
	}

	deduped := make([]domain.DeviceStatusUpdate, 0, len(items))
	indexByID := make(map[uuid.UUID]int, len(items))

	for _, item := range items {
		if item.DeviceID == uuid.Nil {
			return fmt.Errorf("device_id cannot be nil: %w", apperr.ErrInvalidArgument)
		}
		if item.Status != domain.DeviceStatusOnline && item.Status != domain.DeviceStatusOffline {
			return fmt.Errorf("invalid device status %q: %w", item.Status, apperr.ErrInvalidArgument)
		}

		if idx, exists := indexByID[item.DeviceID]; exists {
			deduped[idx] = item
			continue
		}

		indexByID[item.DeviceID] = len(deduped)
		deduped = append(deduped, item)
	}

	return s.repo.UpsertDeviceStatuses(ctx, deviceGroupID, deduped)
}

func (s *DevicesService) MarkStaleDevicesOffline(ctx context.Context) (int64, error) {
	return s.repo.MarkStaleDevicesOffline(ctx)
}
