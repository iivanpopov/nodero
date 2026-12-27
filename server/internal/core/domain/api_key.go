package domain

import "time"

type APIKey struct {
	ID            int64
	DeviceGroupID int64
	KeyPrefix     string
	Note          string
	CreatedAt     time.Time
}

type CreatedAPIKey struct {
	APIKey
	RawKey string
}

type APIKeyAuthContext struct {
	KeyID         int64
	DeviceGroupID int64
}
