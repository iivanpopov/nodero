package service

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
)

func (s *WorkspacesService) CreateWorkspaceMember(ctx context.Context, workspaceID int64, userID int64, role domain.WorkspaceMemberRole) (*domain.WorkspaceMember, error) {
	if role != domain.WorkspaceMemberRoleMember && role != domain.WorkspaceMemberRoleOwner {
		return nil, fmt.Errorf("%w: invalid role: %v", apperr.ErrInvalidArgument, role)
	}

	workspaceMember, err := s.workspacesRepository.CreateWorkspaceMember(ctx, workspaceID, userID, string(role))
	if err != nil {
		return nil, fmt.Errorf("failed to create workspace member: %w", err)
	}

	return workspaceMember, nil
}
