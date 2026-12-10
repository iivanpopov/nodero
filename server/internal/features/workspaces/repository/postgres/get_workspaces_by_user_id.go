package postgres

import (
	"context"
	"fmt"
	"server/internal/core/domain"
)

func (r *WorkspacesRepository) GetWorkspacesByUserID(ctx context.Context, userID int64) ([]domain.Workspace, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	workspaces, err := r.queries(opCtx).GetWorkspacesByUserID(opCtx, userID)
	if err != nil {
		return nil, fmt.Errorf("get workspaces by user id: %w", r.mapError(err))
	}

	return workspacesDomainFromModels(workspaces), nil
}
