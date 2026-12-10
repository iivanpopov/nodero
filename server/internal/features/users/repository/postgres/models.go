package postgres

import (
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres/sqlc"
)

func userDomainFromModel(u sqlc.User) *domain.User {
	return &domain.User{
		ID:        u.ID,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
	}
}
