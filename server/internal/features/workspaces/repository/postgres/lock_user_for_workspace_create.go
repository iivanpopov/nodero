package postgres

import (
	"context"
	"fmt"
)

func (r *WorkspacesRepository) LockUserForWorkspaceCreate(ctx context.Context, userID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	if err := r.queries(opCtx).LockUserForWorkspaceCreate(opCtx, userID); err != nil {
		return fmt.Errorf("lock user for workspace create: %w", r.mapError(err))
	}

	return nil
}
