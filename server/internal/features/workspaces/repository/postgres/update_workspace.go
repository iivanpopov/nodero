package postgres

import (
	"context"
	"fmt"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *WorkspacesRepository) UpdateWorkspace(ctx context.Context, workspaceID int64, userID int64, name string) (*domain.Workspace, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	row, err := r.queries(opCtx).UpdateWorkspace(opCtx, sqlc.UpdateWorkspaceParams{
		Name:   name,
		ID:     workspaceID,
		UserID: userID,
	})
	if err != nil {
		return nil, fmt.Errorf("update workspace: %w", r.mapError(err))
	}

	return workspaceDomainFromModel(row), nil
}
