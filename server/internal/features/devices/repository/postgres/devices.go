package postgres

import (
	"context"
	"encoding/json"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"

	"github.com/google/uuid"
)

type deviceStatusRow struct {
	DeviceID uuid.UUID `json:"device_id"`
	Status   string    `json:"status"`
}

func (r *DevicesRepository) GetDevicesByDeviceGroupID(ctx context.Context, workspaceID int64, groupID int64, userID int64) ([]domain.Device, error) {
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

	rows, err := q.GetDevicesByDeviceGroupID(opCtx, sqlc.GetDevicesByDeviceGroupIDParams{
		DeviceGroupID: groupID,
		WorkspaceID:   workspaceID,
		UserID:        userID,
	})
	if err != nil {
		return nil, fmt.Errorf("get devices: %w", r.mapError(err))
	}

	return devicesFromListRows(rows), nil
}

func (r *DevicesRepository) UpdateDeviceNote(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64, note string) (*domain.Device, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateDeviceNote(opCtx, sqlc.UpdateDeviceNoteParams{
		Note:          note,
		ID:            id,
		DeviceGroupID: groupID,
		WorkspaceID:   workspaceID,
		UserID:        userID,
	})
	if err != nil {
		return nil, fmt.Errorf("update device note: %w", r.mapError(err))
	}

	device := deviceFromUpdateRow(row)
	return &device, nil
}

func (r *DevicesRepository) DeleteDevice(ctx context.Context, workspaceID int64, groupID int64, id int64, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	return r.pool.WithinTransaction(opCtx, func(txCtx context.Context) error {
		q := r.queries(txCtx)
		rows, err := q.DeleteDevice(txCtx, sqlc.DeleteDeviceParams{
			ID:            id,
			DeviceGroupID: groupID,
			WorkspaceID:   workspaceID,
			UserID:        userID,
		})
		if err != nil {
			return fmt.Errorf("delete device: %w", r.mapError(err))
		}

		if rows == 0 {
			return fmt.Errorf("delete device: %w", apperr.ErrNotFound)
		}

		if err := q.DeleteBindingsForDevice(txCtx, id); err != nil {
			return fmt.Errorf("delete device bindings: %w", r.mapError(err))
		}
		return nil
	})
}

func (r *DevicesRepository) UpsertDeviceStatuses(ctx context.Context, deviceGroupID int64, items []domain.DeviceStatusUpdate) error {
	payload := make([]deviceStatusRow, 0, len(items))
	for _, item := range items {
		payload = append(payload, deviceStatusRow{
			DeviceID: item.DeviceID,
			Status:   string(item.Status),
		})
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return fmt.Errorf("marshal device statuses: %w", err)
	}

	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	if err := r.queries(opCtx).UpsertDeviceStatuses(opCtx, sqlc.UpsertDeviceStatusesParams{
		DeviceGroupID: deviceGroupID,
		Items:         data,
	}); err != nil {
		return fmt.Errorf("upsert device statuses: %w", r.mapError(err))
	}

	return nil
}

func (r *DevicesRepository) MarkStaleDevicesOffline(ctx context.Context) (int64, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	var updated int64
	err := r.pool.WithinTransaction(opCtx, func(txCtx context.Context) error {
		q := r.queries(txCtx)

		ids, err := q.LockStaleOnlineDevices(txCtx)
		if err != nil {
			return fmt.Errorf("lock stale online devices: %w", r.mapError(err))
		}
		if len(ids) == 0 {
			return nil
		}

		updated, err = q.MarkDevicesOffline(txCtx, ids)
		if err != nil {
			return fmt.Errorf("mark devices offline: %w", r.mapError(err))
		}

		return nil
	})
	if err != nil {
		return 0, err
	}

	return updated, nil
}
