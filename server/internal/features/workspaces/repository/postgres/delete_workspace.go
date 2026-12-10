package postgres

import (
	"context"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *WorkspacesRepository) DeleteWorkspace(ctx context.Context, workspaceID int64, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	rows, err := r.queries(opCtx).DeleteWorkspace(opCtx, sqlc.DeleteWorkspaceParams{
		ID:     workspaceID,
		UserID: userID,
	})
	if err != nil {
		return fmt.Errorf("delete workspace: %w", r.mapError(err))
	}

	if rows == 0 {
		return fmt.Errorf("delete workspace: %w", apperr.ErrNotFound)
	}

	return nil
}
