package http

import (
	"server/internal/core/domain"
	"time"

	"github.com/google/uuid"
)

type DeviceDTO struct {
	ID              int64               `json:"id"`
	DeviceGroupID   int64               `json:"device_group_id"`
	DeviceID        uuid.UUID           `json:"device_id"`
	Note            string              `json:"note"`
	Status          domain.DeviceStatus `json:"status" enum:"online,offline"`
	LastHeartbeatAt *time.Time          `json:"last_heartbeat_at"`
	CreatedAt       time.Time           `json:"created_at"`
}

func deviceDTOFromDomain(d *domain.Device) DeviceDTO {
	return DeviceDTO{
		ID:              d.ID,
		DeviceGroupID:   d.DeviceGroupID,
		DeviceID:        d.DeviceID,
		Note:            d.Note,
		Status:          d.Status,
		LastHeartbeatAt: d.LastHeartbeatAt,
		CreatedAt:       d.CreatedAt,
	}
}

func devicesDTOFromDomain(devices []domain.Device) []DeviceDTO {
	res := make([]DeviceDTO, 0, len(devices))
	for i := range devices {
		res = append(res, deviceDTOFromDomain(&devices[i]))
	}
	return res
}
