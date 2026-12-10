package http

import "context"

type GetGoogleOAuthURLResponse struct {
	Location string `header:"Location"`
}

func (h *AuthHTTPHandler) GetGoogleOAuthURL(_ context.Context, _ *struct{}) (*GetGoogleOAuthURLResponse, error) {
	return &GetGoogleOAuthURLResponse{
		Location: h.authService.GetGoogleOAuthURL(),
	}, nil
}
