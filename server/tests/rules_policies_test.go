package tests

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
	"time"
)

type policyStateResp struct {
	Assigned    bool   `json:"assigned"`
	InheritedOn bool   `json:"inherited_on"`
	Reason      string `json:"reason"`
	ScheduleID  *int64 `json:"schedule_id"`
	Binding     struct {
		Override      string `json:"override"`
		ScheduleID    *int64 `json:"schedule_id"`
		ClearSchedule bool   `json:"clear_schedule"`
	} `json:"binding"`
}

type policyResp struct {
	Groups []struct {
		Group ruleGroupResp   `json:"group"`
		State policyStateResp `json:"state"`
	} `json:"groups"`
	Rules []struct {
		GroupID int64           `json:"group_id"`
		Rule    ruleResp        `json:"rule"`
		State   policyStateResp `json:"state"`
	} `json:"rules"`
	CompiledCount    int    `json:"compiled_count"`
	CompilationError string `json:"compilation_error"`
}

func alwaysOnSchedulePayload(name string) map[string]any {
	return map[string]any{
		"name":     name,
		"timezone": "UTC",
		"windows": []map[string]any{
			{"days": []string{"mon", "tue", "wed", "thu", "fri", "sat", "sun"}, "start": "00:00", "end": "24:00"},
		},
	}
}

func TestPoliciesRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/policies/device-group/1", nil},
		{http.MethodPut, "/api/v1/workspaces/1/rule-groups/1/policy", map[string]any{"clear_schedule": true}},
		{http.MethodPut, "/api/v1/workspaces/1/policies/device-group/1/rule-group/1", map[string]any{"override": "on"}},
		{http.MethodDelete, "/api/v1/workspaces/1/policies/device-group/1/rule-groups/1/descendants", nil},
		{http.MethodPut, "/api/v1/workspaces/1/rules/1/active", map[string]any{"is_active": false}},
		{http.MethodPut, "/api/v1/workspaces/1/rule-groups/1/active", map[string]any{"is_active": false}},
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

func TestPolicyResolutionAndBindings(t *testing.T) {
	t.Run("resolves overrides, schedules, and compilation end to end", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		key := createAPIKey(t, env, alice, ws.ID, dg.ID, "agent")
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, dg.ID)[0]

		sched := createSchedule(t, env, alice, ws.ID, alwaysOnSchedulePayload("AllDay"))
		rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Browsers"})
		rb := pathRuleBody("Chrome", `C:\chrome.exe`)
		rb["group_ids"] = []int64{rg.ID}
		r := createRule(t, env, alice, ws.ID, rb)

		// Initially unbound -> 0 compiled rules.
		p := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		if p.CompiledCount != 0 || p.CompilationError != "" || len(p.Rules) != 1 || p.Rules[0].State.Reason != "Not attached" {
			t.Fatalf("initial policy: %+v", p)
		}

		// Attach rule group on device group with active schedule -> rule becomes Active and compiled.
		putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rg.ID, map[string]any{
			"override":    "on",
			"schedule_id": sched.ID,
		})
		p = getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		if p.CompiledCount != 1 || p.Rules[0].State.Reason != "Active" || p.Rules[0].State.ScheduleID == nil || *p.Rules[0].State.ScheduleID != sched.ID {
			t.Fatalf("after group bind: %+v", p)
		}

		// Device inherits group binding and active rule.
		pd := getPolicy(t, env, alice, ws.ID, "device", dev.ID)
		if pd.CompiledCount != 1 || pd.Rules[0].State.Reason != "Active" {
			t.Fatalf("device inherited policy: %+v", pd)
		}

		// Device overrides rule off -> device compiled count is 0, device group stays 1.
		putBinding(t, env, alice, ws.ID, "device", dev.ID, "rule", r.ID, map[string]any{"override": "off"})
		pd = getPolicy(t, env, alice, ws.ID, "device", dev.ID)
		if pd.CompiledCount != 0 || pd.Rules[0].State.Reason != "Off: device" {
			t.Fatalf("device opt-out policy: %+v", pd)
		}
		if pg := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID); pg.CompiledCount != 1 {
			t.Fatalf("device override leaked into device-group policy: %+v", pg)
		}

		// Reset device override back to inherit -> active again.
		putBinding(t, env, alice, ws.ID, "device", dev.ID, "rule", r.ID, map[string]any{"override": "inherit"})
		pd = getPolicy(t, env, alice, ws.ID, "device", dev.ID)
		if pd.CompiledCount != 1 || pd.Rules[0].State.Binding.Override != "inherit" {
			t.Fatalf("after inherit reset: %+v", pd)
		}

		// Setting clear_schedule=true replaces schedule on binding.
		putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rg.ID, map[string]any{
			"override":       "on",
			"clear_schedule": true,
		})
		pg := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		if !pg.Groups[0].State.Binding.ClearSchedule || pg.Groups[0].State.Binding.ScheduleID != nil || pg.CompiledCount != 1 {
			t.Fatalf("after clear_schedule: %+v", pg.Groups[0].State)
		}
	})

	t.Run("deleting schedule unlinks policy bindings while preserving clear_schedule", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		sched := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Work"))
		rgLinked := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Linked"})
		rgCleared := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Cleared"})

		putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rgLinked.ID, map[string]any{
			"override":    "on",
			"schedule_id": sched.ID,
		})
		putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rgCleared.ID, map[string]any{
			"override":       "on",
			"clear_schedule": true,
		})

		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, sched.ID), alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE /schedules: status = %d; body = %s", resp.Status, resp.Body)
		}

		p := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		for _, g := range p.Groups {
			if g.Group.ID == rgLinked.ID && (g.State.Binding.ScheduleID != nil || g.State.Binding.ClearSchedule) {
				t.Fatalf("linked binding was not unlinked: %+v", g.State.Binding)
			}
			if g.Group.ID == rgCleared.ID && (!g.State.Binding.ClearSchedule || g.State.Binding.ScheduleID != nil) {
				t.Fatalf("cleared binding lost clear_schedule: %+v", g.State.Binding)
			}
		}
	})

	t.Run("rejects invalid bindings and returns 404 for missing or foreign entities", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Apps"})

		badCases := []struct {
			name string
			body map[string]any
		}{
			{"schedule and clear together", map[string]any{"override": "on", "schedule_id": 1, "clear_schedule": true}},
			{"off with schedule", map[string]any{"override": "off", "schedule_id": 1}},
			{"off with clear", map[string]any{"override": "off", "clear_schedule": true}},
			{"inherit with schedule", map[string]any{"override": "inherit", "schedule_id": 1}},
			{"inherit with clear", map[string]any{"override": "inherit", "clear_schedule": true}},
		}
		path := fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d/rule-group/%d", ws.ID, dg.ID, rg.ID)
		for _, tc := range badCases {
			t.Run(tc.name, func(t *testing.T) {
				resp := env.do(http.MethodPut, path, alice, tc.body)
				if resp.Status != http.StatusBadRequest {
					t.Fatalf("PUT binding (%s): status = %d, want %d; body = %s", tc.name, resp.Status, http.StatusBadRequest, resp.Body)
				}
			})
		}

		if resp := env.do(http.MethodPut, path, bob, map[string]any{"override": "on"}); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign binding PUT: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d", ws.ID, dg.ID), bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign policy GET: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})
}

func TestPolicyRuleGroupPolicyAndActiveToggles(t *testing.T) {
	t.Run("sets rule-group policy schedule and toggles activity preserving schedule", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		sched := createSchedule(t, env, alice, ws.ID, validSchedulePayload("Work"))
		rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Apps"})
		rb := pathRuleBody("App", `C:\app.exe`)
		rb["group_ids"] = []int64{rg.ID}
		rb["schedule_id"] = sched.ID
		r := createRule(t, env, alice, ws.ID, rb)

		rgPolicyPath := fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/policy", ws.ID, rg.ID)
		if resp := env.do(http.MethodPut, rgPolicyPath, alice, map[string]any{}); resp.Status != http.StatusBadRequest {
			t.Fatalf("empty group policy: status = %d, want %d", resp.Status, http.StatusBadRequest)
		}
		if resp := env.do(http.MethodPut, rgPolicyPath, alice, map[string]any{"schedule_id": sched.ID}); resp.Status != http.StatusNoContent {
			t.Fatalf("set group policy: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}

		// Toggle active flags off and back on — schedules must remain intact.
		for _, active := range []bool{false, true} {
			if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d/active", ws.ID, r.ID), alice, map[string]any{"is_active": active}); resp.Status != http.StatusNoContent {
				t.Fatalf("toggle rule active=%v: status = %d; body = %s", active, resp.Status, resp.Body)
			}
			if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/active", ws.ID, rg.ID), alice, map[string]any{"is_active": active}); resp.Status != http.StatusNoContent {
				t.Fatalf("toggle group active=%v: status = %d; body = %s", active, resp.Status, resp.Body)
			}

			gotGroup := listRuleGroups(t, env, alice, ws.ID)[0]
			if gotGroup.IsActive != active || gotGroup.ScheduleID == nil || *gotGroup.ScheduleID != sched.ID {
				t.Fatalf("group state after active=%v: %+v", active, gotGroup)
			}
			gotRule := listRules(t, env, alice, ws.ID)[0]
			if gotRule.IsActive != active || gotRule.ScheduleID == nil || *gotRule.ScheduleID != sched.ID {
				t.Fatalf("rule state after active=%v: %+v", active, gotRule)
			}
		}

		// Missing is_active field returns 422.
		if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d/active", ws.ID, r.ID), alice, map[string]any{}); resp.Status != http.StatusUnprocessableEntity {
			t.Fatalf("missing is_active: status = %d, want %d", resp.Status, http.StatusUnprocessableEntity)
		}
	})
}

func TestPolicyResetDescendants(t *testing.T) {
	t.Run("resets only descendants inside subtree and scope", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		key := createAPIKey(t, env, alice, ws.ID, dg.ID, "agent")
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, dg.ID)[0]

		root := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Root"})
		child := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Child", "parent_id": root.ID})
		outside := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Outside"})

		for _, gid := range []int64{root.ID, child.ID, outside.ID} {
			putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", gid, map[string]any{"override": "on"})
			putBinding(t, env, alice, ws.ID, "device", dev.ID, "rule-group", gid, map[string]any{"override": "on"})
		}

		// Reset missing root returns 404.
		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/policies/device/%d/rule-groups/999999/descendants", ws.ID, dev.ID), alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("missing root reset: status = %d, want %d", resp.Status, http.StatusNotFound)
		}

		// Reset device subtree clears child override on device only.
		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/policies/device/%d/rule-groups/%d/descendants", ws.ID, dev.ID, root.ID), alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("device reset: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		pd := getPolicy(t, env, alice, ws.ID, "device", dev.ID)
		for _, g := range pd.Groups {
			if g.Group.ID == child.ID && g.State.Binding.Override != "inherit" {
				t.Fatalf("device child binding not reset: %+v", g.State.Binding)
			}
			if g.Group.ID == root.ID && g.State.Binding.Override != "on" {
				t.Fatalf("device root binding = %+v, want override=on", g.State.Binding)
			}
			if g.Group.ID == outside.ID && g.State.Binding.Override != "on" {
				t.Fatalf("device outside binding = %+v, want override=on", g.State.Binding)
			}
		}
		// Device-group child binding stays untouched.
		pg := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		for _, g := range pg.Groups {
			if g.Group.ID == child.ID && g.State.Binding.Override != "on" {
				t.Fatalf("device-group child binding affected by device reset: %+v", g.State.Binding)
			}
		}

		// Concurrent resets on device-group stay consistent without 500s.
		resetPath := fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d/rule-groups/%d/descendants", ws.ID, dg.ID, root.ID)
		const n = 3
		statuses := make(chan int, n)
		var wg sync.WaitGroup
		for range n {
			wg.Go(func() {
				statuses <- env.do(http.MethodDelete, resetPath, alice, nil).Status
			})
		}
		wg.Wait()
		close(statuses)
		for s := range statuses {
			if s != http.StatusNoContent {
				t.Errorf("concurrent reset: status = %d, want %d", s, http.StatusNoContent)
			}
		}
		pg = getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
		for _, g := range pg.Groups {
			if g.Group.ID == child.ID && g.State.Binding.Override != "inherit" {
				t.Fatalf("device-group child binding not reset: %+v", g.State.Binding)
			}
			if g.Group.ID == outside.ID && g.State.Binding.Override != "on" {
				t.Fatalf("device-group outside binding affected: %+v", g.State.Binding)
			}
		}
	})
}

func getPolicy(t *testing.T, env *testEnv, token string, wsID int64, scope string, id int64) policyResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/policies/%s/%d", wsID, scope, id)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var p policyResp
	resp.decodeJSON(t, &p)
	return p
}

func putBinding(t *testing.T, env *testEnv, token string, wsID int64, scope string, ownerID int64, target string, targetID int64, body map[string]any) {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/policies/%s/%d/%s/%d", wsID, scope, ownerID, target, targetID)
	resp := env.do(http.MethodPut, path, token, body)
	if resp.Status != http.StatusNoContent {
		t.Fatalf("PUT %s (%v): status = %d, want %d; body = %s", path, body, resp.Status, http.StatusNoContent, resp.Body)
	}
}

func TestPolicyDisableIsolationAcrossDeviceGroups(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")

	dgA := createDeviceGroup(t, env, alice, ws.ID, "Office A")
	dgB := createDeviceGroup(t, env, alice, ws.ID, "Office B")
	keyA := createAPIKey(t, env, alice, ws.ID, dgA.ID, "agent-a")
	keyB := createAPIKey(t, env, alice, ws.ID, dgB.ID, "agent-b")
	syncStatuses(t, env, keyA.APIKey, []map[string]any{
		{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
	})
	syncStatuses(t, env, keyB.APIKey, []map[string]any{
		{"device_id": "22222222-2222-2222-2222-222222222222", "status": "online"},
	})
	devA := listDevices(t, env, alice, ws.ID, dgA.ID)[0]
	devB := listDevices(t, env, alice, ws.ID, dgB.ID)[0]

	rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Browsers"})
	rb1 := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb1["group_ids"] = []int64{rg.ID}
	r1 := createRule(t, env, alice, ws.ID, rb1)
	rb2 := pathRuleBody("Firefox", `C:\firefox.exe`)
	rb2["group_ids"] = []int64{rg.ID}
	r2 := createRule(t, env, alice, ws.ID, rb2)

	putBinding(t, env, alice, ws.ID, "device-group", dgA.ID, "rule-group", rg.ID, map[string]any{"override": "on"})
	putBinding(t, env, alice, ws.ID, "device-group", dgB.ID, "rule-group", rg.ID, map[string]any{"override": "on"})

	// Disable r1 on dgA only: dgA/devA lose r1 while r2 and dgB/devB stay active.
	putBinding(t, env, alice, ws.ID, "device-group", dgA.ID, "rule", r1.ID, map[string]any{"override": "off"})

	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r1.ID, "Off: device group", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r2.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devA.ID), r1.ID, "Off: device group", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r1.ID, "Active", 2)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r1.ID, "Active", 2)

	// Disable r2 on devA only: dgA, dgB, and devB keep r2 active.
	putBinding(t, env, alice, ws.ID, "device", devA.ID, "rule", r2.ID, map[string]any{"override": "off"})
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devA.ID), r2.ID, "Off: device", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r2.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r2.ID, "Active", 2)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r2.ID, "Active", 2)

	// Disable entire rule group on dgA: dgB and devB keep both rules active.
	putBinding(t, env, alice, ws.ID, "device-group", dgA.ID, "rule-group", rg.ID, map[string]any{"override": "off"})
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r2.ID, "Off: device group", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r1.ID, "Active", 2)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r2.ID, "Active", 2)
}

func TestPolicyDisableIsolationAcrossWorkspaces(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws1 := createWorkspace(t, env, alice, "WS 1")
	ws2 := createWorkspace(t, env, alice, "WS 2")

	dg1 := createDeviceGroup(t, env, alice, ws1.ID, "Office")
	dg2 := createDeviceGroup(t, env, alice, ws2.ID, "Office")
	rg1 := createRuleGroup(t, env, alice, ws1.ID, map[string]any{"name": "Browsers"})
	rg2 := createRuleGroup(t, env, alice, ws2.ID, map[string]any{"name": "Browsers"})

	rb1 := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb1["group_ids"] = []int64{rg1.ID}
	r1 := createRule(t, env, alice, ws1.ID, rb1)

	rb2 := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb2["group_ids"] = []int64{rg2.ID}
	r2 := createRule(t, env, alice, ws2.ID, rb2)

	putBinding(t, env, alice, ws1.ID, "device-group", dg1.ID, "rule-group", rg1.ID, map[string]any{"override": "on"})
	putBinding(t, env, alice, ws2.ID, "device-group", dg2.ID, "rule-group", rg2.ID, map[string]any{"override": "on"})

	// Cross-workspace active toggle and binding attempts return 404.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d/active", ws2.ID, r1.ID), alice, map[string]any{"is_active": false}); resp.Status != http.StatusNotFound {
		t.Fatalf("cross-workspace rule active toggle: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/active", ws2.ID, rg1.ID), alice, map[string]any{"is_active": false}); resp.Status != http.StatusNotFound {
		t.Fatalf("cross-workspace group active toggle: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d/rule/%d", ws1.ID, dg1.ID, r2.ID), alice, map[string]any{"override": "off"}); resp.Status != http.StatusNotFound {
		t.Fatalf("cross-workspace rule binding: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d/rule-group/%d", ws1.ID, dg1.ID, rg2.ID), alice, map[string]any{"override": "off"}); resp.Status != http.StatusNotFound {
		t.Fatalf("cross-workspace rule-group binding: status = %d, want %d", resp.Status, http.StatusNotFound)
	}

	// Globally disabling r1 in ws1 affects only ws1.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d/active", ws1.ID, r1.ID), alice, map[string]any{"is_active": false}); resp.Status != http.StatusNoContent {
		t.Fatalf("disable r1 in ws1: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws1.ID, "device-group", dg1.ID), r1.ID, "Off: rule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws2.ID, "device-group", dg2.ID), r2.ID, "Active", 1)

	// Re-enable r1, then disable rg1 in ws1: ws2 stays unaffected.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d/active", ws1.ID, r1.ID), alice, map[string]any{"is_active": true}); resp.Status != http.StatusNoContent {
		t.Fatalf("re-enable r1 in ws1: status = %d; body = %s", resp.Status, resp.Body)
	}
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/active", ws1.ID, rg1.ID), alice, map[string]any{"is_active": false}); resp.Status != http.StatusNoContent {
		t.Fatalf("disable rg1 in ws1: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws1.ID, "device-group", dg1.ID), r1.ID, "Off: rule group", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws2.ID, "device-group", dg2.ID), r2.ID, "Active", 1)
}

func TestPolicyDisableSharedRuleAcrossGroups(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")
	dg := createDeviceGroup(t, env, alice, ws.ID, "Office")

	rgA := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Group A"})
	rgB := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Group B"})
	rb := pathRuleBody("Shared", `C:\shared.exe`)
	rb["group_ids"] = []int64{rgA.ID, rgB.ID}
	r := createRule(t, env, alice, ws.ID, rb)

	putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rgA.ID, map[string]any{"override": "on"})
	putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rgB.ID, map[string]any{"override": "on"})

	// Disabling rgA leaves the shared rule compiled once via rgB.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/active", ws.ID, rgA.ID), alice, map[string]any{"is_active": false}); resp.Status != http.StatusNoContent {
		t.Fatalf("disable rgA: status = %d; body = %s", resp.Status, resp.Body)
	}
	p := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
	if p.CompiledCount != 1 {
		t.Fatalf("after disabling rgA: compiled_count = %d, want 1", p.CompiledCount)
	}
	assertRuleInGroupReason(t, p, rgA.ID, r.ID, "Off: rule group")
	assertRuleInGroupReason(t, p, rgB.ID, r.ID, "Active")

	// Disabling the shared rule on dg disables it across both memberships;
	// rgA keeps its global "Off: rule group" reason while rgB becomes "Off: device group".
	putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule", r.ID, map[string]any{"override": "off"})
	p = getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
	if p.CompiledCount != 0 {
		t.Fatalf("after disabling shared rule on dg: compiled_count = %d, want 0", p.CompiledCount)
	}
	assertRuleInGroupReason(t, p, rgA.ID, r.ID, "Off: rule group")
	assertRuleInGroupReason(t, p, rgB.ID, r.ID, "Off: device group")
}

func inactiveSchedulePayload(name string) map[string]any {
	// Pick a weekday that is not today (UTC) so the schedule is always inactive regardless of wall clock time.
	today := strings.ToLower(time.Now().UTC().Format("Mon"))
	otherDay := "mon"
	if today == "mon" {
		otherDay = "tue"
	}
	return map[string]any{
		"name":     name,
		"timezone": "UTC",
		"windows": []map[string]any{
			{"days": []string{otherDay}, "start": "00:00", "end": "00:01"},
		},
	}
}

func TestScheduleIsolationAcrossWorkspaces(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws1 := createWorkspace(t, env, alice, "WS 1")
	ws2 := createWorkspace(t, env, alice, "WS 2")

	// Same schedule name is allowed across workspaces, rejected within the same workspace.
	s1 := createSchedule(t, env, alice, ws1.ID, alwaysOnSchedulePayload("Work"))
	s2 := createSchedule(t, env, alice, ws2.ID, alwaysOnSchedulePayload("Work"))
	if dup := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/schedules", ws1.ID), alice, alwaysOnSchedulePayload("work")); dup.Status != http.StatusConflict {
		t.Fatalf("duplicate schedule name in ws1: status = %d, want %d; body = %s", dup.Status, http.StatusConflict, dup.Body)
	}

	dg1 := createDeviceGroup(t, env, alice, ws1.ID, "Office")
	dg2 := createDeviceGroup(t, env, alice, ws2.ID, "Office")
	key1 := createAPIKey(t, env, alice, ws1.ID, dg1.ID, "agent")
	syncStatuses(t, env, key1.APIKey, []map[string]any{
		{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
	})
	dev1 := listDevices(t, env, alice, ws1.ID, dg1.ID)[0]

	rg1 := createRuleGroup(t, env, alice, ws1.ID, map[string]any{"name": "Browsers"})
	rg2 := createRuleGroup(t, env, alice, ws2.ID, map[string]any{"name": "Browsers"})
	rb1 := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb1["group_ids"] = []int64{rg1.ID}
	r1 := createRule(t, env, alice, ws1.ID, rb1)
	rb2 := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb2["group_ids"] = []int64{rg2.ID}
	r2 := createRule(t, env, alice, ws2.ID, rb2)

	// Cross-workspace schedule references fail with 404 on every endpoint.
	crossCases := []struct {
		name   string
		method string
		path   string
		body   map[string]any
	}{
		{"update rule-group", http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d", ws1.ID, rg1.ID), map[string]any{"name": "Browsers", "schedule_id": s2.ID}},
		{"set rule-group policy", http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/policy", ws1.ID, rg1.ID), map[string]any{"schedule_id": s2.ID}},
		{"create rule", http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/rules", ws1.ID), map[string]any{"name": "X", "collection": "exe", "action": "deny", "condition_type": "path", "condition": map[string]any{"path": map[string]any{"pattern": `C:\x.exe`}}, "schedule_id": s2.ID}},
		{"update rule", http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/rules/%d", ws1.ID, r1.ID), map[string]any{"name": "Chrome", "collection": "exe", "action": "deny", "condition_type": "path", "condition": map[string]any{"path": map[string]any{"pattern": `C:\chrome.exe`}}, "schedule_id": s2.ID}},
		{"bind device-group", http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d/rule-group/%d", ws1.ID, dg1.ID, rg1.ID), map[string]any{"override": "on", "schedule_id": s2.ID}},
		{"bind device rule", http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/policies/device/%d/rule/%d", ws1.ID, dev1.ID, r1.ID), map[string]any{"override": "on", "schedule_id": s2.ID}},
		{"update foreign schedule", http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws1.ID, s2.ID), alwaysOnSchedulePayload("Hijack")},
		{"delete foreign schedule", http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws1.ID, s2.ID), nil},
	}
	for _, tc := range crossCases {
		t.Run(tc.name, func(t *testing.T) {
			resp := env.do(tc.method, tc.path, alice, tc.body)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("%s %s: status = %d, want %d; body = %s", tc.method, tc.path, resp.Status, http.StatusNotFound, resp.Body)
			}
		})
	}

	// Bind each workspace to its own schedule of the same name.
	putBinding(t, env, alice, ws1.ID, "device-group", dg1.ID, "rule-group", rg1.ID, map[string]any{"override": "on", "schedule_id": s1.ID})
	putBinding(t, env, alice, ws2.ID, "device-group", dg2.ID, "rule-group", rg2.ID, map[string]any{"override": "on", "schedule_id": s2.ID})

	// Making ws1's schedule inactive turns off ws1 only; ws2 stays active.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws1.ID, s1.ID), alice, inactiveSchedulePayload("Work")); resp.Status != http.StatusOK {
		t.Fatalf("update ws1 schedule: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws1.ID, "device-group", dg1.ID), r1.ID, "Off: schedule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws2.ID, "device-group", dg2.ID), r2.ID, "Active", 1)

	// Deleting ws1's schedule unlinks ws1 only; ws2 keeps its schedule id.
	if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws1.ID, s1.ID), alice, nil); resp.Status != http.StatusNoContent {
		t.Fatalf("delete ws1 schedule: status = %d; body = %s", resp.Status, resp.Body)
	}
	p1 := getPolicy(t, env, alice, ws1.ID, "device-group", dg1.ID)
	if p1.Groups[0].State.Binding.ScheduleID != nil || p1.CompiledCount != 1 {
		t.Fatalf("ws1 after schedule delete: %+v", p1.Groups[0].State)
	}
	p2 := getPolicy(t, env, alice, ws2.ID, "device-group", dg2.ID)
	if p2.Groups[0].State.Binding.ScheduleID == nil || *p2.Groups[0].State.Binding.ScheduleID != s2.ID || p2.CompiledCount != 1 {
		t.Fatalf("ws2 affected by ws1 schedule delete: %+v", p2.Groups[0].State)
	}
}

func TestScheduleIsolationAcrossDeviceGroups(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")

	dgA := createDeviceGroup(t, env, alice, ws.ID, "Office A")
	dgB := createDeviceGroup(t, env, alice, ws.ID, "Office B")
	keyA := createAPIKey(t, env, alice, ws.ID, dgA.ID, "agent-a")
	keyB := createAPIKey(t, env, alice, ws.ID, dgB.ID, "agent-b")
	syncStatuses(t, env, keyA.APIKey, []map[string]any{
		{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
	})
	syncStatuses(t, env, keyB.APIKey, []map[string]any{
		{"device_id": "22222222-2222-2222-2222-222222222222", "status": "online"},
	})
	devA := listDevices(t, env, alice, ws.ID, dgA.ID)[0]
	devB := listDevices(t, env, alice, ws.ID, dgB.ID)[0]

	activeSched := createSchedule(t, env, alice, ws.ID, alwaysOnSchedulePayload("Always"))
	inactiveSched := createSchedule(t, env, alice, ws.ID, inactiveSchedulePayload("Never"))

	rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Browsers"})
	rb := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb["group_ids"] = []int64{rg.ID}
	r := createRule(t, env, alice, ws.ID, rb)

	// Same rule group gets different schedules on dgA (active) and dgB (inactive).
	putBinding(t, env, alice, ws.ID, "device-group", dgA.ID, "rule-group", rg.ID, map[string]any{"override": "on", "schedule_id": activeSched.ID})
	putBinding(t, env, alice, ws.ID, "device-group", dgB.ID, "rule-group", rg.ID, map[string]any{"override": "on", "schedule_id": inactiveSched.ID})

	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devA.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r.ID, "Off: schedule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r.ID, "Off: schedule", 0)

	// devA clears its schedule to 24/7; dgA, dgB, and devB are unaffected.
	putBinding(t, env, alice, ws.ID, "device", devA.ID, "rule", r.ID, map[string]any{"override": "on", "clear_schedule": true})

	// Editing the shared activeSched to inactive turns off dgA, while devA (clear_schedule) stays active.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, activeSched.ID), alice, inactiveSchedulePayload("Always")); resp.Status != http.StatusOK {
		t.Fatalf("update activeSched: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r.ID, "Off: schedule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devA.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r.ID, "Off: schedule", 0)

	// Deleting activeSched unlinks dgA (runs 24/7), keeps dgB on inactiveSched, and keeps devA on clear_schedule.
	if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/schedules/%d", ws.ID, activeSched.ID), alice, nil); resp.Status != http.StatusNoContent {
		t.Fatalf("delete activeSched: status = %d; body = %s", resp.Status, resp.Body)
	}
	pA := getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID)
	if pA.Groups[0].State.Binding.ScheduleID != nil || pA.CompiledCount != 1 {
		t.Fatalf("dgA after deleting activeSched: %+v", pA.Groups[0].State)
	}
	pB := getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID)
	if pB.Groups[0].State.Binding.ScheduleID == nil || *pB.Groups[0].State.Binding.ScheduleID != inactiveSched.ID || pB.CompiledCount != 0 {
		t.Fatalf("dgB affected by deleting activeSched: %+v", pB.Groups[0].State)
	}
	pDevA := getPolicy(t, env, alice, ws.ID, "device", devA.ID)
	if !pDevA.Rules[0].State.Binding.ClearSchedule || pDevA.CompiledCount != 1 {
		t.Fatalf("devA lost clear_schedule: %+v", pDevA.Rules[0].State)
	}

	// Global schedule on the rule group applies to both device groups unless overridden on a binding.
	if resp := env.do(http.MethodPut, fmt.Sprintf("/api/v1/workspaces/%d/rule-groups/%d/policy", ws.ID, rg.ID), alice, map[string]any{"schedule_id": inactiveSched.ID}); resp.Status != http.StatusNoContent {
		t.Fatalf("set global group schedule: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r.ID, "Off: schedule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r.ID, "Off: schedule", 0)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devA.ID), r.ID, "Active", 1)
}

func TestPolicyCompilationError(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")
	dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
	rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Heavy"})

	_ = createVariable(t, env, alice, ws.ID, "vx", []string{"x0", "x1", "x2", "x3", "x4", "x5", "x6", "x7"})
	_ = createVariable(t, env, alice, ws.ID, "vy", []string{"y0", "y1", "y2", "y3", "y4", "y5", "y6", "y7"})

	// 32 rules * (8 * 8 = 64) = 2048 > MaxDeviceRules (2000).
	var firstRuleID int64
	for i := range 32 {
		rb := pathRuleBody(fmt.Sprintf("R%d", i), fmt.Sprintf(`C:\{{vx}}\{{vy}}\r%d.exe`, i))
		rb["group_ids"] = []int64{rg.ID}
		r := createRule(t, env, alice, ws.ID, rb)
		if i == 0 {
			firstRuleID = r.ID
		}
	}

	putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rg.ID, map[string]any{"override": "on"})

	// GET /policies stays 200 so bindings remain editable, surfacing compilation_error.
	p := getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
	if p.CompiledCount != 0 || p.CompilationError == "" {
		t.Fatalf("expected compiled_count=0 and non-empty compilation_error, got count=%d err=%q", p.CompiledCount, p.CompilationError)
	}

	// Disabling 1 rule drops total to 31 * 64 = 1984 <= 2000 and clears compilation_error.
	putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule", firstRuleID, map[string]any{"override": "off"})
	p = getPolicy(t, env, alice, ws.ID, "device-group", dg.ID)
	if p.CompiledCount != 1984 || p.CompilationError != "" {
		t.Fatalf("after disabling 1 rule: got count=%d err=%q, want 1984 and empty", p.CompiledCount, p.CompilationError)
	}
}

func TestPolicyBindingCleanupOnDelete(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	ws := createWorkspace(t, env, alice, "WS")

	dgA := createDeviceGroup(t, env, alice, ws.ID, "Office A")
	dgB := createDeviceGroup(t, env, alice, ws.ID, "Office B")
	keyA := createAPIKey(t, env, alice, ws.ID, dgA.ID, "agent-a")
	keyB := createAPIKey(t, env, alice, ws.ID, dgB.ID, "agent-b")
	const uuidA = "11111111-1111-1111-1111-111111111111"
	const uuidB = "22222222-2222-2222-2222-222222222222"
	syncStatuses(t, env, keyA.APIKey, []map[string]any{{"device_id": uuidA, "status": "online"}})
	syncStatuses(t, env, keyB.APIKey, []map[string]any{{"device_id": uuidB, "status": "online"}})
	devA := listDevices(t, env, alice, ws.ID, dgA.ID)[0]
	devB := listDevices(t, env, alice, ws.ID, dgB.ID)[0]

	rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Browsers"})
	rb := pathRuleBody("Chrome", `C:\chrome.exe`)
	rb["group_ids"] = []int64{rg.ID}
	r := createRule(t, env, alice, ws.ID, rb)

	putBinding(t, env, alice, ws.ID, "device-group", dgA.ID, "rule-group", rg.ID, map[string]any{"override": "on"})
	putBinding(t, env, alice, ws.ID, "device-group", dgB.ID, "rule-group", rg.ID, map[string]any{"override": "on"})
	putBinding(t, env, alice, ws.ID, "device", devA.ID, "rule", r.ID, map[string]any{"override": "off"})

	// Delete devA: dgA, dgB, and devB remain intact.
	if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, dgA.ID, devA.ID), alice, nil); resp.Status != http.StatusNoContent {
		t.Fatalf("DELETE devA: status = %d; body = %s", resp.Status, resp.Body)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgA.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r.ID, "Active", 1)

	// Re-registering the same UUID gets a fresh device with no leftover override.
	syncStatuses(t, env, keyA.APIKey, []map[string]any{{"device_id": uuidA, "status": "online"}})
	devAReborn := listDevices(t, env, alice, ws.ID, dgA.ID)[0]
	pReborn := getPolicy(t, env, alice, ws.ID, "device", devAReborn.ID)
	if pReborn.CompiledCount != 1 || pReborn.Rules[0].State.Binding.Override != "inherit" || pReborn.Rules[0].State.Reason != "Active" {
		t.Fatalf("re-registered device inherited stale override: %+v", pReborn.Rules[0].State)
	}

	// Delete dgA: dgA policy returns 404, while dgB, devB, and shared rule group/rule stay active.
	if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", ws.ID, dgA.ID), alice, nil); resp.Status != http.StatusNoContent {
		t.Fatalf("DELETE dgA: status = %d; body = %s", resp.Status, resp.Body)
	}
	if resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/policies/device-group/%d", ws.ID, dgA.ID), alice, nil); resp.Status != http.StatusNotFound {
		t.Fatalf("GET deleted dgA policy: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dgB.ID), r.ID, "Active", 1)
	assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device", devB.ID), r.ID, "Active", 1)
}

func TestPolicyTimezones(t *testing.T) {
	zones := []string{"Asia/Tokyo", "Europe/Kyiv", "America/New_York"}

	for _, tz := range zones {
		t.Run(tz, func(t *testing.T) {
			loc, err := time.LoadLocation(tz)
			if err != nil {
				t.Fatalf("load location %s: %v", tz, err)
			}
			now := time.Now().In(loc)
			localDay := strings.ToLower(now.Format("Mon"))
			localHour := now.Hour()

			activeStart := fmt.Sprintf("%02d:00", localHour)
			activeEnd := fmt.Sprintf("%02d:00", localHour+1)
			inactiveHour := (localHour + 6) % 24
			inactiveStart := fmt.Sprintf("%02d:00", inactiveHour)
			inactiveEnd := fmt.Sprintf("%02d:00", inactiveHour+1)

			env := newEnv(t)
			alice := env.loginUser("alice", "alice@example.com")
			ws := createWorkspace(t, env, alice, "WS")
			dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
			rg := createRuleGroup(t, env, alice, ws.ID, map[string]any{"name": "Apps"})
			rb := pathRuleBody("App", `C:\app.exe`)
			rb["group_ids"] = []int64{rg.ID}
			r := createRule(t, env, alice, ws.ID, rb)

			activeSched := createSchedule(t, env, alice, ws.ID, map[string]any{
				"name":     "LocalActive",
				"timezone": tz,
				"windows":  []map[string]any{{"days": []string{localDay}, "start": activeStart, "end": activeEnd}},
			})
			inactiveSched := createSchedule(t, env, alice, ws.ID, map[string]any{
				"name":     "LocalInactive",
				"timezone": tz,
				"windows":  []map[string]any{{"days": []string{localDay}, "start": inactiveStart, "end": inactiveEnd}},
			})

			putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rg.ID, map[string]any{"override": "on", "schedule_id": activeSched.ID})
			assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dg.ID), r.ID, "Active", 1)

			putBinding(t, env, alice, ws.ID, "device-group", dg.ID, "rule-group", rg.ID, map[string]any{"override": "on", "schedule_id": inactiveSched.ID})
			assertRuleReason(t, getPolicy(t, env, alice, ws.ID, "device-group", dg.ID), r.ID, "Off: schedule", 0)
		})
	}
}

func assertRuleReason(t *testing.T, p policyResp, ruleID int64, wantReason string, wantCompiled int) {
	t.Helper()
	if p.CompiledCount != wantCompiled {
		t.Fatalf("compiled_count = %d, want %d; policy = %+v", p.CompiledCount, wantCompiled, p)
	}
	for _, entry := range p.Rules {
		if entry.Rule.ID == ruleID {
			if entry.State.Reason != wantReason {
				t.Fatalf("rule %d reason = %q, want %q", ruleID, entry.State.Reason, wantReason)
			}
			return
		}
	}
	t.Fatalf("rule %d not found in policy: %+v", ruleID, p.Rules)
}

func assertRuleInGroupReason(t *testing.T, p policyResp, groupID, ruleID int64, wantReason string) {
	t.Helper()
	for _, entry := range p.Rules {
		if entry.GroupID == groupID && entry.Rule.ID == ruleID {
			if entry.State.Reason != wantReason {
				t.Fatalf("rule %d in group %d reason = %q, want %q", ruleID, groupID, entry.State.Reason, wantReason)
			}
			return
		}
	}
	t.Fatalf("rule %d in group %d not found in policy: %+v", ruleID, groupID, p.Rules)
}
