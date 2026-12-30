package tests

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"testing"
	"time"

	"server/internal/core/domain"
)

type authUserResp struct {
	ID        int64     `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type authSessionResp struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
}

func TestAuthStartGoogleOAuth(t *testing.T) {
	env := newEnv(t)

	resp := env.do(http.MethodGet, "/api/v1/auth/google", "", nil)
	if resp.Status != http.StatusTemporaryRedirect {
		t.Fatalf("GET /auth/google: status = %d, want %d; body = %s", resp.Status, http.StatusTemporaryRedirect, resp.Body)
	}
	if got, want := resp.Header.Get("Location"), env.oauth.AuthCodeURL(); got != want {
		t.Fatalf("Location = %q, want %q", got, want)
	}
}

func TestAuthGoogleCallback(t *testing.T) {
	t.Run("new user creates session", func(t *testing.T) {
		env := newEnv(t)

		env.oauth.AllowCode("first", domain.OAuthUserInfo{
			Sub:           "sub-1",
			Email:         "alice@example.com",
			EmailVerified: true,
			Name:          "Alice",
		})
		resp := env.do(http.MethodGet, "/api/v1/auth/google/callback?code=first", "", nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("callback: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}

		var s authSessionResp
		resp.decodeJSON(t, &s)
		if s.Token == "" || time.Until(s.ExpiresAt) < 29*24*time.Hour {
			t.Fatalf("unexpected session: %+v", s)
		}

		me := getAuthMe(t, env, s.Token)
		if me.ID == 0 || me.Email != "alice@example.com" || me.CreatedAt.IsZero() {
			t.Fatalf("GET /auth/me: got %+v, want non-zero id/created_at and alice@example.com", me)
		}
	})

	t.Run("repeat login reuses user and issues new token", func(t *testing.T) {
		env := newEnv(t)

		t1 := env.loginUser("sub-1", "alice@example.com")
		t2 := env.loginUser("sub-1", "alice@example.com")
		if t1 == t2 {
			t.Fatalf("expected distinct session tokens, both = %q", t1)
		}

		me1 := getAuthMe(t, env, t1)
		me2 := getAuthMe(t, env, t2)
		if me1.ID != me2.ID {
			t.Fatalf("user id = %d on repeat login, want %d", me2.ID, me1.ID)
		}
	})

	t.Run("different google account with already-linked email returns 409", func(t *testing.T) {
		env := newEnv(t)

		_ = env.loginUser("sub-1", "alice@example.com")
		env.oauth.AllowCode("second-sub", domain.OAuthUserInfo{
			Sub:           "sub-2",
			Email:         "alice@example.com",
			EmailVerified: true,
		})

		resp := env.do(http.MethodGet, "/api/v1/auth/google/callback?code=second-sub", "", nil)
		if resp.Status != http.StatusConflict {
			t.Fatalf("callback: status = %d, want %d; body = %s", resp.Status, http.StatusConflict, resp.Body)
		}
	})

	t.Run("concurrent first logins with same account", func(t *testing.T) {
		env := newEnv(t)

		const n = 4
		env.oauth.AllowCode("same", domain.OAuthUserInfo{
			Sub:           "sub-race",
			Email:         "race@example.com",
			EmailVerified: true,
		})

		type result struct {
			status int
			token  string
			err    error
		}
		results := make(chan result, n)

		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				resp := env.do(http.MethodGet, "/api/v1/auth/google/callback?code=same", "", nil)
				res := result{status: resp.Status}
				if resp.Status == http.StatusOK {
					var s authSessionResp
					if err := json.Unmarshal(resp.Body, &s); err != nil {
						res.err = err
					} else {
						res.token = s.Token
					}
				}
				results <- res
			})
		}
		wg.Wait()
		close(results)

		var okCount, conflictCount int
		userIDs := make(map[int64]bool)
		for res := range results {
			if res.err != nil {
				t.Errorf("concurrent callback decode error: %v", res.err)
				continue
			}
			switch res.status {
			case http.StatusOK:
				okCount++
				me := getAuthMe(t, env, res.token)
				userIDs[me.ID] = true
			case http.StatusConflict:
				conflictCount++
			default:
				t.Errorf("concurrent callback: unexpected status %d", res.status)
			}
		}
		if okCount == 0 {
			t.Fatalf("got 0 successful logins, want at least 1 (conflicts = %d)", conflictCount)
		}
		if len(userIDs) != 1 {
			t.Fatalf("created %d distinct users, want 1", len(userIDs))
		}
	})

	invalidCases := []struct {
		name       string
		query      string
		setup      func(m *mockOAuthProvider)
		wantStatus int
	}{
		{
			name:       "missing code",
			query:      "",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty code",
			query:      "?code=",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "whitespace code",
			query:      "?code=" + url.QueryEscape("   "),
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:       "unknown code",
			query:      "?code=unknown",
			wantStatus: http.StatusUnauthorized,
		},
		{
			name:  "missing sub",
			query: "?code=no-sub",
			setup: func(m *mockOAuthProvider) {
				m.AllowCode("no-sub", domain.OAuthUserInfo{Email: "a@example.com", EmailVerified: true})
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:  "missing email",
			query: "?code=no-email",
			setup: func(m *mockOAuthProvider) {
				m.AllowCode("no-email", domain.OAuthUserInfo{Sub: "sub-x", EmailVerified: true})
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:  "unverified email",
			query: "?code=unverified",
			setup: func(m *mockOAuthProvider) {
				m.AllowCode("unverified", domain.OAuthUserInfo{Sub: "sub-x", Email: "a@example.com", EmailVerified: false})
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:  "provider internal error",
			query: "?code=boom",
			setup: func(m *mockOAuthProvider) {
				m.FailCode("boom", errors.New("google 503"))
			},
			wantStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			if tc.setup != nil {
				tc.setup(env.oauth)
			}

			resp := env.do(http.MethodGet, "/api/v1/auth/google/callback"+tc.query, "", nil)
			if resp.Status != tc.wantStatus {
				t.Fatalf("GET /auth/google/callback%s: status = %d, want %d; body = %s", tc.query, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}
}

func TestAuthMe(t *testing.T) {
	headerCases := []struct {
		name    string
		headers map[string]string
	}{
		{name: "no header", headers: nil},
		{name: "basic scheme", headers: map[string]string{"Authorization": "Basic abc"}},
		{name: "bearer without token", headers: map[string]string{"Authorization": "Bearer"}},
		{name: "bearer whitespace", headers: map[string]string{"Authorization": "Bearer   "}},
		{name: "unknown token", headers: map[string]string{"Authorization": "Bearer does-not-exist"}},
	}

	for _, tc := range headerCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			resp := env.doWithHeaders(http.MethodGet, "/api/v1/auth/me", tc.headers, nil)
			if resp.Status != http.StatusUnauthorized {
				t.Fatalf("GET /auth/me: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
			}
		})
	}
}

func TestAuthLogout(t *testing.T) {
	t.Run("requires authentication", func(t *testing.T) {
		env := newEnv(t)

		resp := env.do(http.MethodPost, "/api/v1/auth/logout", "", nil)
		if resp.Status != http.StatusUnauthorized {
			t.Fatalf("POST /auth/logout: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
		}
	})

	t.Run("revokes only current session", func(t *testing.T) {
		env := newEnv(t)

		t1 := env.loginUser("sub-1", "u@example.com")
		t2 := env.loginUser("sub-1", "u@example.com")

		logout := env.do(http.MethodPost, "/api/v1/auth/logout", t1, nil)
		if logout.Status != http.StatusNoContent {
			t.Fatalf("POST /auth/logout: status = %d, want %d; body = %s", logout.Status, http.StatusNoContent, logout.Body)
		}

		if resp := env.do(http.MethodGet, "/api/v1/auth/me", t1, nil); resp.Status != http.StatusUnauthorized {
			t.Fatalf("GET /auth/me (revoked): status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}
		if me := getAuthMe(t, env, t2); me.Email != "u@example.com" {
			t.Fatalf("GET /auth/me (other session): got %+v, want u@example.com", me)
		}
	})

	t.Run("concurrent logout with same token", func(t *testing.T) {
		env := newEnv(t)
		token := env.loginUser("sub-1", "u@example.com")

		const n = 4
		statuses := make(chan int, n)

		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				statuses <- env.do(http.MethodPost, "/api/v1/auth/logout", token, nil).Status
			})
		}
		wg.Wait()
		close(statuses)

		var noContent, unauthorized int
		for s := range statuses {
			switch s {
			case http.StatusNoContent:
				noContent++
			case http.StatusUnauthorized:
				unauthorized++
			default:
				t.Errorf("concurrent logout: unexpected status %d", s)
			}
		}
		if noContent == 0 {
			t.Fatalf("got 0 204 responses, want at least 1 (401 count = %d)", unauthorized)
		}
		if resp := env.do(http.MethodGet, "/api/v1/auth/me", token, nil); resp.Status != http.StatusUnauthorized {
			t.Fatalf("GET /auth/me after concurrent logout: status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}
	})
}

func getAuthMe(t *testing.T, env *testEnv, token string) authUserResp {
	t.Helper()
	resp := env.do(http.MethodGet, "/api/v1/auth/me", token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET /auth/me: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
	}
	var user authUserResp
	resp.decodeJSON(t, &user)
	return user
}
