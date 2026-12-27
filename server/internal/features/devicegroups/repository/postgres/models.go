package postgres

import (
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func deviceGroupSummaryFromCreated(g sqlc.DeviceGroup) *domain.DeviceGroupSummary {
	return &domain.DeviceGroupSummary{
		ID:          g.ID,
		WorkspaceID: g.WorkspaceID,
		Name:        g.Name,
		DeviceCount: 0,
		APIKeyCount: 0,
		CreatedAt:   g.CreatedAt,
	}
}

func deviceGroupSummaryFromListRow(row sqlc.GetDeviceGroupsByWorkspaceIDRow) domain.DeviceGroupSummary {
	return domain.DeviceGroupSummary{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		DeviceCount: row.DeviceCount,
		APIKeyCount: row.ApiKeyCount,
		CreatedAt:   row.CreatedAt,
	}
}

func deviceGroupSummariesFromListRows(rows []sqlc.GetDeviceGroupsByWorkspaceIDRow) []domain.DeviceGroupSummary {
	groups := make([]domain.DeviceGroupSummary, 0, len(rows))
	for _, row := range rows {
		groups = append(groups, deviceGroupSummaryFromListRow(row))
	}

	return groups
}

func deviceGroupSummaryFromUpdateRow(row sqlc.UpdateDeviceGroupRow) *domain.DeviceGroupSummary {
	return &domain.DeviceGroupSummary{
		ID:          row.ID,
		WorkspaceID: row.WorkspaceID,
		Name:        row.Name,
		DeviceCount: row.DeviceCount,
		APIKeyCount: row.ApiKeyCount,
		CreatedAt:   row.CreatedAt,
	}
}

func apiKeyFromListRow(row sqlc.GetAPIKeysByDeviceGroupIDRow) domain.APIKey {
	return domain.APIKey{
		ID:            row.ID,
		DeviceGroupID: row.DeviceGroupID,
		KeyPrefix:     row.KeyPrefix,
		Note:          row.Note,
		CreatedAt:     row.CreatedAt,
	}
}

func apiKeysFromListRows(rows []sqlc.GetAPIKeysByDeviceGroupIDRow) []domain.APIKey {
	keys := make([]domain.APIKey, 0, len(rows))
	for _, row := range rows {
		keys = append(keys, apiKeyFromListRow(row))
	}

	return keys
}

func apiKeyFromCreateRow(row sqlc.CreateAPIKeyRow) domain.APIKey {
	return domain.APIKey{
		ID:            row.ID,
		DeviceGroupID: row.DeviceGroupID,
		KeyPrefix:     row.KeyPrefix,
		Note:          row.Note,
		CreatedAt:     row.CreatedAt,
	}
}
