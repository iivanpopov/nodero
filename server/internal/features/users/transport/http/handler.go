package http

import (
	"context"

	"server/internal/core/domain"

	"github.com/danielgtaylor/huma/v2"
)

type UsersService interface {
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
}

type UsersHTTPHandler struct {
	usersService UsersService
}

func NewUsersHTTPHandler(usersService UsersService) *UsersHTTPHandler {
	return &UsersHTTPHandler{
		usersService: usersService,
	}
}

func (h *UsersHTTPHandler) Register(_ huma.API) {
}
