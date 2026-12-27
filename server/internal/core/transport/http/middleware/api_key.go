package middleware

import (
	"context"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/response"

	"github.com/danielgtaylor/huma/v2"
)

const APIKeyAuthScheme = "apiKeyAuth"

type apiKeyContextKey struct{}

func APIKeyToContext(ctx context.Context, auth domain.APIKeyAuthContext) context.Context {
	return context.WithValue(ctx, apiKeyContextKey{}, auth)
}

func APIKeyFromContext(ctx context.Context) (domain.APIKeyAuthContext, bool) {
	auth, ok := ctx.Value(apiKeyContextKey{}).(domain.APIKeyAuthContext)
	return auth, ok
}

func RequireAPIKey(ctx context.Context) (domain.APIKeyAuthContext, error) {
	auth, ok := APIKeyFromContext(ctx)
	if !ok {
		return domain.APIKeyAuthContext{}, fmt.Errorf("%w: api key missing from context", apperr.ErrUnauthorized)
	}
	return auth, nil
}

type APIKeyAuthenticator interface {
	AuthenticateAPIKey(ctx context.Context, token string) (*domain.APIKeyAuthContext, error)
}

type APIKeyAuthMiddleware struct {
	api  huma.API
	auth APIKeyAuthenticator
}

func NewAPIKeyAuthMiddleware(api huma.API, auth APIKeyAuthenticator) *APIKeyAuthMiddleware {
	return &APIKeyAuthMiddleware{
		api:  api,
		auth: auth,
	}
}

func (m *APIKeyAuthMiddleware) Handle(ctx huma.Context, next func(huma.Context)) {
	token, ok := extractBearerToken(ctx.Header("Authorization"))
	if !ok {
		response.WriteError(
			m.api,
			ctx,
			fmt.Errorf("%w: missing or invalid authorization header", apperr.ErrUnauthorized),
			"missing or invalid authorization header",
		)
		return
	}

	authCtx, err := m.auth.AuthenticateAPIKey(ctx.Context(), token)
	if err != nil {
		response.WriteError(m.api, ctx, err, "invalid api key")
		return
	}

	ctx = huma.WithValue(ctx, apiKeyContextKey{}, *authCtx)
	next(ctx)
}
