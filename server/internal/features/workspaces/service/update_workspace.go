package service

import (
	"context"
	"fmt"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/domain"
)

func (s *WorkspacesService) UpdateWorkspace(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name can't be empty: %w", apperr.ErrInvalidArgument)
	}

	return s.workspacesRepository.UpdateWorkspace(ctx, workspaceID, userID, name)
}
