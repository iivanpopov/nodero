package tests

import (
	"context"
	"fmt"
	"sync"

	"server/internal/core/apperr"
	"server/internal/core/domain"
	authservice "server/internal/features/auth/service"
)

type mockOAuthResult struct {
	user *domain.OAuthUserInfo
	err  error
}

// mockOAuthProvider replaces Google's external OAuth API.
type mockOAuthProvider struct {
	mu      sync.Mutex
	authURL string
	codes   map[string]mockOAuthResult
}

var _ authservice.OAuthProvider = (*mockOAuthProvider)(nil)

func newMockOAuthProvider() *mockOAuthProvider {
	return &mockOAuthProvider{
		authURL: "https://accounts.google.test/o/oauth2/auth",
		codes:   make(map[string]mockOAuthResult),
	}
}

func (m *mockOAuthProvider) AllowCode(code string, user domain.OAuthUserInfo) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[code] = mockOAuthResult{user: &user}
}

func (m *mockOAuthProvider) FailCode(code string, err error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.codes[code] = mockOAuthResult{err: err}
}

func (m *mockOAuthProvider) AuthCodeURL() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.authURL
}

func (m *mockOAuthProvider) FetchUserInfo(_ context.Context, code string) (*domain.OAuthUserInfo, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	res, ok := m.codes[code]
	if !ok {
		return nil, fmt.Errorf("%w: unknown oauth code %q", apperr.ErrUnauthorized, code)
	}
	if res.err != nil {
		return nil, res.err
	}

	user := *res.user
	return &user, nil
}
