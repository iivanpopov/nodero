package middleware

import (
	"context"
	"fmt"
	"strings"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/transport/http/response"

	"github.com/danielgtaylor/huma/v2"
)

const BearerAuthScheme = "bearerAuth"

type sessionContextKey struct{}

func SessionToContext(ctx context.Context, session domain.Session) context.Context {
	return context.WithValue(ctx, sessionContextKey{}, session)
}

func SessionFromContext(ctx context.Context) (domain.Session, bool) {
	session, ok := ctx.Value(sessionContextKey{}).(domain.Session)
	return session, ok
}

func RequireSession(ctx context.Context) (domain.Session, error) {
	session, ok := SessionFromContext(ctx)
	if !ok {
		return domain.Session{}, fmt.Errorf("%w: session missing from context", apperr.ErrUnauthorized)
	}
	return session, nil
}

type SessionAuthenticator interface {
	AuthenticateSession(ctx context.Context, token string) (*domain.Session, error)
}

type AuthMiddleware struct {
	api  huma.API
	auth SessionAuthenticator
}

func NewAuthMiddleware(api huma.API, auth SessionAuthenticator) *AuthMiddleware {
	return &AuthMiddleware{
		api:  api,
		auth: auth,
	}
}

func (m *AuthMiddleware) Handle(ctx huma.Context, next func(huma.Context)) {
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

	session, err := m.auth.AuthenticateSession(ctx.Context(), token)
	if err != nil {
		response.WriteError(m.api, ctx, err, "invalid or expired session")
		return
	}

	ctx = huma.WithValue(ctx, sessionContextKey{}, *session)
	next(ctx)
}

func extractBearerToken(header string) (string, bool) {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return "", false
	}

	token = strings.TrimSpace(token)
	if token == "" || strings.ContainsAny(token, " \t") {
		return "", false
	}

	return token, true
}
