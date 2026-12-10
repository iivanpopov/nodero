package service

import (
	"context"
	"server/internal/core/domain"
)

func (s *WorkspacesService) GetWorkspaces(ctx context.Context, userID int64) ([]domain.Workspace, error) {
	return s.workspacesRepository.GetWorkspacesByUserID(ctx, userID)
}
