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

type ruleGroupResp struct {
	ID            int64     `json:"id"`
	WorkspaceID   int64     `json:"workspace_id"`
	ParentID      *int64    `json:"parent_id"`
	ScheduleID    *int64    `json:"schedule_id"`
	ClearSchedule bool      `json:"clear_schedule"`
	Name          string    `json:"name"`
	IsActive      bool      `json:"is_active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func TestRuleGroupsRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/rule-groups", nil},
		{http.MethodPost, "/api/v1/workspaces/1/rule-groups", map[string]any{"name": "Browsers"}},
		{http.MethodPatch, "/api/v1/workspaces/1/rule-groups/1", map[string]any{"name": "Browsers"}},
		{http.MethodDelete, "/api/v1/workspaces/1/rule-groups/1", nil},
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

func TestRuleGroupsList(t *testing.T) {
	t.Run("empty list returns json array", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", ws.ID), alice, nil)
		if resp.Status != http.StatusOK || strings.TrimSpace(string(resp.Body)) != "[]" {
			t.Fatalf("GET empty rule-groups: status = %d body = %s, want 200 []", resp.Status, resp.Body)
		}
	})

	t.Run("isolates groups between workspaces and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		g1 := createRuleGroup(t, env, alice, ws1.ID, map[string]any{"name": "G1"})
		_ = createRuleGroup(t, env, alice, ws2.ID, map[string]any{"name": "G2"})

		list := listRuleGroups(t, env, alice, ws1.ID)
		if len(list) != 1 || list[0].ID != g1.ID {
			t.Fatalf("GET /workspaces/%d/rule-groups: got %+v, want only %+v", ws1.ID, list, g1)
		}

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", wsID), alice, nil)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("GET /workspaces/%d/rule-groups: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})
}

func TestRuleGroupsCreate(t *testing.T) {
	t.Run("defaults to active and supports inline, existing, and 24/7 schedules", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		withNew := createRuleGroup(t, env, alice, ws.ID, map[string]any{
			"name":     "  School  ",
			"schedule": validSchedulePayload("Morning"),
		})
		if withNew.Name != "School" || !withNew.IsActive || withNew.ScheduleID == nil || withNew.ClearSchedule {
			t.Fatalf("unexpected group with inline schedule: %+v", withNew)
		}

		withExisting := createRuleGroup(t, env, alice, ws.ID, map[string]any{
			"name":        "Child",
			"parent_id":   withNew.ID,
			"is_active":   false,
			"schedule_id": *withNew.ScheduleID,
		})
		if withExisting.IsActive || withExisting.ParentID == nil || *withExisting.ParentID != withNew.ID || withExisting.ScheduleID == nil || *withExisting.ScheduleID != *withNew.ScheduleID {
			t.Fatalf("unexpected child group: %+v", withExisting)
		}

		alwaysOn := createRuleGroup(t, env, alice, ws.ID, map[string]any{
			"name":           "Always",
			"clear_schedule": true,
		})
		if !alwaysOn.ClearSchedule || alwaysOn.ScheduleID != nil {
			t.Fatalf("unexpected always-on group: %+v", alwaysOn)
		}
	})

	t.Run("enforces max nesting depth", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		var parentID int64
		for level := 1; level <= domain.MaxRuleGroupDepth; level++ {
			body := map[string]any{"name": fmt.Sprintf("L%d", level)}
			if parentID != 0 {
				body["parent_id"] = parentID
			}
			g := createRuleGroup(t, env, alice, ws.ID, body)
			parentID = g.ID
		}

		tooDeep := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", ws.ID), alice, map[string]any{
			"name":      "TooDeep",
			"parent_id": parentID,
		})
		if tooDeep.Status != http.StatusBadRequest {
			t.Fatalf("depth %d: status = %d, want %d; body = %s", domain.MaxRuleGroupDepth+1, tooDeep.Status, http.StatusBadRequest, tooDeep.Body)
		}
	})

	invalidCases := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "empty name", raw: `{"name":""}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "whitespace name", raw: `{"name":"   "}`, wantStatus: http.StatusBadRequest},
		{name: "too long name", raw: fmt.Sprintf(`{"name":%q}`, strings.Repeat("ж", domain.MaxRuleGroupNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
		{name: "invalid icon collection", raw: `{"name":"G","icon":{"collection":"lucide","name":"home"}}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "conflicting schedule_id and clear_schedule", raw: `{"name":"G","schedule_id":1,"clear_schedule":true}`, wantStatus: http.StatusBadRequest},
		{name: "conflicting schedule_id and inline schedule", raw: `{"name":"G","schedule_id":1,"schedule":{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}}`, wantStatus: http.StatusBadRequest},
		{name: "conflicting clear_schedule and inline schedule", raw: `{"name":"G","clear_schedule":true,"schedule":{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}}`, wantStatus: http.StatusBadRequest},
		{name: "invalid inline schedule timezone", raw: `{"name":"G","schedule":{"name":"S","timezone":"Mars/Phobos","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}}`, wantStatus: http.StatusBadRequest},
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
			resp := env.doRaw(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", ws.ID), headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /rule-groups (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("missing or foreign parent_id and schedule_id return 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		bobWS := createWorkspace(t, env, bob, "Bob WS")
		bobGroup := createRuleGroup(t, env, bob, bobWS.ID, map[string]any{"name": "BobG"})
		bobSched := createSchedule(t, env, bob, bobWS.ID, validSchedulePayload("BobS"))

		for _, tc := range []struct {
			name string
			body map[string]any
		}{
			{"missing parent", map[string]any{"name": "G", "parent_id": 999999}},
			{"foreign parent", map[string]any{"name": "G", "parent_id": bobGroup.ID}},
			{"missing schedule", map[string]any{"name": "G", "schedule_id": 999999}},
			{"foreign schedule", map[string]any{"name": "G", "schedule_id": bobSched.ID}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				resp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", ws.ID), alice, tc.body)
				if resp.Status != http.StatusNotFound {
					t.Fatalf("POST /rule-groups (%s): status = %d, want %d; body = %s", tc.name, resp.Status, http.StatusNotFound, resp.Body)
				}
			})
		}
	})
}

func TestRuleGroupsUpdate(t *testing.T) {
	t.Run("rename preserves activity and schedule, clear and inherit switch schedule state", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		sched := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Morning"))

		g := createRuleGroup(t, env, alice, ws.ID, map[string]any{
			"name":        "Initial",
			"is_active":   false,
			"schedule_id": sched.ID,
		})
		path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws.ID, g.ID)

		// Rename without is_active or schedule keeps both.
		resp := env.do(http.MethodPatch, path, alice, map[string]any{"name": "Renamed"})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH rename: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		var updated ruleGroupResp
		resp.decodeJSON(t, &updated)
		if updated.Name != "Renamed" || updated.IsActive || updated.ScheduleID == nil || *updated.ScheduleID != sched.ID {
			t.Fatalf("PATCH rename lost state: %+v", updated)
		}

		// clear_schedule=true switches to 24/7.
		resp = env.do(http.MethodPatch, path, alice, map[string]any{"name": "Renamed", "clear_schedule": true})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH clear_schedule=true: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		var cleared ruleGroupResp
		resp.decodeJSON(t, &cleared)
		if !cleared.ClearSchedule || cleared.ScheduleID != nil {
			t.Fatalf("expected 24/7 schedule, got %+v", cleared)
		}

		// clear_schedule=false returns to inherit.
		resp = env.do(http.MethodPatch, path, alice, map[string]any{"name": "Renamed", "clear_schedule": false})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH clear_schedule=false: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		var inherited ruleGroupResp
		resp.decodeJSON(t, &inherited)
		if inherited.ClearSchedule || inherited.ScheduleID != nil {
			t.Fatalf("expected inherited schedule, got %+v", inherited)
		}
	})

	t.Run("rejects self-parent and moving group inside own descendant", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		parent := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Parent"})
		child := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Child", "parent_id": parent.ID})
		path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws.ID, parent.ID)

		if resp := env.do(http.MethodPatch, path, alice, map[string]any{"name": "Parent", "parent_id": parent.ID}); resp.Status != http.StatusBadRequest {
			t.Fatalf("self parent: status = %d, want %d; body = %s", resp.Status, http.StatusBadRequest, resp.Body)
		}
		if resp := env.do(http.MethodPatch, path, alice, map[string]any{"name": "Parent", "parent_id": child.ID}); resp.Status != http.StatusBadRequest {
			t.Fatalf("descendant parent: status = %d, want %d; body = %s", resp.Status, http.StatusBadRequest, resp.Body)
		}
	})

	t.Run("missing or foreign group returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "G"})

		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws.ID, g.ID), bob, map[string]any{"name": "Hijack"}); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign PATCH: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/999999", ws.ID), alice, map[string]any{"name": "Ghost"}); resp.Status != http.StatusNotFound {
			t.Fatalf("missing PATCH: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})
}

func TestRuleGroupsDelete(t *testing.T) {
	t.Run("deletes group and subsequent delete returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Temp"})
		path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws.ID, g.ID)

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
		g := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Race"})
		path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws.ID, g.ID)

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

func createRuleGroup(t *testing.T, env *testEnv, token string, wsID int64, body map[string]any) ruleGroupResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", wsID)
	resp := env.do(http.MethodPost, path, token, body)
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s (%v): status = %d, want %d; body = %s", path, body, resp.Status, http.StatusCreated, resp.Body)
	}
	var g ruleGroupResp
	resp.decodeJSON(t, &g)
	return g
}

func listRuleGroups(t *testing.T, env *testEnv, token string, wsID int64) []ruleGroupResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups", wsID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var list []ruleGroupResp
	resp.decodeJSON(t, &list)
	return list
}
