package http

import (
	"server/internal/core/domain"
	"time"
)

type DeviceGroupDTO struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	DeviceCount int64     `json:"device_count"`
	APIKeyCount int64     `json:"api_key_count"`
	CreatedAt   time.Time `json:"created_at"`
}

func deviceGroupDTOFromDomain(g *domain.DeviceGroupSummary) DeviceGroupDTO {
	return DeviceGroupDTO{
		ID:          g.ID,
		WorkspaceID: g.WorkspaceID,
		Name:        g.Name,
		DeviceCount: g.DeviceCount,
		APIKeyCount: g.APIKeyCount,
		CreatedAt:   g.CreatedAt,
	}
}

func deviceGroupsDTOFromDomain(groups []domain.DeviceGroupSummary) []DeviceGroupDTO {
	res := make([]DeviceGroupDTO, 0, len(groups))
	for i := range groups {
		res = append(res, deviceGroupDTOFromDomain(&groups[i]))
	}
	return res
}

type APIKeyDTO struct {
	ID            int64     `json:"id"`
	DeviceGroupID int64     `json:"device_group_id"`
	KeyPrefix     string    `json:"key_prefix"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

type CreatedAPIKeyDTO struct {
	ID            int64     `json:"id"`
	DeviceGroupID int64     `json:"device_group_id"`
	KeyPrefix     string    `json:"key_prefix"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
	APIKey        string    `json:"api_key"`
}

func apiKeyDTOFromDomain(k *domain.APIKey) APIKeyDTO {
	return APIKeyDTO{
		ID:            k.ID,
		DeviceGroupID: k.DeviceGroupID,
		KeyPrefix:     k.KeyPrefix,
		Note:          k.Note,
		CreatedAt:     k.CreatedAt,
	}
}

func apiKeysDTOFromDomain(keys []domain.APIKey) []APIKeyDTO {
	res := make([]APIKeyDTO, 0, len(keys))
	for i := range keys {
		res = append(res, apiKeyDTOFromDomain(&keys[i]))
	}
	return res
}

func createdAPIKeyDTOFromDomain(k *domain.CreatedAPIKey) CreatedAPIKeyDTO {
	return CreatedAPIKeyDTO{
		ID:            k.ID,
		DeviceGroupID: k.DeviceGroupID,
		KeyPrefix:     k.KeyPrefix,
		Note:          k.Note,
		CreatedAt:     k.CreatedAt,
		APIKey:        k.RawKey,
	}
}
