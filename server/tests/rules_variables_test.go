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

type variableResp struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	Values      []string  `json:"values"`
	RefCount    int64     `json:"ref_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type listVariablesResp struct {
	Builtins []struct {
		Name  string `json:"name"`
		Value string `json:"value"`
	} `json:"builtins"`
	Variables []variableResp `json:"variables"`
}

func TestVariablesRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/variables", nil},
		{http.MethodPost, "/api/v1/workspaces/1/variables", map[string]any{"name": "app", "values": []string{"chrome"}}},
		{http.MethodPatch, "/api/v1/workspaces/1/variables/1", map[string]any{"values": []string{"firefox"}}},
		{http.MethodDelete, "/api/v1/workspaces/1/variables/1", nil},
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

func TestVariablesList(t *testing.T) {
	t.Run("returns builtins and empty variables array", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		data := listVariables(t, env, alice, ws.ID)
		if len(data.Builtins) == 0 {
			t.Fatal("GET /variables: expected non-empty builtins")
		}
		if data.Variables == nil || len(data.Variables) != 0 {
			t.Fatalf("GET /variables: got %+v, want empty non-nil array", data.Variables)
		}
	})

	t.Run("isolates variables across workspaces and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		v1 := createVariable(t, env, alice, ws1.ID, "browsers", []string{"chrome"})
		_ = createVariable(t, env, alice, ws2.ID, "games", []string{"steam"})

		data := listVariables(t, env, alice, ws1.ID)
		if len(data.Variables) != 1 || data.Variables[0].ID != v1.ID {
			t.Fatalf("GET /workspaces/%d/variables: got %+v, want only %+v", ws1.ID, data.Variables, v1)
		}

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/variables", wsID), alice, nil)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("GET /workspaces/%d/variables: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})
}

func TestVariablesCreate(t *testing.T) {
	t.Run("creates variable and rejects duplicate name", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		v := createVariable(t, env, alice, ws.ID, "browsers", []string{`Google\Chrome`, `Brave`})
		if v.ID == 0 || v.WorkspaceID != ws.ID || v.Name != "browsers" || v.RefCount != 0 || len(v.Values) != 2 {
			t.Fatalf("POST /variables: unexpected %+v", v)
		}

		dup := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/variables", ws.ID), alice, map[string]any{
			"name":   "browsers",
			"values": []string{"edge"},
		})
		if dup.Status != http.StatusConflict {
			t.Fatalf("duplicate variable: status = %d, want %d; body = %s", dup.Status, http.StatusConflict, dup.Body)
		}
	})

	invalidCases := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "empty name", raw: `{"name":"","values":["a"]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "uppercase name", raw: `{"name":"App","values":["a"]}`, wantStatus: http.StatusBadRequest},
		{name: "shadow builtin name", raw: fmt.Sprintf(`{"name":%q,"values":["a"]}`, domain.BuiltinVariableOrder[0]), wantStatus: http.StatusBadRequest},
		{name: "empty values", raw: `{"name":"app","values":[]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "blank value", raw: `{"name":"app","values":["   "]}`, wantStatus: http.StatusBadRequest},
		{name: "nested variable syntax", raw: `{"name":"app","values":["{{other}}"]}`, wantStatus: http.StatusBadRequest},
		{name: "raw percent env", raw: `{"name":"app","values":["%WINDIR%\\foo"]}`, wantStatus: http.StatusBadRequest},
		{name: "value over max length", raw: fmt.Sprintf(`{"name":"app","values":[%q]}`, strings.Repeat("a", domain.MaxVariableValueLen+1)), wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			alice := env.loginUser("alice", "alice@example.com")
			ws := createWorkspace(t, env, alice, "WS")

			headers := map[string]string{
				"Authorization": "Bearer " + alice,
				"Content-Type":  "application/json",
			}
			resp := env.doRaw(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/variables", ws.ID), headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /variables (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("foreign workspace returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		resp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/variables", bobWS.ID), alice, map[string]any{
			"name":   "app",
			"values": []string{"a"},
		})
		if resp.Status != http.StatusNotFound {
			t.Fatalf("foreign POST /variables: status = %d, want %d; body = %s", resp.Status, http.StatusNotFound, resp.Body)
		}
	})

	t.Run("concurrent create with same name allows exactly one 201", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		const n = 4
		statuses := make(chan int, n)
		var wg sync.WaitGroup
		for i := range n {
			wg.Go(func() {
				resp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/variables", ws.ID), alice, map[string]any{
					"name":   "same_var",
					"values": []string{fmt.Sprintf("v%d", i)},
				})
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
	})
}

func TestVariablesUpdateAndDelete(t *testing.T) {
	t.Run("updates values and isolates across workspaces and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		v := createVariable(t, env, alice, ws1.ID, "apps", []string{"a"})

		path := fmt.Sprintf("/api/v1/workspaces/%d/variables/%d", ws1.ID, v.ID)
		resp := env.do(http.MethodPatch, path, alice, map[string]any{"values": []string{"b", "c"}})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH /variables: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		var updated variableResp
		resp.decodeJSON(t, &updated)
		if len(updated.Values) != 2 || updated.Values[0] != "b" || updated.Values[1] != "c" {
			t.Fatalf("PATCH /variables: got values %v, want [b c]", updated.Values)
		}

		// Wrong workspace and foreign user get 404.
		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/variables/%d", ws2.ID, v.ID), alice, map[string]any{"values": []string{"x"}}); resp.Status != http.StatusNotFound {
			t.Fatalf("wrong workspace PATCH: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, path, bob, map[string]any{"values": []string{"x"}}); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign PATCH: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodDelete, path, bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign DELETE: status = %d, want %d", resp.Status, http.StatusNotFound)
		}

		// Delete succeeds once, second delete returns 404.
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE /variables: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE /variables: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})

	t.Run("referenced variable blocks delete and fan-out overflow on update", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		vA := createVariable(t, env, alice, ws.ID, "var_a", []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8"})
		_ = createVariable(t, env, alice, ws.ID, "var_b", []string{"b1", "b2", "b3", "b4", "b5", "b6", "b7", "b8"})

		ruleResp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), alice, map[string]any{
			"name":           "Fanout",
			"collection":     "exe",
			"action":         "deny",
			"condition_type": "path",
			"condition":      map[string]any{"path": map[string]any{"pattern": `C:\{{var_a}}\{{var_b}}.exe`}},
		})
		if ruleResp.Status != http.StatusCreated {
			t.Fatalf("POST /rules: status = %d, want %d; body = %s", ruleResp.Status, http.StatusCreated, ruleResp.Body)
		}

		// ref_count is reflected in list.
		vars := listVariables(t, env, alice, ws.ID).Variables
		var found bool
		for _, v := range vars {
			if v.ID == vA.ID {
				found = true
				if v.RefCount != 1 {
					t.Fatalf("ref_count = %d, want 1", v.RefCount)
				}
			}
		}
		if !found {
			t.Fatalf("variable %d not found in list", vA.ID)
		}

		// Cannot delete while referenced.
		path := fmt.Sprintf("/api/v1/workspaces/%d/variables/%d", ws.ID, vA.ID)
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusConflict {
			t.Fatalf("DELETE referenced variable: status = %d, want %d; body = %s", resp.Status, http.StatusConflict, resp.Body)
		}

		// Updating var_a to 9 values makes 9*8=72 > MaxTemplateFanOut (64).
		overflow := env.do(http.MethodPatch, path, alice, map[string]any{
			"values": []string{"a1", "a2", "a3", "a4", "a5", "a6", "a7", "a8", "a9"},
		})
		if overflow.Status != http.StatusBadRequest {
			t.Fatalf("PATCH fan-out overflow: status = %d, want %d; body = %s", overflow.Status, http.StatusBadRequest, overflow.Body)
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		v := createVariable(t, env, alice, ws.ID, "race_var", []string{"x"})
		path := fmt.Sprintf("/api/v1/workspaces/%d/variables/%d", ws.ID, v.ID)

		const n = 4
		statuses := make(chan int, n)
		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				statuses <- env.do(http.MethodDelete, path, alice, nil).Status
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
}

func createVariable(t *testing.T, env *testEnv, token string, wsID int64, name string, values []string) variableResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/variables", wsID)
	resp := env.do(http.MethodPost, path, token, map[string]any{"name": name, "values": values})
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s (%q): status = %d, want %d; body = %s", path, name, resp.Status, http.StatusCreated, resp.Body)
	}
	var v variableResp
	resp.decodeJSON(t, &v)
	return v
}

func listVariables(t *testing.T, env *testEnv, token string, wsID int64) listVariablesResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/variables", wsID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var data listVariablesResp
	resp.decodeJSON(t, &data)
	return data
}
