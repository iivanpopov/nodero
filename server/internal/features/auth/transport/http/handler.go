package http

import (
	"net/http"

	"server/internal/core/transport/http/middleware"
	authservice "server/internal/features/auth/service"

	"github.com/danielgtaylor/huma/v2"
)

type AuthHTTPHandler struct {
	authService *authservice.AuthService
}

func NewAuthHTTPHandler(authService *authservice.AuthService) *AuthHTTPHandler {
	return &AuthHTTPHandler{
		authService: authService,
	}
}

func (h *AuthHTTPHandler) Register(api huma.API, authMiddleware *middleware.AuthMiddleware) {
	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Auth"},
		Path:          "/auth/me",
		Summary:       "Get current user",
		Description:   "Returns the currently authenticated user profile.",
		DefaultStatus: http.StatusOK,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.GetCurrentUser)

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Auth"},
		Path:          "/auth/google",
		Summary:       "Start Google OAuth",
		Description:   "Redirects the client to the Google OAuth consent screen.",
		DefaultStatus: http.StatusTemporaryRedirect,
	}, h.GetGoogleOAuthURL)

	huma.Register(api, huma.Operation{
		Method:        http.MethodGet,
		Tags:          []string{"Auth"},
		Path:          "/auth/google/callback",
		Summary:       "Login with Google OAuth callback",
		Description:   "Exchanges the Google OAuth authorization code for a session token.",
		DefaultStatus: http.StatusOK,
	}, h.LoginWithGoogle)

	huma.Register(api, huma.Operation{
		Method:        http.MethodPost,
		Tags:          []string{"Auth"},
		Path:          "/auth/logout",
		Summary:       "Log out",
		Description:   "Revokes the current session token.",
		DefaultStatus: http.StatusNoContent,
		Security: []map[string][]string{
			{middleware.BearerAuthScheme: {}},
		},
		Middlewares: huma.Middlewares{authMiddleware.Handle},
	}, h.Logout)
}
