package tests

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"

	"server/internal/core/domain"
)

type workspaceResp struct {
	ID        int64     `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

func TestWorkspacesRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces", nil},
		{http.MethodPost, "/api/v1/workspaces", map[string]any{"name": "Acme"}},
		{http.MethodPatch, "/api/v1/workspaces/1", map[string]any{"name": "Acme"}},
		{http.MethodDelete, "/api/v1/workspaces/1", nil},
	}

	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			if resp := env.do(rt.method, rt.path, "", rt.body); resp.Status != http.StatusUnauthorized {
				t.Fatalf("no token: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
			}
			if resp := env.do(rt.method, rt.path, "invalid-token", rt.body); resp.Status != http.StatusUnauthorized {
				t.Fatalf("bad token: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
			}
		})
	}
}

func TestWorkspacesCreate(t *testing.T) {
	t.Run("trims name and accepts max length in runes", func(t *testing.T) {
		env := newEnv(t)
		token := env.loginUser("u1", "u1@example.com")

		created := createWorkspace(t, env, token, "  Acme  ")
		if created.Name != "Acme" || created.ID == 0 || created.CreatedAt.IsZero() {
			t.Fatalf("POST /workspaces: got %+v, want trimmed name Acme with id and created_at", created)
		}

		maxName := strings.Repeat("ж", domain.MaxWorkspaceNameLen)
		long := createWorkspace(t, env, token, maxName)
		if long.Name != maxName {
			t.Fatalf("POST /workspaces (max runes): got len %d, want %d", len([]rune(long.Name)), domain.MaxWorkspaceNameLen)
		}
	})

	invalidBodies := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "empty body", raw: "", wantStatus: http.StatusBadRequest},
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "wrong name type", raw: `{"name": 123}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "missing name", raw: `{}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "empty name", raw: `{"name": ""}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "whitespace only", raw: `{"name": "   \t  "}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "too long ascii", raw: fmt.Sprintf(`{"name": %q}`, strings.Repeat("a", domain.MaxWorkspaceNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
		{name: "too long unicode", raw: fmt.Sprintf(`{"name": %q}`, strings.Repeat("ж", domain.MaxWorkspaceNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range invalidBodies {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			token := env.loginUser("u1", "u1@example.com")

			headers := map[string]string{
				"Authorization": "Bearer " + token,
				"Content-Type":  "application/json",
			}
			resp := env.doRaw(http.MethodPost, "/api/v1/workspaces", headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /workspaces (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("enforces per-user limit and frees slot on delete", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")

		var firstID int64
		for i := 1; i <= domain.MaxWorkspacesPerUser; i++ {
			ws := createWorkspace(t, env, alice, fmt.Sprintf("WS %d", i))
			if i == 1 {
				firstID = ws.ID
			}
		}

		over := env.do(http.MethodPost, "/api/v1/workspaces", alice, map[string]any{"name": "WS 4"})
		if over.Status != http.StatusConflict {
			t.Fatalf("POST 4th workspace: status = %d, want %d; body = %s", over.Status, http.StatusConflict, over.Body)
		}

		_ = createWorkspace(t, env, bob, "Bob WS")

		del := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", firstID), alice, nil)
		if del.Status != http.StatusNoContent {
			t.Fatalf("DELETE workspace: status = %d, want %d; body = %s", del.Status, http.StatusNoContent, del.Body)
		}
		_ = createWorkspace(t, env, alice, "WS replacement")
	})

	t.Run("concurrent create at limit allows exactly one", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")

		for i := 1; i < domain.MaxWorkspacesPerUser; i++ {
			_ = createWorkspace(t, env, alice, fmt.Sprintf("WS %d", i))
		}

		const n = 4
		statuses := make(chan int, n)

		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() {
				resp := env.do(http.MethodPost, "/api/v1/workspaces", alice, map[string]any{"name": fmt.Sprintf("Race %d", i)})
				statuses <- resp.Status
			})
		}
		wg.Wait()
		close(statuses)

		var created, conflict int
		for s := range statuses {
			switch s {
			case http.StatusCreated:
				created++
			case http.StatusConflict:
				conflict++
			default:
				t.Errorf("concurrent create: unexpected status %d", s)
			}
		}
		if created != 1 || conflict != n-1 {
			t.Fatalf("concurrent create: got created=%d conflict=%d, want 1 and %d", created, conflict, n-1)
		}
		if list := listWorkspaces(t, env, alice); len(list) != domain.MaxWorkspacesPerUser {
			t.Fatalf("GET /workspaces after race: got %d, want %d", len(list), domain.MaxWorkspacesPerUser)
		}
	})
}

func TestWorkspacesList(t *testing.T) {
	t.Run("empty list returns json array", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")

		resp := env.do(http.MethodGet, "/api/v1/workspaces", alice, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("GET /workspaces: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		if got := strings.TrimSpace(string(resp.Body)); got != "[]" {
			t.Fatalf("GET /workspaces body = %s, want []", got)
		}
	})

	t.Run("isolates workspaces between users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")

		wsAlice := createWorkspace(t, env, alice, "Alice WS")
		_ = createWorkspace(t, env, bob, "Bob WS")

		list := listWorkspaces(t, env, alice)
		if len(list) != 1 || list[0].ID != wsAlice.ID || list[0].Name != "Alice WS" {
			t.Fatalf("GET /workspaces (alice): got %+v, want only %+v", list, wsAlice)
		}
	})
}

func TestWorkspacesUpdate(t *testing.T) {
	t.Run("updates and trims name", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "Old")

		resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, map[string]any{"name": "  New  "})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH /workspaces/%d: status = %d, want %d; body = %s", ws.ID, resp.Status, http.StatusOK, resp.Body)
		}
		var updated workspaceResp
		resp.decodeJSON(t, &updated)
		if updated.ID != ws.ID || updated.Name != "New" {
			t.Fatalf("PATCH /workspaces/%d: got %+v, want id=%d name=New", ws.ID, updated, ws.ID)
		}

		list := listWorkspaces(t, env, alice)
		if len(list) != 1 || list[0].Name != "New" {
			t.Fatalf("GET /workspaces after PATCH: got %+v, want name=New", list)
		}
	})

	invalidCases := []struct {
		name       string
		id         string
		raw        string
		wantStatus int
	}{
		{name: "zero id", id: "0", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "negative id", id: "-1", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "non-numeric id", id: "abc", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "overflow int64 id", id: "99999999999999999999999", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "malformed json", id: "valid", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "wrong name type", id: "valid", raw: `{"name": 123}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "empty name", id: "valid", raw: `{"name": ""}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "whitespace name", id: "valid", raw: `{"name": "   "}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "too long name", id: "valid", raw: fmt.Sprintf(`{"name": %q}`, strings.Repeat("a", domain.MaxWorkspaceNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			alice := env.loginUser("alice", "alice@example.com")
			ws := createWorkspace(t, env, alice, "Valid")

			id := tc.id
			if id == "valid" {
				id = fmt.Sprint(ws.ID)
			}
			headers := map[string]string{
				"Authorization": "Bearer " + alice,
				"Content-Type":  "application/json",
			}
			resp := env.doRaw(http.MethodPatch, "/api/v1/workspaces/"+id, headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("PATCH /workspaces/%s (%s): status = %d, want %d; body = %s", id, tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("missing or foreign workspace returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		bobWS := createWorkspace(t, env, bob, "Bob")

		for _, id := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d", id), alice, map[string]any{"name": "Hijack"})
			if resp.Status != http.StatusNotFound {
				t.Fatalf("PATCH /workspaces/%d: status = %d, want %d; body = %s", id, resp.Status, http.StatusNotFound, resp.Body)
			}
		}

		if list := listWorkspaces(t, env, bob); len(list) != 1 || list[0].Name != "Bob" {
			t.Fatalf("bob workspace was modified: %+v", list)
		}
	})
}

func TestWorkspacesDelete(t *testing.T) {
	t.Run("invalid id", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")

		for _, badID := range []string{"0", "-1", "abc", "99999999999999999999999"} {
			resp := env.do(http.MethodDelete, "/api/v1/workspaces/"+badID, alice, nil)
			if resp.Status != http.StatusUnprocessableEntity {
				t.Fatalf("DELETE /workspaces/%s: status = %d, want %d; body = %s", badID, resp.Status, http.StatusUnprocessableEntity, resp.Body)
			}
		}
	})

	t.Run("missing or foreign workspace returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "Mine")

		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign delete: status = %d, want %d; body = %s", resp.Status, http.StatusNotFound, resp.Body)
		}
		if resp := env.do(http.MethodDelete, "/api/v1/workspaces/999999", alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("missing delete: status = %d, want %d; body = %s", resp.Status, http.StatusNotFound, resp.Body)
		}
	})

	t.Run("owner deletes workspace and subsequent calls return 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "Temp")

		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE /workspaces/%d: status = %d, want %d; body = %s", ws.ID, resp.Status, http.StatusNoContent, resp.Body)
		}
		if list := listWorkspaces(t, env, alice); len(list) != 0 {
			t.Fatalf("GET /workspaces after delete: got %+v, want empty", list)
		}
		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, map[string]any{"name": "Ghost"}); resp.Status != http.StatusNotFound {
			t.Fatalf("PATCH deleted: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "Race")

		const n = 4
		statuses := make(chan int, n)

		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				statuses <- env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, nil).Status
			})
		}
		wg.Wait()
		close(statuses)

		var deleted, notFound int
		for s := range statuses {
			switch s {
			case http.StatusNoContent:
				deleted++
			case http.StatusNotFound:
				notFound++
			default:
				t.Errorf("concurrent delete: unexpected status %d", s)
			}
		}
		if deleted != 1 || notFound != n-1 {
			t.Fatalf("concurrent delete: got deleted=%d notFound=%d, want 1 and %d", deleted, notFound, n-1)
		}
	})

	t.Run("concurrent update and delete never return 500", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "Race")

		statuses := make(chan int, 2)
		var wg sync.WaitGroup
		wg.Go(func() {
			statuses <- env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, map[string]any{"name": "Updated"}).Status
		})
		wg.Go(func() {
			statuses <- env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d", ws.ID), alice, nil).Status
		})
		wg.Wait()
		close(statuses)

		for s := range statuses {
			if s != http.StatusOK && s != http.StatusNoContent && s != http.StatusNotFound {
				t.Errorf("concurrent update/delete: unexpected status %d", s)
			}
		}
		if list := listWorkspaces(t, env, alice); len(list) != 0 {
			t.Fatalf("GET /workspaces after delete race: got %+v, want empty", list)
		}
	})
}

func createWorkspace(t *testing.T, env *testEnv, token, name string) workspaceResp {
	t.Helper()
	resp := env.do(http.MethodPost, "/api/v1/workspaces", token, map[string]any{"name": name})
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST /workspaces (%q): status = %d, want %d; body = %s", name, resp.Status, http.StatusCreated, resp.Body)
	}
	var ws workspaceResp
	resp.decodeJSON(t, &ws)
	return ws
}

func listWorkspaces(t *testing.T, env *testEnv, token string) []workspaceResp {
	t.Helper()
	resp := env.do(http.MethodGet, "/api/v1/workspaces", token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET /workspaces: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
	}
	var list []workspaceResp
	resp.decodeJSON(t, &list)
	return list
}
