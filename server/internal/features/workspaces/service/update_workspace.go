package service

import (
	"context"
	"fmt"
	"strings"
	"unicode/utf8"

	"server/internal/core/apperr"
	"server/internal/core/domain"
)

func (s *WorkspacesService) UpdateWorkspace(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name can't be empty: %w", apperr.ErrInvalidArgument)
	}
	if utf8.RuneCountInString(name) > domain.MaxWorkspaceNameLen {
		return nil, fmt.Errorf("name exceeds %d characters: %w", domain.MaxWorkspaceNameLen, apperr.ErrInvalidArgument)
	}

	return s.workspacesRepository.UpdateWorkspace(ctx, workspaceID, userID, name)
}
