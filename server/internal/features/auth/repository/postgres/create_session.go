package postgres

import (
	"context"
	"fmt"
	"time"

	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *AuthRepository) CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error {

	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	err := r.queries(opCtx).CreateSession(opCtx, sqlc.CreateSessionParams{
		UserID:    userID,
		TokenHash: tokenHash,
		ExpiresAt: expiresAt,
	})
	if err != nil {
		return fmt.Errorf("create session: %w", r.mapError(err))
	}

	return nil
}
