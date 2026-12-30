package postgres

import (
	"context"
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/repository/db"
	"server/internal/core/repository/db/postgres/sqlc"
)

type RulesRepository struct {
	pool db.Pool
}

func NewRulesRepository(pool db.Pool) *RulesRepository {
	return &RulesRepository{pool: pool}
}

func (r *RulesRepository) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return r.pool.WithinTransaction(ctx, fn)
}

func (r *RulesRepository) WithinReadSnapshot(ctx context.Context, fn func(context.Context) error) error {
	return r.pool.WithinReadSnapshot(ctx, fn)
}

func (r *RulesRepository) IsWorkspaceMember(ctx context.Context, workspaceID, userID int64) (bool, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	ok, err := r.queries(opCtx).IsWorkspaceMember(opCtx, sqlc.IsWorkspaceMemberParams{
		WorkspaceID: workspaceID,
		UserID:      userID,
	})
	if err != nil {
		return false, fmt.Errorf("check workspace member: %w", r.mapError(err))
	}
	return ok, nil
}

func (r *RulesRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(r.pool.Executor(ctx))
}

func (r *RulesRepository) withOpTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.pool.OpTimeout())
}

func (r *RulesRepository) mapError(err error) error {
	mapped := r.pool.MapError(err)

	switch {
	case errors.Is(mapped, db.ErrNoRows):
		return fmt.Errorf("%w: %v", apperr.ErrNotFound, mapped)
	case errors.Is(mapped, db.ErrDuplicateEntry):
		return fmt.Errorf("%w: %v", apperr.ErrConflict, mapped)
	case errors.Is(mapped, db.ErrViolatesForeignKey):
		return fmt.Errorf("%w: %v", apperr.ErrNotFound, mapped)
	default:
		return mapped
	}
}
