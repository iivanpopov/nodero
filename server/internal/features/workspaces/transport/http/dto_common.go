package http

import (
	"server/internal/core/domain"
	"time"
)

type WorkspaceDTO struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func workspaceDTOFromDomain(w *domain.Workspace) WorkspaceDTO {
	return WorkspaceDTO{
		ID:        w.ID,
		Name:      w.Name,
		CreatedAt: w.CreatedAt,
	}
}

func workspacesDTOFromDomain(workspaces []domain.Workspace) []WorkspaceDTO {
	res := make([]WorkspaceDTO, 0, len(workspaces))
	for i := range workspaces {
		res = append(res, workspaceDTOFromDomain(&workspaces[i]))
	}

	return res
}
