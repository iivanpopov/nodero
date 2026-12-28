package domain

import "time"

const MaxDeviceGroupNameLen = 128

type DeviceGroup struct {
	ID          int64
	WorkspaceID int64
	Name        string
	CreatedAt   time.Time
}

type DeviceGroupSummary struct {
	ID          int64
	WorkspaceID int64
	Name        string
	DeviceCount int64
	APIKeyCount int64
	CreatedAt   time.Time
}
