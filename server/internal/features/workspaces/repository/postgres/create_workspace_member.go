package postgres

import (
	"context"
	"fmt"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *WorkspacesRepository) CreateWorkspaceMember(ctx context.Context, workspaceID int64, userID int64, role string) (*domain.WorkspaceMember, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	workspaceMember, err := r.queries(opCtx).CreateWorkspaceMember(opCtx, sqlc.CreateWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
		Role:        role,
	})
	if err != nil {
		return nil, fmt.Errorf("create workspace member: %w", r.mapError(err))
	}

	return workspaceMemberDomainFromModel(workspaceMember), nil
}
