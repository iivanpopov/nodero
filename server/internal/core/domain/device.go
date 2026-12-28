package domain

import (
	"time"

	"github.com/google/uuid"
)

const MaxDeviceNoteLen = 255

type DeviceStatus string

const (
	DeviceStatusOnline  DeviceStatus = "online"
	DeviceStatusOffline DeviceStatus = "offline"
)

type Device struct {
	ID              int64
	DeviceGroupID   int64
	DeviceID        uuid.UUID
	Note            string
	Status          DeviceStatus
	LastHeartbeatAt *time.Time
	CreatedAt       time.Time
}

type DeviceStatusUpdate struct {
	DeviceID uuid.UUID
	Status   DeviceStatus
}
