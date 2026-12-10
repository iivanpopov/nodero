package service

import (
	"context"
	"errors"
	"fmt"

	"server/internal/core/apperr"
	"server/internal/core/domain"
)

func (s *AuthService) GetCurrentUser(ctx context.Context, userID int64) (*domain.User, error) {
	user, err := s.usersService.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return nil, fmt.Errorf("get current user: %w: %v", apperr.ErrUnauthorized, err)
		}

		return nil, fmt.Errorf("get current user: %w", err)
	}

	return user, nil
}
