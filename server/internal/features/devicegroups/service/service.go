package service

import (
	"context"
	"server/internal/core/domain"
)

type DeviceGroupsRepository interface {
	GetDeviceGroupsByWorkspaceID(ctx context.Context, workspaceID int64, userID int64) ([]domain.DeviceGroupSummary, error)
	CreateDeviceGroup(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.DeviceGroupSummary, error)
	UpdateDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64, name string) (*domain.DeviceGroupSummary, error)
	DeleteDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64) error
	GetAPIKeysByDeviceGroupID(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.APIKey, error)
	GetAPIKeyByHash(ctx context.Context, keyHash []byte) (*domain.APIKeyAuthContext, error)
	CreateAPIKey(ctx context.Context, workspaceID int64, groupID int64, userID int64, keyHash []byte, keyPrefix string, note string) (*domain.APIKey, error)
	DeleteAPIKey(ctx context.Context, workspaceID int64, groupID int64, keyID int64, userID int64) error
}

type DeviceGroupsService struct {
	repo DeviceGroupsRepository
}

func NewDeviceGroupsService(repo DeviceGroupsRepository) *DeviceGroupsService {
	return &DeviceGroupsService{repo: repo}
}
