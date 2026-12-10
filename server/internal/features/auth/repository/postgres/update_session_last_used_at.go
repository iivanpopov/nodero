package postgres

import (
	"context"
	"fmt"
)

func (r *AuthRepository) UpdateSessionLastUsedAt(ctx context.Context, sessionID int64) error {

	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	err := r.queries(opCtx).UpdateSessionLastUsedAt(opCtx, sessionID)
	if err != nil {
		return fmt.Errorf("update session last used at: %w", r.mapError(err))
	}

	return nil
}
