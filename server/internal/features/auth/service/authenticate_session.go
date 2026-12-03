package service

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"time"

	"server/internal/core/domain"
	coreerrors "server/internal/core/errors"
	"server/internal/core/logger"
)

func (s *Service) AuthenticateSession(ctx context.Context, token string) (*domain.Session, error) {
	tokenHash := sha256.Sum256([]byte(token))

	session, err := s.repo.GetSessionByTokenHash(ctx, tokenHash[:])
	if err != nil {
		if errors.Is(err, coreerrors.ErrNotFound) {
			return nil, coreerrors.ErrUnauthorized
		}

		return nil, fmt.Errorf("get session: %w", err)
	}

	now := time.Now().UTC()

	if session.ExpiresAt.Sub(now) <= sessionTTL/2 {
		expiresAt := now.Add(sessionTTL)
		if err := s.repo.UpdateSession(ctx, session.ID, expiresAt); err != nil {
			logger.FromContext(ctx).WarnContext(ctx, "failed to update session", "err", err)
		} else {
			session.ExpiresAt = expiresAt
			session.LastUsedAt = now
		}
	} else if now.Sub(session.LastUsedAt) >= 10*time.Minute {
		if err := s.repo.UpdateSessionLastUsedAt(ctx, session.ID); err != nil {
			logger.FromContext(ctx).WarnContext(ctx, "failed to update session last used at", "err", err)
		} else {
			session.LastUsedAt = now
		}
	}

	return session, nil
}
