package postgres

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *DeviceGroupsRepository) GetAPIKeysByDeviceGroupID(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.APIKey, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)

	exists, err := q.DeviceGroupExistsForUser(opCtx, sqlc.DeviceGroupExistsForUserParams{
		ID:          groupID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("check device group: %w", r.mapError(err))
	}
	if !exists {
		return nil, fmt.Errorf("device group %d: %w", groupID, apperr.ErrNotFound)
	}

	rows, err := q.GetAPIKeysByDeviceGroupID(opCtx, sqlc.GetAPIKeysByDeviceGroupIDParams{
		DeviceGroupID: groupID,
		WorkspaceID:   workspaceID,
		UserID:        userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get api keys: %w", r.mapError(err))
	}

	return apiKeysFromListRows(rows), nil
}

func (r *DeviceGroupsRepository) CreateAPIKey(ctx context.Context, workspaceID int64, groupID int64, userID int64, keyHash []byte, keyPrefix string, note string) (*domain.APIKey, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).CreateAPIKey(opCtx, sqlc.CreateAPIKeyParams{
		ID:          groupID,
		KeyHash:     keyHash,
		KeyPrefix:   keyPrefix,
		Note:        note,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create api key: %w", r.mapError(err))
	}

	key := apiKeyFromCreateRow(row)
	return &key, nil
}

func (r *DeviceGroupsRepository) GetAPIKeyByHash(ctx context.Context, keyHash []byte) (*domain.APIKeyAuthContext, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).GetAPIKeyByHash(opCtx, keyHash)
	if err != nil {
		return nil, fmt.Errorf("get api key by hash: %w", r.mapError(err))
	}

	return &domain.APIKeyAuthContext{
		KeyID:         row.ID,
		DeviceGroupID: row.DeviceGroupID,
	}, nil
}

func (r *DeviceGroupsRepository) DeleteAPIKey(ctx context.Context, workspaceID int64, groupID int64, keyID int64, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).DeleteAPIKey(opCtx, sqlc.DeleteAPIKeyParams{
		ID:            keyID,
		DeviceGroupID: groupID,
		WorkspaceID:   workspaceID,
		UserID:        userID,
	})
	if err != nil {
		return fmt.Errorf("delete api key: %w", r.mapError(err))
	}

	if rows == 0 {
		return fmt.Errorf("delete api key: %w", apperr.ErrNotFound)
	}

	return nil
}
