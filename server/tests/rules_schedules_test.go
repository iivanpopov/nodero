package tests

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"

	"server/internal/core/domain"
)

type scheduleResp struct {
	ID       int64                   `json:"id"`
	Name     string                  `json:"name"`
	Timezone string                  `json:"timezone"`
	Windows  []domain.ScheduleWindow `json:"windows"`
}

func validSchedulePayload(name string) map[string]any {
	return map[string]any{
		"name":     name,
		"timezone": "UTC",
		"windows": []map[string]any{
			{"days": []string{"mon", "wed", "fri"}, "start": "08:00", "end": "18:00"},
		},
	}
}

func TestSchedulesRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/schedules", nil},
		{http.MethodPost, "/api/v1/workspaces/1/schedules", validSchedulePayload("Work")},
		{http.MethodPut, "/api/v1/workspaces/1/schedules/1", validSchedulePayload("Work")},
		{http.MethodDelete, "/api/v1/workspaces/1/schedules/1", nil},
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

func TestSchedulesList(t *testing.T) {
	t.Run("empty list returns json array", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/schedules", ws.ID), alice, nil)
		if resp.Status != http.StatusOK || strings.TrimSpace(string(resp.Body)) != "[]" {
			t.Fatalf("GET empty schedules: status = %d body = %s, want 200 []", resp.Status, resp.Body)
		}
	})

	t.Run("isolates schedules across workspaces and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		s1 := createSchedule(t, env, alice, ws1.ID, validSchedulePayload("S1"))
		_ = createSchedule(t, env, alice, ws2.ID, validSchedulePayload("S2"))

		list := listSchedules(t, env, alice, ws1.ID)
		if len(list) != 1 || list[0].ID != s1.ID {
			t.Fatalf("GET /workspaces/%d/schedules: got %+v, want only %+v", ws1.ID, list, s1)
		}

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/schedules", wsID), alice, nil)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("GET /workspaces/%d/schedules: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})
}

func TestSchedulesCreate(t *testing.T) {
	t.Run("trims name and accepts 24:00 end and IANA timezone", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		s := createSchedule(t, env, alice, ws.ID, map[string]any{
			"name":     "  Evening  ",
			"timezone": "Europe/Kyiv",
			"windows": []map[string]any{
				{"days": []string{"sat", "sun"}, "start": "18:00", "end": "24:00"},
			},
		})
		if s.ID == 0 || s.Name != "Evening" || s.Timezone != "Europe/Kyiv" || len(s.Windows) != 1 || s.Windows[0].End != "24:00" {
			t.Fatalf("POST /schedules: unexpected %+v", s)
		}
	})

	invalidCases := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "empty name", raw: `{"name":"","timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "whitespace name", raw: `{"name":"   ","timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "too long name", raw: fmt.Sprintf(`{"name":%q,"timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}`, strings.Repeat("a", domain.MaxScheduleNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
		{name: "local timezone rejected", raw: `{"name":"S","timezone":"Local","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "unknown timezone", raw: `{"name":"S","timezone":"Mars/Phobos","windows":[{"days":["mon"],"start":"08:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "empty windows", raw: `{"name":"S","timezone":"UTC","windows":[]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "invalid weekday", raw: `{"name":"S","timezone":"UTC","windows":[{"days":["funday"],"start":"08:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "start equals end", raw: `{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"12:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "start after end", raw: `{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"18:00","end":"08:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "bad time format", raw: `{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"8:00","end":"12:00"}]}`, wantStatus: http.StatusBadRequest},
		{name: "overlapping windows on same day", raw: `{"name":"S","timezone":"UTC","windows":[{"days":["mon"],"start":"08:00","end":"12:00"},{"days":["mon"],"start":"11:00","end":"14:00"}]}`, wantStatus: http.StatusBadRequest},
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
			resp := env.doRaw(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/schedules", ws.ID), headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /schedules (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}
}

func TestSchedulesUpdate(t *testing.T) {
	t.Run("updates schedule fields", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		s := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Old"))

		path := fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, s.ID)
		resp := env.do(http.MethodPut, path, alice, map[string]any{
			"name":     "New",
			"timezone": "America/New_York",
			"windows":  []map[string]any{{"days": []string{"tue"}, "start": "09:00", "end": "17:00"}},
		})
		if resp.Status != http.StatusOK {
			t.Fatalf("PUT /schedules: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		var updated scheduleResp
		resp.decodeJSON(t, &updated)
		if updated.ID != s.ID || updated.Name != "New" || updated.Timezone != "America/New_York" {
			t.Fatalf("PUT /schedules: unexpected %+v", updated)
		}

		list := listSchedules(t, env, alice, ws.ID)
		if len(list) != 1 || list[0].Name != "New" || list[0].Timezone != "America/New_York" {
			t.Fatalf("GET /schedules after PUT: got %+v", list)
		}
	})

	t.Run("missing or foreign schedule returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		s := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Mine"))

		if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, s.ID), bob, validSchedulePayload("Hijack")); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign PUT: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/schedules/999999", ws.ID), alice, validSchedulePayload("Ghost")); resp.Status != http.StatusNotFound {
			t.Fatalf("missing PUT: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})
}

func TestSchedulesDelete(t *testing.T) {
	t.Run("unlinks from rule groups and rules while preserving clear_schedule", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		sched := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Work"))

		linkedGroup := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Linked", "schedule_id": sched.ID})
		clearedGroup := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Cleared", "clear_schedule": true})

		linkedRuleResp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), alice, map[string]any{
			"name":           "LinkedRule",
			"collection":     "exe",
			"action":         "deny",
			"condition_type": "path",
			"condition":      map[string]any{"path": map[string]any{"pattern": `C:\a.exe`}},
			"schedule_id":    sched.ID,
		})
		if linkedRuleResp.Status != http.StatusCreated {
			t.Fatalf("POST linked rule: status = %d; body = %s", linkedRuleResp.Status, linkedRuleResp.Body)
		}

		clearedRuleResp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), alice, map[string]any{
			"name":           "ClearedRule",
			"collection":     "exe",
			"action":         "deny",
			"condition_type": "path",
			"condition":      map[string]any{"path": map[string]any{"pattern": `C:\b.exe`}},
			"clear_schedule": true,
		})
		if clearedRuleResp.Status != http.StatusCreated {
			t.Fatalf("POST cleared rule: status = %d; body = %s", clearedRuleResp.Status, clearedRuleResp.Body)
		}

		delPath := fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, sched.ID)
		if resp := env.do(http.MethodDelete, delPath, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE /schedules: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		if resp := env.do(http.MethodDelete, delPath, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE /schedules: status = %d, want %d", resp.Status, http.StatusNotFound)
		}

		for _, g := range listRuleGroups(t, env, alice, ws.ID) {
			if g.ID == linkedGroup.ID && (g.ScheduleID != nil || g.ClearSchedule) {
				t.Fatalf("linked group was not unlinked: %+v", g)
			}
			if g.ID == clearedGroup.ID && (!g.ClearSchedule || g.ScheduleID != nil) {
				t.Fatalf("cleared group lost clear_schedule: %+v", g)
			}
		}

		rulesResp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws.ID), alice, nil)
		if rulesResp.Status != http.StatusOK {
			t.Fatalf("GET /rules: status = %d; body = %s", rulesResp.Status, rulesResp.Body)
		}
		var rules []struct {
			Name          string `json:"name"`
			ScheduleID    *int64 `json:"schedule_id"`
			ClearSchedule bool   `json:"clear_schedule"`
		}
		rulesResp.decodeJSON(t, &rules)
		for _, r := range rules {
			if r.Name == "LinkedRule" && (r.ScheduleID != nil || r.ClearSchedule) {
				t.Fatalf("linked rule was not unlinked: %+v", r)
			}
			if r.Name == "ClearedRule" && (!r.ClearSchedule || r.ScheduleID != nil) {
				t.Fatalf("cleared rule lost clear_schedule: %+v", r)
			}
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		s := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Race"))
		path := fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, s.ID)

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

func createSchedule(t *testing.T, env *testEnv, token string, wsID int64, body map[string]any) scheduleResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/schedules", wsID)
	resp := env.do(http.MethodPost, path, token, body)
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s (%v): status = %d, want %d; body = %s", path, body, resp.Status, http.StatusCreated, resp.Body)
	}
	var s scheduleResp
	resp.decodeJSON(t, &s)
	return s
}

func listSchedules(t *testing.T, env *testEnv, token string, wsID int64) []scheduleResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/schedules", wsID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var list []scheduleResp
	resp.decodeJSON(t, &list)
	return list
}
