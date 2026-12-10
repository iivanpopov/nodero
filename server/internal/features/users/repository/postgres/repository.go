package postgres

import (
	"context"
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/repository/db"
	"server/internal/core/repository/db/postgres/sqlc"
)

type UsersRepository struct {
	pool db.Pool
}

func NewUsersRepository(p db.Pool) *UsersRepository {
	return &UsersRepository{pool: p}
}

func (r *UsersRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(r.pool.Executor(ctx))
}

func (r *UsersRepository) withOpTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.pool.OpTimeout())
}

func (r *UsersRepository) mapError(err error) error {
	mapped := r.pool.MapError(err)

	switch {
	case errors.Is(mapped, db.ErrNoRows):
		return fmt.Errorf("%w: %v", apperr.ErrNotFound, mapped)
	case errors.Is(mapped, db.ErrDuplicateEntry):
		return fmt.Errorf("%w: %v", apperr.ErrConflict, mapped)
	case errors.Is(mapped, db.ErrViolatesForeignKey):
		return fmt.Errorf("%w: %v", apperr.ErrInvalidArgument, mapped)
	default:
		return mapped
	}
}
