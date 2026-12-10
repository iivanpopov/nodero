package http

import (
	"context"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/transport/http/response"
)

type LoginWithGoogleRequest struct {
	Code string `query:"code"`
}

type LoginWithGoogleBody AuthSessionDTO

type LoginWithGoogleResponse struct {
	Body LoginWithGoogleBody
}

func (h *AuthHTTPHandler) LoginWithGoogle(ctx context.Context, req *LoginWithGoogleRequest) (*LoginWithGoogleResponse, error) {
	if req.Code == "" {
		return nil, response.Error(
			ctx,
			fmt.Errorf("%w: missing authorization code", apperr.ErrInvalidArgument),
			"missing authorization code",
		)
	}

	session, err := h.authService.LoginWithGoogle(ctx, req.Code)
	if err != nil {
		return nil, response.Error(ctx, err, "failed to login with google")
	}

	return &LoginWithGoogleResponse{
		Body: LoginWithGoogleBody(authSessionDTOFromDomain(session)),
	}, nil
}
