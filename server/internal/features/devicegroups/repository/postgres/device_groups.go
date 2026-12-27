package postgres

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *DeviceGroupsRepository) GetDeviceGroupsByWorkspaceID(ctx context.Context, workspaceID int64, userID int64) ([]domain.DeviceGroupSummary, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	q := r.queries(opCtx)

	isMember, err := q.IsWorkspaceMember(opCtx, sqlc.IsWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("check workspace membership: %w", r.mapError(err))
	}
	if !isMember {
		return nil, fmt.Errorf("workspace %d: %w", workspaceID, apperr.ErrNotFound)
	}

	rows, err := q.GetDeviceGroupsByWorkspaceID(opCtx, sqlc.GetDeviceGroupsByWorkspaceIDParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get device groups: %w", r.mapError(err))
	}

	return deviceGroupSummariesFromListRows(rows), nil
}

func (r *DeviceGroupsRepository) CreateDeviceGroup(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.DeviceGroupSummary, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	group, err := r.queries(opCtx).CreateDeviceGroup(opCtx, sqlc.CreateDeviceGroupParams{
		ID:     workspaceID,
		Name:   name,
		UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("create device group: %w", r.mapError(err))
	}

	return deviceGroupSummaryFromCreated(group), nil
}

func (r *DeviceGroupsRepository) UpdateDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64, name string) (*domain.DeviceGroupSummary, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateDeviceGroup(opCtx, sqlc.UpdateDeviceGroupParams{
		Name:        name,
		ID:          groupID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return nil, fmt.Errorf("update device group: %w", r.mapError(err))
	}

	return deviceGroupSummaryFromUpdateRow(row), nil
}

func (r *DeviceGroupsRepository) DeleteDeviceGroup(ctx context.Context, workspaceID int64, groupID int64, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).DeleteDeviceGroup(opCtx, sqlc.DeleteDeviceGroupParams{
		ID:          groupID,
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return fmt.Errorf("delete device group: %w", r.mapError(err))
	}

	if rows == 0 {
		return fmt.Errorf("delete device group: %w", apperr.ErrNotFound)
	}

	return nil
}
