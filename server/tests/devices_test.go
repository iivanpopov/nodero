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

type deviceResp struct {
	ID              int64               `json:"id"`
	DeviceGroupID   int64               `json:"device_group_id"`
	DeviceID        string              `json:"device_id"`
	Note            string              `json:"note"`
	Status          domain.DeviceStatus `json:"status"`
	LastHeartbeatAt *time.Time          `json:"last_heartbeat_at"`
	CreatedAt       time.Time           `json:"created_at"`
}

func TestDevicesRequireAuth(t *testing.T) {
	env := newEnv(t)

	sessionRoutes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/device-groups/1/devices", nil},
		{http.MethodPatch, "/api/v1/workspaces/1/device-groups/1/devices/1", map[string]any{"note": "pc"}},
		{http.MethodDelete, "/api/v1/workspaces/1/device-groups/1/devices/1", nil},
	}
	for _, rt := range sessionRoutes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			if resp := env.do(rt.method, rt.path, "", rt.body); resp.Status != http.StatusUnauthorized {
				t.Fatalf("no token: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
			}
			if resp := env.do(rt.method, rt.path, "invalid-token", rt.body); resp.Status != http.StatusUnauthorized {
				t.Fatalf("bad token: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
			}
		})
	}

	t.Run("PATCH /api/v1/devices/statuses", func(t *testing.T) {
		body := map[string]any{"devices": []any{}}
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", "", body); resp.Status != http.StatusUnauthorized {
			t.Fatalf("no api key: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
		}
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", "ndr_invalid", body); resp.Status != http.StatusUnauthorized {
			t.Fatalf("bad api key: status = %d, want %d; body = %s", resp.Status, http.StatusUnauthorized, resp.Body)
		}
	})
}

func TestDevicesSyncStatuses(t *testing.T) {
	t.Run("registers devices, deduplicates batch keeping last status, and updates status", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")

		const (
			uuid1 = "11111111-1111-1111-1111-111111111111"
			uuid2 = "22222222-2222-2222-2222-222222222222"
		)

		// Empty batch is accepted as a no-op.
		syncStatuses(t, env, key.APIKey, []map[string]any{})
		if list := listDevices(t, env, alice, ws.ID, g.ID); len(list) != 0 {
			t.Fatalf("GET /devices after empty sync: got %+v, want empty", list)
		}

		// Duplicate UUID in same batch keeps the last status (offline).
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": uuid1, "status": "online"},
			{"device_id": uuid1, "status": "offline"},
			{"device_id": uuid2, "status": "online"},
		})

		devices := listDevices(t, env, alice, ws.ID, g.ID)
		if len(devices) != 2 {
			t.Fatalf("GET /devices: got %d devices, want 2: %+v", len(devices), devices)
		}
		byUUID := indexDevicesByUUID(devices)
		if d := byUUID[uuid1]; d.Status != domain.DeviceStatusOffline || d.DeviceGroupID != g.ID || d.CreatedAt.IsZero() {
			t.Fatalf("device %s: got %+v, want offline in group %d", uuid1, d, g.ID)
		}
		if d := byUUID[uuid2]; d.Status != domain.DeviceStatusOnline || d.LastHeartbeatAt == nil {
			t.Fatalf("device %s: got %+v, want online with last_heartbeat_at", uuid2, d)
		}

		// Subsequent sync flips uuid1 to online.
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": uuid1, "status": "online"},
		})
		byUUID = indexDevicesByUUID(listDevices(t, env, alice, ws.ID, g.ID))
		if d := byUUID[uuid1]; d.Status != domain.DeviceStatusOnline || d.LastHeartbeatAt == nil {
			t.Fatalf("device %s after update: got %+v, want online with last_heartbeat_at", uuid1, d)
		}
	})

	invalidCases := []struct {
		name       string
		raw        string
		wantStatus int
	}{
		{name: "malformed json", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "nil uuid", raw: `{"devices":[{"device_id":"00000000-0000-0000-0000-000000000000","status":"online"}]}`, wantStatus: http.StatusBadRequest},
		{name: "invalid uuid format", raw: `{"devices":[{"device_id":"not-a-uuid","status":"online"}]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "invalid status enum", raw: `{"devices":[{"device_id":"11111111-1111-1111-1111-111111111111","status":"sleeping"}]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "missing status", raw: `{"devices":[{"device_id":"11111111-1111-1111-1111-111111111111"}]}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "missing device_id", raw: `{"devices":[{"status":"online"}]}`, wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			alice := env.loginUser("alice", "alice@example.com")
			ws := createWorkspace(t, env, alice, "WS")
			g := createDeviceGroup(t, env, alice, ws.ID, "G1")
			key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")

			headers := map[string]string{
				"Authorization": "Bearer " + key.APIKey,
				"Content-Type":  "application/json",
			}
			resp := env.doRaw(http.MethodPatch, "/api/v1/devices/statuses", headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("PATCH /devices/statuses (%s): status = %d, want %d; body = %s", tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("scopes synced devices to the api key's group", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g1 := createDeviceGroup(t, env, alice, ws.ID, "G1")
		g2 := createDeviceGroup(t, env, alice, ws.ID, "G2")
		key1 := createAPIKey(t, env, alice, ws.ID, g1.ID, "k1")

		syncStatuses(t, env, key1.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})

		if list := listDevices(t, env, alice, ws.ID, g1.ID); len(list) != 1 {
			t.Fatalf("G1 devices: got %d, want 1", len(list))
		}
		if list := listDevices(t, env, alice, ws.ID, g2.ID); len(list) != 0 {
			t.Fatalf("G2 devices: got %d, want 0", len(list))
		}
	})

	t.Run("concurrent sync for same device does not duplicate or return 500", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")

		const (
			n     = 4
			devID = "33333333-3333-3333-3333-333333333333"
		)
		statuses := make(chan int, n)
		var wg sync.WaitGroup
		for i := range n {
			status := "online"
			if i%2 == 1 {
				status = "offline"
			}
			wg.Go(func() {
				resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", key.APIKey, map[string]any{
					"devices": []map[string]any{{"device_id": devID, "status": status}},
				})
				statuses <- resp.Status
			})
		}
		wg.Wait()
		close(statuses)

		for s := range statuses {
			if s != http.StatusNoContent {
				t.Errorf("concurrent sync: status = %d, want %d", s, http.StatusNoContent)
			}
		}
		if list := listDevices(t, env, alice, ws.ID, g.ID); len(list) != 1 {
			t.Fatalf("GET /devices after concurrent sync: got %d, want 1: %+v", len(list), list)
		}
	})
}

func TestDevicesListAndIsolation(t *testing.T) {
	env := newEnv(t)
	alice := env.loginUser("alice", "alice@example.com")
	bob := env.loginUser("bob", "bob@example.com")
	ws := createWorkspace(t, env, alice, "WS")
	g := createDeviceGroup(t, env, alice, ws.ID, "G1")

	emptyResp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices", ws.ID, g.ID), alice, nil)
	if emptyResp.Status != http.StatusOK || strings.TrimSpace(string(emptyResp.Body)) != "[]" {
		t.Fatalf("GET empty devices: status = %d body = %s, want 200 []", emptyResp.Status, emptyResp.Body)
	}

	if resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices", ws.ID, g.ID), bob, nil); resp.Status != http.StatusNotFound {
		t.Fatalf("foreign GET devices: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
	if resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/999999/devices", ws.ID), alice, nil); resp.Status != http.StatusNotFound {
		t.Fatalf("missing group GET devices: status = %d, want %d", resp.Status, http.StatusNotFound)
	}
}

func TestDevicesUpdate(t *testing.T) {
	t.Run("updates, trims, clears, and accepts max-length rune note", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")

		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, g.ID)[0]
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g.ID, dev.ID)

		resp := env.do(http.MethodPatch, path, alice, map[string]any{"note": "  Lab PC #3  "})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
		}
		var updated deviceResp
		resp.decodeJSON(t, &updated)
		if updated.Note != "Lab PC #3" {
			t.Fatalf("updated note = %q, want %q", updated.Note, "Lab PC #3")
		}

		maxNote := strings.Repeat("ж", domain.MaxDeviceNoteLen)
		resp = env.do(http.MethodPatch, path, alice, map[string]any{"note": maxNote})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH max note: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		resp.decodeJSON(t, &updated)
		if updated.Note != maxNote {
			t.Fatalf("max note len = %d, want %d", len([]rune(updated.Note)), domain.MaxDeviceNoteLen)
		}

		resp = env.do(http.MethodPatch, path, alice, map[string]any{"note": "   "})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH clear note: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		resp.decodeJSON(t, &updated)
		if updated.Note != "" {
			t.Fatalf("cleared note = %q, want empty", updated.Note)
		}
	})

	t.Run("rejects invalid note, invalid id, wrong group, and foreign user", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g1 := createDeviceGroup(t, env, alice, ws.ID, "G1")
		g2 := createDeviceGroup(t, env, alice, ws.ID, "G2")
		key := createAPIKey(t, env, alice, ws.ID, g1.ID, "agent")
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, g1.ID)[0]

		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g1.ID, dev.ID)
		if resp := env.do(http.MethodPatch, path, alice, map[string]any{"note": strings.Repeat("ж", domain.MaxDeviceNoteLen+1)}); resp.Status != http.StatusUnprocessableEntity {
			t.Fatalf("too long note: status = %d, want %d; body = %s", resp.Status, http.StatusUnprocessableEntity, resp.Body)
		}
		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/0", ws.ID, g1.ID), alice, map[string]any{"note": "x"}); resp.Status != http.StatusUnprocessableEntity {
			t.Fatalf("zero id: status = %d, want %d", resp.Status, http.StatusUnprocessableEntity)
		}
		if resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g2.ID, dev.ID), alice, map[string]any{"note": "x"}); resp.Status != http.StatusNotFound {
			t.Fatalf("wrong group: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, path, bob, map[string]any{"note": "hijack"}); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign user: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})
}

func TestDevicesDelete(t *testing.T) {
	t.Run("deletes device and subsequent calls return 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g1 := createDeviceGroup(t, env, alice, ws.ID, "G1")
		g2 := createDeviceGroup(t, env, alice, ws.ID, "G2")
		key := createAPIKey(t, env, alice, ws.ID, g1.ID, "agent")
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, g1.ID)[0]
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g1.ID, dev.ID)

		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g2.ID, dev.ID), alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("wrong group delete: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodDelete, path, bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign delete: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("owner delete: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		if list := listDevices(t, env, alice, ws.ID, g1.ID); len(list) != 0 {
			t.Fatalf("GET /devices after delete: got %+v, want empty", list)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second delete: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
		})
		dev := listDevices(t, env, alice, ws.ID, g.ID)[0]
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices/%d", ws.ID, g.ID, dev.ID)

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

func syncStatuses(t *testing.T, env *testEnv, apiKey string, items []map[string]any) {
	t.Helper()
	resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", apiKey, map[string]any{"devices": items})
	if resp.Status != http.StatusNoContent {
		t.Fatalf("PATCH /devices/statuses: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
	}
}

func listDevices(t *testing.T, env *testEnv, token string, wsID, groupID int64) []deviceResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/devices", wsID, groupID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var list []deviceResp
	resp.decodeJSON(t, &list)
	return list
}

func indexDevicesByUUID(devices []deviceResp) map[string]deviceResp {
	m := make(map[string]deviceResp, len(devices))
	for _, d := range devices {
		m[d.DeviceID] = d
	}
	return m
}
