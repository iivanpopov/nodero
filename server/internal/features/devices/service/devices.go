package service

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

func (s *DevicesService) GetDevices(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.Device, error) {
	return s.repo.GetDevicesByDeviceGroupID(ctx, workspaceID, groupID, userID)
}

func (s *DevicesService) UpdateDeviceNote(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64, note string) (*domain.Device, error) {
	note = strings.TrimSpace(note)
	if utf8.RuneCountInString(note) > domain.MaxDeviceNoteLen {
		return nil, fmt.Errorf("note exceeds %d characters: %w", domain.MaxDeviceNoteLen, apperr.ErrInvalidArgument)
	}

	return s.repo.UpdateDeviceNote(ctx, workspaceID, groupID, id, userID, note)
}

func (s *DevicesService) DeleteDevice(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64) error {
	return s.repo.DeleteDevice(ctx, workspaceID, groupID, id, userID)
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
