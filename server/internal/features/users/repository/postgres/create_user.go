package postgres

import (
	"context"
	"fmt"
)

func (r *UsersRepository) CreateUser(ctx context.Context, email string) (int64, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	id, err := r.queries(opCtx).CreateUser(opCtx, email)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", r.mapError(err))
	}

	return id, nil
}
