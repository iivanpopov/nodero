package service

import (
	"context"
	"fmt"
)

func (s *UsersService) CreateUser(ctx context.Context, email string) (int64, error) {
	id, err := s.usersRepository.CreateUser(ctx, email)
	if err != nil {
		return 0, fmt.Errorf("create user: %w", err)
	}

	return id, nil
}
