package service

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"strings"
	"unicode/utf8"
)

func (s *DeviceGroupsService) GetDeviceGroups(ctx context.Context, workspaceID int64, userID int64) ([]domain.DeviceGroupSummary, error) {
	return s.repo.GetDeviceGroupsByWorkspaceID(ctx, workspaceID, userID)
}

func (s *DeviceGroupsService) CreateDeviceGroup(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.DeviceGroupSummary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name can't be empty: %w", apperr.ErrInvalidArgument)
	}
	if utf8.RuneCountInString(name) > domain.MaxDeviceGroupNameLen {
		return nil, fmt.Errorf("name is too long: %w", apperr.ErrInvalidArgument)
	}

	return s.repo.CreateDeviceGroup(ctx, workspaceID, userID, name)
}

func (s *DeviceGroupsService) UpdateDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64, name string) (*domain.DeviceGroupSummary, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name can't be empty: %w", apperr.ErrInvalidArgument)
	}
	if utf8.RuneCountInString(name) > domain.MaxDeviceGroupNameLen {
		return nil, fmt.Errorf("name is too long: %w", apperr.ErrInvalidArgument)
	}

	return s.repo.UpdateDeviceGroup(ctx, workspaceID, groupID, userID, name)
}

func (s *DeviceGroupsService) DeleteDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64) error {
	return s.repo.DeleteDeviceGroup(ctx, workspaceID, groupID, userID)
}
