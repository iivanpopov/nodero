package http

import (
	"context"

	"server/internal/core/transport/http/middleware"
	"server/internal/core/transport/http/response"
)

type GetCurrentUserBody AuthUserDTO

type GetCurrentUserResponse struct {
	Body GetCurrentUserBody
}

func (h *AuthHTTPHandler) GetCurrentUser(ctx context.Context, _ *struct{}) (*GetCurrentUserResponse, error) {
	session, err := middleware.RequireSession(ctx)
	if err != nil {
		return nil, response.Error(ctx, err, "unauthorized")
	}

	user, err := h.authService.GetCurrentUser(ctx, session.UserID)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to get current user")
	}

	return &GetCurrentUserResponse{
		Body: GetCurrentUserBody(authUserDTOFromDomain(user)),
	}, nil
}
