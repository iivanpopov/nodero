package service

import (
	"context"
	"time"

	"server/internal/core/domain"
)

const sessionTTL = 30 * 24 * time.Hour

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type AuthRepository interface {
	GetOAuthAccount(ctx context.Context, provider domain.OAuthProvider, providerUserID string) (*domain.OAuthAccount, error)
	CreateOAuthAccount(ctx context.Context, userID int64, provider domain.OAuthProvider, providerUserID string) error
	CreateSession(ctx context.Context, userID int64, tokenHash []byte, expiresAt time.Time) error
	GetSessionByTokenHash(ctx context.Context, tokenHash []byte) (*domain.Session, error)
	UpdateSession(ctx context.Context, sessionID int64, expiresAt time.Time) error
	UpdateSessionLastUsedAt(ctx context.Context, sessionID int64) error
	DeleteSessionByID(ctx context.Context, sessionID int64) error
}

type UsersService interface {
	GetUserByID(ctx context.Context, userID int64) (*domain.User, error)
	GetUserByEmail(ctx context.Context, email string) (*domain.User, error)
	CreateUser(ctx context.Context, email string) (int64, error)
}

type OAuthProvider interface {
	AuthCodeURL() string
	FetchUserInfo(ctx context.Context, code string) (*domain.OAuthUserInfo, error)
}

type AuthService struct {
	txManager      TxManager
	authRepository AuthRepository
	usersService   UsersService
	googleProvider OAuthProvider
}

func NewAuthService(
	txManager TxManager,
	authRepository AuthRepository,
	usersService UsersService,
	googleProvider OAuthProvider,
) *AuthService {
	return &AuthService{
		txManager:      txManager,
		authRepository: authRepository,
		usersService:   usersService,
		googleProvider: googleProvider,
	}
}
