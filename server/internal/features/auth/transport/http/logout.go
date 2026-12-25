package http

import (
	"context"

	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

func (h *AuthHTTPHandler) Logout(ctx context.Context, _ *struct{}) (*struct{}, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	if err := h.authService.Logout(ctx, session.ID); err != nil {
		return nil, response.Error(ctx, err, "failed to logout")
	}

	return nil, nil
}
