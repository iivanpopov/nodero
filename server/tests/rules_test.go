package tests

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

const testValidSHA256 = "0xE3B0C44298FC1C149AFBF4C8996FB92427AE41E4649B934CA495991B7852B855"

type ruleResp struct {
	ID             int64   `json:"id"`
	WorkspaceID    int64   `json:"workspace_id"`
	Name           string  `json:"name"`
	IsActive       bool    `json:"is_active"`
	Collection     string  `json:"collection"`
	Action         string  `json:"action"`
	ConditionType  string  `json:"condition_type"`
	ScheduleID     *int64  `json:"schedule_id"`
	ClearSchedule  bool    `json:"clear_schedule"`
	UserOrGroupSID string  `json:"user_or_group_sid"`
	GroupIDs       []int64 `json:"group_ids"`
}

func pathRuleBody(name, pattern string) map[string]any {
	return map[string]any{
		"name":           name,
		"collection":     "exe",
		"action":         "deny",
		"condition_type": "path",
		"condition":      map[string]any{"path": map[string]any{"pattern": pattern}},
	}
}

func TestRulesRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/rules", nil},
		{http.MethodPost, "/api/v1/workspaces/1/rules", pathRuleBody("R", `C:\a.exe`)},
		{http.MethodPatch, "/api/v1/workspaces/1/rules/1", pathRuleBody("R", `C:\a.exe`)},
		{http.MethodDelete, "/api/v1/workspaces/1/rules/1", nil},
		{http.MethodPost, "/api/v1/workspaces/1/rules/preview", pathRuleBody("R", `C:\a.exe`)},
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

func TestRulesList(t *testing.T) {
	t.Run("empty list returns json array and isolates workspaces", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		emptyResp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws1.ID), alice, nil)
		if emptyResp.Status != http.StatusOK || strings.TrimSpace(string(emptyResp.Body)) != "[]" {
			t.Fatalf("GET empty rules: status = %d body = %s, want 200 []", emptyResp.Status, emptyResp.Body)
		}

		r1 := createRule(t, env, alice, ws1.ID, pathRuleBody("R1", `C:\a.exe`))
		_ = createRule(t, env, alice, ws2.ID, pathRuleBody("R2", `C:\b.exe`))

		list := listRules(t, env, alice, ws1.ID)
		if len(list) != 1 || list[0].ID != r1.ID {
			t.Fatalf("GET /workspaces/%d/rules: got %+v, want only %+v", ws1.ID, list, r1)
		}

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/rules", wsID), alice, nil)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("GET /workspaces/%d/rules: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})
}

func TestRulesCreate(t *testing.T) {
	t.Run("creates path, hash, and publisher rules with groups and schedules", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Apps"})
		_ = createVariable(t, env, alice, ws.ID, "browser", []string{"chrome.exe"})

		pathBody := pathRuleBody("Browser", `{{local_appdata}}\{{browser}}`)
		pathBody["group_ids"] = []int64{g.ID}
		pathBody["schedule"] = validSchedulePayload("Morning")
		rPath := createRule(t, env, alice, ws.ID, pathBody)
		if !rPath.IsActive || rPath.ScheduleID == nil || len(rPath.GroupIDs) != 1 || rPath.GroupIDs[0] != g.ID {
			t.Fatalf("unexpected path rule: %+v", rPath)
		}

		rHash := createRule(t, env, alice, ws.ID, map[string]any{
			"name":           "Hash",
			"collection":     "exe",
			"action":         "allow",
			"condition_type": "hash",
			"is_active":      false,
			"clear_schedule": true,
			"condition": map[string]any{
				"hash": map[string]any{
					"algorithm":   "SHA256",
					"hash":        testValidSHA256,
					"file_name":   "tool.exe",
					"file_length": 42,
				},
			},
		})
		if rHash.IsActive || !rHash.ClearSchedule || rHash.ScheduleID != nil {
			t.Fatalf("unexpected hash rule: %+v", rHash)
		}

		rPub := createRule(t, env, alice, ws.ID, map[string]any{
			"name":           "StoreApp",
			"collection":     "appx",
			"action":         "deny",
			"condition_type": "publisher",
			"condition": map[string]any{
				"publisher": map[string]any{
					"publisher":   "O=EXAMPLE, C=US",
					"product":     "*",
					"binary":      "*",
					"min_version": "0.0.0.0",
					"max_version": "*",
				},
			},
		})
		if rPub.Collection != "appx" || rPub.ConditionType != "publisher" {
			t.Fatalf("unexpected publisher rule: %+v", rPub)
		}
	})

	invalidCases := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "empty name", raw: `{"name":"","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}}}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "invalid collection", raw: `{"name":"R","collection":"dll","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}}}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "invalid action", raw: `{"name":"R","collection":"exe","action":"warn","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}}}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "appx with path condition", raw: `{"name":"R","collection":"appx","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}}}`, wantStatus: http.StatusBadRequest},
		{name: "raw percent env", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"%WINDIR%\\a.exe"}}}`, wantStatus: http.StatusBadRequest},
		{name: "unknown variable", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\{{missing}}.exe"}}}`, wantStatus: http.StatusBadRequest},
		{name: "short sha256 hash", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"hash","condition":{"hash":{"algorithm":"SHA256","hash":"0xAA","file_name":"a.exe","file_length":10}}}`, wantStatus: http.StatusBadRequest},
		{name: "invalid sid", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}},"user_or_group_sid":"bad-sid"}`, wantStatus: http.StatusBadRequest},
		{name: "non-positive group id", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}},"group_ids":[0]}`, wantStatus: http.StatusBadRequest},
		{name: "missing group id", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}},"group_ids":[999999]}`, wantStatus: http.StatusBadRequest},
		{name: "conflicting schedule fields", raw: `{"name":"R","collection":"exe","action":"deny","condition_type":"path","condition":{"path":{"pattern":"C:\\a.exe"}},"schedule_id":1,"clear_schedule":true}`, wantStatus: http.StatusBadRequest},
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
			resp := env.doRaw(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /rules (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("rolls back inline schedule when rule creation fails", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		body := pathRuleBody("BadRule", `C:\{{missing}}.exe`)
		body["schedule"] = validSchedulePayload("RollbackCreate")
		resp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), alice, body)
		if resp.Status != http.StatusBadRequest {
			t.Fatalf("POST /rules: status = %d, want %d; body = %s", resp.Status, http.StatusBadRequest, resp.Body)
		}
		if schedules := listSchedules(t, env, alice, ws.ID); len(schedules) != 0 {
			t.Fatalf("expected inline schedule rollback, got %+v", schedules)
		}
	})
}

func TestRulesUpdate(t *testing.T) {
	t.Run("preserves schedule on deactivate, replaces with inline, clears, and inherits", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		sched := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Morning"))

		body := pathRuleBody("App", `C:\app.exe`)
		body["schedule_id"] = sched.ID
		r := createRule(t, env, alice, ws.ID, body)
		path := fmt.Sprintf("/api/v1/workspaces/%d/rules/%d", ws.ID, r.ID)

		// Deactivating without schedule fields keeps the schedule.
		deact := pathRuleBody("App", `C:\app.exe`)
		deact["is_active"] = false
		resp := env.do(http.MethodPatch, path, alice, deact)
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH deactivate: status = %d; body = %s", resp.Status, resp.Body)
		}
		var r1 ruleResp
		resp.decodeJSON(t, &r1)
		if r1.IsActive || r1.ScheduleID == nil || *r1.ScheduleID != sched.ID {
			t.Fatalf("deactivate lost schedule: %+v", r1)
		}

		// Inline schedule creates a separate schedule.
		withNew := pathRuleBody("App", `C:\app.exe`)
		withNew["schedule"] = validSchedulePayload("Afternoon")
		resp = env.do(http.MethodPatch, path, alice, withNew)
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH new schedule: status = %d; body = %s", resp.Status, resp.Body)
		}
		var r2 ruleResp
		resp.decodeJSON(t, &r2)
		if r2.ScheduleID == nil || *r2.ScheduleID == sched.ID {
			t.Fatalf("expected separate schedule, got %+v", r2)
		}

		// clear_schedule=true switches to 24/7.
		always := pathRuleBody("App", `C:\app.exe`)
		always["clear_schedule"] = true
		resp = env.do(http.MethodPatch, path, alice, always)
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH clear_schedule=true: status = %d; body = %s", resp.Status, resp.Body)
		}
		var r3 ruleResp
		resp.decodeJSON(t, &r3)
		if !r3.ClearSchedule || r3.ScheduleID != nil {
			t.Fatalf("expected 24/7 schedule, got %+v", r3)
		}

		// clear_schedule=false returns to inheritance.
		inherit := pathRuleBody("App", `C:\app.exe`)
		inherit["clear_schedule"] = false
		resp = env.do(http.MethodPatch, path, alice, inherit)
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH clear_schedule=false: status = %d; body = %s", resp.Status, resp.Body)
		}
		var r4 ruleResp
		resp.decodeJSON(t, &r4)
		if r4.ClearSchedule || r4.ScheduleID != nil {
			t.Fatalf("expected inherited schedule, got %+v", r4)
		}
	})

	t.Run("rolls back inline schedule when updating missing rule", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		body := pathRuleBody("Ghost", `C:\ghost.exe`)
		body["schedule"] = validSchedulePayload("Rollback")
		resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/rules/999999", ws.ID), alice, body)
		if resp.Status != http.StatusNotFound {
			t.Fatalf("PATCH missing rule: status = %d, want %d; body = %s", resp.Status, http.StatusNotFound, resp.Body)
		}
		if schedules := listSchedules(t, env, alice, ws.ID); len(schedules) != 0 {
			t.Fatalf("expected inline schedule rollback, got %+v", schedules)
		}
	})
}

func TestRulesDelete(t *testing.T) {
	t.Run("deletes rule, isolates across users, and subsequent delete returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		r := createRule(t, env, alice, ws.ID, pathRuleBody("Temp", `C:\a.exe`))
		path := fmt.Sprintf("/api/v1/workspaces/%d/rules/%d", ws.ID, r.ID)

		if resp := env.do(http.MethodDelete, path, bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign DELETE: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		r := createRule(t, env, alice, ws.ID, pathRuleBody("Race", `C:\a.exe`))
		path := fmt.Sprintf("/api/v1/workspaces/%d/rules/%d", ws.ID, r.ID)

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

func TestRulesPreview(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")
	_ = createVariable(t, env, alice, ws.ID, "app", []string{"alpha", "beta"})

	path := fmt.Sprintf("/api/v1/workspaces/%d/rules/preview", ws.ID)
	resp := env.do(http.MethodPost, path, alice, map[string]any{
		"collection":     "exe",
		"action":         "deny",
		"condition_type": "path",
		"condition":      map[string]any{"path": map[string]any{"pattern": `{{program_files}}\{{app}}\{{app}}.exe`}},
	})
	if resp.Status != http.StatusOK {
		t.Fatalf("POST /rules/preview: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
	}

	var preview struct {
		Count    int `json:"count"`
		MaxCount int `json:"max_count"`
		Rules    []struct {
			Condition struct {
				Path struct {
					Pattern string `json:"pattern"`
				} `json:"path"`
			} `json:"condition"`
		} `json:"rules"`
	}
	resp.decodeJSON(t, &preview)
	if preview.Count != 2 || preview.MaxCount != 64 || len(preview.Rules) != 2 {
		t.Fatalf("unexpected preview: %+v", preview)
	}
	if preview.Rules[0].Condition.Path.Pattern != `%PROGRAMFILES%\alpha\alpha.exe` {
		t.Fatalf("unexpected preview[0]: %q", preview.Rules[0].Condition.Path.Pattern)
	}

	bad := env.do(http.MethodPost, path, alice, map[string]any{
		"collection":     "exe",
		"action":         "deny",
		"condition_type": "path",
		"condition":      map[string]any{"path": map[string]any{"pattern": `C:\{{missing}}.exe`}},
	})
	if bad.Status != http.StatusBadRequest {
		t.Fatalf("POST /rules/preview (missing var): status = %d, want %d; body = %s", bad.Status, http.StatusBadRequest, bad.Body)
	}
}

func createRule(t *testing.T, env *testEnv, token string, wsID int64, body map[string]any) ruleResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/rules", wsID)
	resp := env.do(http.MethodPost, path, token, body)
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusCreated, resp.Body)
	}
	var r ruleResp
	resp.decodeJSON(t, &r)
	return r
}

func listRules(t *testing.T, env *testEnv, token string, wsID int64) []ruleResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/rules", wsID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var list []ruleResp
	resp.decodeJSON(t, &list)
	return list
}
