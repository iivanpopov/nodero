package postgres

import (
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func deviceFromListRow(row sqlc.GetDevicesByDeviceGroupIDRow) domain.Device {
	return domain.Device{
		ID:              row.ID,
		DeviceGroupID:   row.DeviceGroupID,
		DeviceID:        row.DeviceID,
		Note:            row.Note,
		Status:          domain.DeviceStatus(row.Status),
		LastHeartbeatAt: row.LastHeartbeatAt,
		CreatedAt:       row.CreatedAt,
	}
}

func devicesFromListRows(rows []sqlc.GetDevicesByDeviceGroupIDRow) []domain.Device {
	devices := make([]domain.Device, 0, len(rows))
	for _, row := range rows {
		devices = append(devices, deviceFromListRow(row))
	}

	return devices
}

func deviceFromUpdateRow(row sqlc.UpdateDeviceNoteRow) domain.Device {
	return domain.Device{
		ID:              row.ID,
		DeviceGroupID:   row.DeviceGroupID,
		DeviceID:        row.DeviceID,
		Note:            row.Note,
		Status:          domain.DeviceStatus(row.Status),
		LastHeartbeatAt: row.LastHeartbeatAt,
		CreatedAt:       row.CreatedAt,
	}
}
