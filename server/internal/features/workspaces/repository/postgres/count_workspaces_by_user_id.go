package postgres

import (
	"context"
	"fmt"
)

func (r *WorkspacesRepository) CountWorkspacesByUserID(ctx context.Context, userID int64) (int64, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	count, err := r.queries(opCtx).CountWorkspacesByUserID(opCtx, userID)
	if err != nil {
		return 0, fmt.Errorf("count workspaces by user id: %w", r.mapError(err))
	}

	return count, nil
}
