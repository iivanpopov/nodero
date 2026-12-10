package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"server/internal/core/apperr"
	"server/internal/core/domain"

	"github.com/google/uuid"
)

func (s *AuthService) LoginWithGoogle(ctx context.Context, code string) (*domain.AuthSession, error) {
	info, err := s.googleProvider.FetchUserInfo(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("fetch google user info: %w", err)
	}

	if err := info.Validate(); err != nil {
		return nil, fmt.Errorf("validate google user info: %w", err)
	}

	token := uuid.NewString()
	tokenHash := sha256.Sum256([]byte(token))
	expiresAt := time.Now().UTC().Add(sessionTTL)

	err = s.txManager.WithinTransaction(ctx, func(txCtx context.Context) error {
		var userID int64

		oauthAcc, err := s.authRepository.GetOAuthAccount(txCtx, domain.OAuthProviderGoogle, info.Sub)
		if err == nil {
			userID = oauthAcc.UserID
		} else if errors.Is(err, apperr.ErrNotFound) {
			user, err := s.usersService.GetUserByEmail(txCtx, info.Email)
			if errors.Is(err, apperr.ErrNotFound) {
				id, err := s.usersService.CreateUser(txCtx, info.Email)
				if err != nil {
					return fmt.Errorf("create user: %w", err)
				}

				userID = id
			} else if err != nil {
				return fmt.Errorf("get user by email: %w", err)
			} else {
				userID = user.ID
			}

			if err := s.authRepository.CreateOAuthAccount(txCtx, userID, domain.OAuthProviderGoogle, info.Sub); err != nil {
				return fmt.Errorf("create oauth account: %w", err)
			}
		} else {
			return fmt.Errorf("get oauth account: %w", err)
		}

		if err := s.authRepository.CreateSession(txCtx, userID, tokenHash[:], expiresAt); err != nil {
			return fmt.Errorf("create session: %w", err)
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("login with google transaction: %w", err)
	}

	return &domain.AuthSession{
		Token:     token,
		ExpiresAt: expiresAt,
	}, nil
}
