package domain

import (
	"fmt"
	"time"

	"server/internal/core/apperr"
)

type OAuthProvider string

const (
	OAuthProviderGoogle OAuthProvider = "google"
)

type OAuthAccount struct {
	ID             int64
	UserID         int64
	Provider       OAuthProvider
	ProviderUserID string
	CreatedAt      time.Time
}

type OAuthUserInfo struct {
	Sub           string
	Email         string
	EmailVerified bool
	Name          string
}

func (u OAuthUserInfo) Validate() error {
	if u.Sub == "" {
		return fmt.Errorf("%w: oauth userinfo missing sub", apperr.ErrInvalidArgument)
	}

	if u.Email == "" {
		return fmt.Errorf("%w: oauth userinfo missing email", apperr.ErrInvalidArgument)
	}

	if !u.EmailVerified {
		return fmt.Errorf("%w: oauth userinfo email not verified", apperr.ErrInvalidArgument)
	}

	return nil
}
