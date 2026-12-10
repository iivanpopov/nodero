package postgres

import (
	"context"
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/repository/db"
	"server/internal/core/repository/db/postgres/sqlc"
)

type AuthRepository struct {
	pool db.Pool
}

func NewAuthRepository(p db.Pool) *AuthRepository {
	return &AuthRepository{pool: p}
}

func (r *AuthRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(r.pool.Executor(ctx))
}

func (r *AuthRepository) withOpTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.pool.OpTimeout())
}

func (r *AuthRepository) mapError(err error) error {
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
