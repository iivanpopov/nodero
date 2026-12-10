package postgres

import (
	"context"
	"fmt"
	"server/internal/core/domain"
)

func (r *WorkspacesRepository) CreateWorkspace(ctx context.Context, name string) (*domain.Workspace, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	workspace, err := r.queries(opCtx).CreateWorkspace(opCtx, name)
	if err != nil {
		return nil, fmt.Errorf("create workspace: %w", r.mapError(err))
	}

	return workspaceDomainFromModel(workspace), nil
}
