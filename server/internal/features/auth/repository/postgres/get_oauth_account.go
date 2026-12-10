package postgres

import (
	"context"
	"fmt"

	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func (r *AuthRepository) GetOAuthAccount(ctx context.Context, provider domain.OAuthProvider, providerUserID string) (*domain.OAuthAccount, error) {
	opCtx, cancel := r.withOpTimeout(ctx)
	defer cancel()

	acc, err := r.queries(opCtx).GetOAuthAccount(opCtx, sqlc.GetOAuthAccountParams{
		Provider:       string(provider),
		ProviderUserID: providerUserID,
	})
	if err != nil {
		return nil, fmt.Errorf("get oauth account: %w", r.mapError(err))
	}

	return oauthAccountDomainFromModel(acc), nil
}
