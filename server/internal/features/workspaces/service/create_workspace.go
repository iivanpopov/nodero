package service

import (
	"context"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/domain"
	"strings"
	"unicode/utf8"
)

func (s *WorkspacesService) CreateWorkspace(ctx context.Context, userID int64, name string) (*domain.Workspace, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("name can't be empty: %w", apperr.ErrInvalidArgument)
	}
	if utf8.RuneCountInString(name) > domain.MaxWorkspaceNameLen {
		return nil, fmt.Errorf("name exceeds %d characters: %w", domain.MaxWorkspaceNameLen, apperr.ErrInvalidArgument)
	}

	var workspace *domain.Workspace

	err := s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		if err := s.workspacesRepository.LockUserForWorkspaceCreate(txCtx, userID); err != nil {
			return err
		}

		count, err := s.workspacesRepository.CountWorkspacesByUserID(txCtx, userID)
		if err != nil {
			return err
		}
		if count >= domain.MaxWorkspacesPerUser {
			return fmt.Errorf("%w: workspace limit reached", apperr.ErrConflict)
		}

		workspace, err = s.workspacesRepository.CreateWorkspace(txCtx, name)
		if err != nil {
			return err
		}

		_, err = s.workspacesRepository.CreateWorkspaceMember(txCtx, workspace.ID, userID, string(domain.WorkspaceMemberRoleOwner))
		if err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("create workspace transaction: %w", err)
	}

	return workspace, nil
}
