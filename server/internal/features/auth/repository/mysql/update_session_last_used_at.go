package mysql

import (
	"context"
	"fmt"
)

func (r *Repository) UpdateSessionLastUsedAt(ctx context.Context, sessionID uint64) error {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	err := r.queries(opCtx).UpdateSessionLastUsedAt(opCtx, sessionID)
	if err != nil {
		return fmt.Errorf("update session last used at: %w", r.mapError(err))
	}

	return nil
}
