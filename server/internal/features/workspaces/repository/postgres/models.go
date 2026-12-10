package postgres

import (
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func workspaceDomainFromModel(w sqlc.Workspace) *domain.Workspace {
	return &domain.Workspace{
		ID:        w.ID,
		Name:      w.Name,
		CreatedAt: w.CreatedAt,
	}
}

func workspacesDomainFromModels(rows []sqlc.Workspace) []domain.Workspace {
	workspaces := make([]domain.Workspace, 0, len(rows))
	for _, row := range rows {
		workspaces = append(workspaces, *workspaceDomainFromModel(row))
	}

	return workspaces
}

func workspaceMemberDomainFromModel(m sqlc.WorkspaceMember) *domain.WorkspaceMember {
	return &domain.WorkspaceMember{
		ID:          m.ID,
		WorkspaceID: m.WorkspaceID,
		UserID:      m.UserID,
		Role:        domain.WorkspaceMemberRole(m.Role),
	}
}
