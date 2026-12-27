package postgres

import (
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func deviceFromRow(row sqlc.Device) domain.Device {
	return domain.Device{
		ID:              row.ID,
		DeviceGroupID:   row.DeviceGroupID,
		DeviceID:        row.DeviceID,
		Status:          domain.DeviceStatus(row.Status),
		LastHeartbeatAt: row.LastHeartbeatAt,
		CreatedAt:       row.CreatedAt,
	}
}

func devicesFromRows(rows []sqlc.Device) []domain.Device {
	devices := make([]domain.Device, 0, len(rows))
	for _, row := range rows {
		devices = append(devices, deviceFromRow(row))
	}

	return devices
}
