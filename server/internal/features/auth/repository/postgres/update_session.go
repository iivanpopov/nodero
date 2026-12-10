package postgres

import (
	"context"
	"fmt"
	"time"

	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *AuthRepository) UpdateSession(ctx context.Context, sessionID int64, expiresAt time.Time) error {

	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	err := r.queries(opCtx).UpdateSession(opCtx, sqlc.UpdateSessionParams{
		ID:        sessionID,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("update session: %w", r.mapError(err))
	}

	return nil
}
