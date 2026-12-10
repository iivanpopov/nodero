package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	"server/internal/core/logger"
)

func (s *AuthService) AuthenticateSession(ctx context.Context, token string) (*domain.Session, error) {
	tokenHash := sha256.Sum256([]byte(token))

	session, err := s.authRepository.GetSessionByTokenHash(ctx, tokenHash[:])
	if err != nil {
		if errors.Is(err, apperr.ErrNotFound) {
			return nil, fmt.Errorf("authenticate session: %w", apperr.ErrUnauthorized)
		}

		return nil, fmt.Errorf("get session: %w", err)
	}

	now := time.Now().UTC()

	if session.ExpiresAt.Sub(now) <= sessionTTL/2 {
		expiresAt := now.Add(sessionTTL)
		if err := s.authRepository.UpdateSession(ctx, session.ID, expiresAt); err != nil {
			logger.FromContext(ctx).WarnContext(ctx, "failed to update session", "err", err)
		} else {
			session.ExpiresAt = expiresAt
			session.LastUsedAt = now
		}
	} else if now.Sub(session.LastUsedAt) >= 10*time.Minute {
		if err := s.authRepository.UpdateSessionLastUsedAt(ctx, session.ID); err != nil {
			logger.FromContext(ctx).WarnContext(ctx, "failed to update session last used at", "err", err)
		} else {
			session.LastUsedAt = now
		}
	}

	return session, nil
}
