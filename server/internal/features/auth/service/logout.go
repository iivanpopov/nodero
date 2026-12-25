package service

import (
	"context"
	"fmt"
)

func (s *AuthService) Logout(ctx context.Context, sessionID int64) error {
	if err := s.authRepository.DeleteSessionByID(ctx, sessionID); err != nil {
		return fmt.Errorf("logout: %w", err)
	}

	return nil
}
