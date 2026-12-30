package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"server/internal/app"
	"server/internal/core/domain"
	"server/internal/core/repository/db/postgres"
)

type testEnv struct {
	t      *testing.T
	db     *postgres.Pool
	oauth  *mockOAuthProvider
	server *httptest.Server
	client *http.Client
}

func newEnv(t *testing.T) *testEnv {
	t.Helper()

	truncateAllTables(t, testPool)

	oauth := newMockOAuthProvider()
	application := app.New(
		app.Config{
			ShutdownTimeout: 5 * time.Second,
		},
		app.Deps{
			Logger:        slog.New(slog.DiscardHandler),
			DB:            testPool,
			OAuthProvider: oauth,
		},
	)

	ts := httptest.NewServer(application.Handler())
	t.Cleanup(ts.Close)

	return &testEnv{
		t:      t,
		db:     testPool,
		oauth:  oauth,
		server: ts,
		client: &http.Client{
			Timeout: 5 * time.Second,
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func truncateAllTables(t *testing.T, pool *postgres.Pool) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	exec := pool.Executor(ctx)
	rows, err := exec.Query(ctx, `SELECT tablename FROM pg_tables WHERE schemaname = 'public'`)
	if err != nil {
		t.Fatalf("list public tables: %v", err)
	}
	defer rows.Close()

	var tables []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan table name: %v", err)
		}
		tables = append(tables, `"`+strings.ReplaceAll(name, `"`, `""`)+`"`)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterate tables: %v", err)
	}
	if len(tables) == 0 {
		return
	}

	if _, err := exec.Exec(ctx, "TRUNCATE TABLE "+strings.Join(tables, ", ")+" RESTART IDENTITY CASCADE"); err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

type apiResponse struct {
	Status int
	Header http.Header
	Body   []byte
}

func (r apiResponse) decodeJSON(t *testing.T, dst any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, dst); err != nil {
		t.Fatalf("decode response JSON (status %d, body %q): %v", r.Status, string(r.Body), err)
	}
}

func (e *testEnv) do(method, path string, token string, body any) apiResponse {
	e.t.Helper()

	var headers map[string]string
	if token != "" {
		headers = map[string]string{"Authorization": "Bearer " + token}
	}
	return e.doWithHeaders(method, path, headers, body)
}

func (e *testEnv) doWithHeaders(method, path string, headers map[string]string, body any) apiResponse {
	e.t.Helper()

	var raw []byte
	hdrs := make(map[string]string, len(headers)+1)
	for k, v := range headers {
		hdrs[k] = v
	}
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			e.t.Fatalf("marshal request body: %v", err)
		}
		raw = encoded
		if _, hasCT := hdrs["Content-Type"]; !hasCT {
			hdrs["Content-Type"] = "application/json"
		}
	}

	return e.doRaw(method, path, hdrs, raw)
}

func (e *testEnv) doRaw(method, path string, headers map[string]string, body []byte) apiResponse {
	e.t.Helper()

	var reader io.Reader
	if body != nil {
		reader = bytes.NewReader(body)
	}

	req, err := http.NewRequestWithContext(e.t.Context(), method, e.server.URL+path, reader)
	if err != nil {
		e.t.Fatalf("build request %s %s: %v", method, path, err)
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}

	resp, err := e.client.Do(req)
	if err != nil {
		e.t.Fatalf("execute request %s %s: %v", method, path, err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		e.t.Fatalf("read response body for %s %s: %v", method, path, err)
	}

	return apiResponse{
		Status: resp.StatusCode,
		Header: resp.Header,
		Body:   respBody,
	}
}

// loginUser registers a Google user in the mock OAuth provider and logs in via the real HTTP callback.
func (e *testEnv) loginUser(sub, email string) string {
	e.t.Helper()

	code := "code-" + sub
	e.oauth.AllowCode(code, domain.OAuthUserInfo{
		Sub:           sub,
		Email:         email,
		EmailVerified: true,
		Name:          email,
	})

	resp := e.do(http.MethodGet, "/api/v1/auth/google/callback?code="+url.QueryEscape(code), "", nil)
	if resp.Status != http.StatusOK {
		e.t.Fatalf("login %s failed: status=%d body=%s", email, resp.Status, string(resp.Body))
	}

	var session struct {
		Token string `json:"token"`
	}
	resp.decodeJSON(e.t, &session)
	if session.Token == "" {
		e.t.Fatalf("login %s returned empty token", email)
	}
	return session.Token
}
