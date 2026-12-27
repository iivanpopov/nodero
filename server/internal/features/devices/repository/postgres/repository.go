package postgres

import (
	"context"
	"errors"
	"fmt"
	"server/internal/core/apperr"
	"server/internal/core/repository/db"
	"server/internal/core/repository/db/postgres/sqlc"
)

type DevicesRepository struct {
	pool db.Pool
}

func NewDevicesRepository(p db.Pool) *DevicesRepository {
	return &DevicesRepository{pool: p}
}

func (r *DevicesRepository) queries(ctx context.Context) *sqlc.Queries {
	return sqlc.New(r.pool.Executor(ctx))
}

func (r *DevicesRepository) withOpTimeout(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, r.pool.OpTimeout())
}

func (r *DevicesRepository) mapError(err error) error {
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
