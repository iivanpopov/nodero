package postgres

import (
	"context"
	"fmt"
)

func (r *AuthRepository) DeleteSessionByID(ctx context.Context, sessionID int64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	if err := r.queries(opCtx).DeleteSessionByID(opCtx, sessionID); err != nil {
		return fmt.Errorf("delete session by id: %w", r.mapError(err))
	}

	return nil
}
