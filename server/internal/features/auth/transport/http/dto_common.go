package http

import (
	"time"

	"server/internal/core/domain"
)

type AuthUserDTO struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

func authUserDTOFromDomain(u *domain.User) AuthUserDTO {
	return AuthUserDTO{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}

type AuthSessionDTO struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func authSessionDTOFromDomain(s *domain.AuthSession) AuthSessionDTO {
	return AuthSessionDTO{
		Token:     s.Token,
		ExpiresAt: s.ExpiresAt,
	}
}
