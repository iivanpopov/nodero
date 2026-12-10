package service

import (
	"context"
	"fmt"

	"server/internal/core/domain"
)

func (s *UsersService) GetUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	user, err := s.usersRepository.GetUserByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return user, nil
}
