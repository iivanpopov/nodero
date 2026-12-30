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

type deviceGroupResp struct {
	ID          int64     `json:"id"`
	WorkspaceID int64     `json:"workspace_id"`
	Name        string    `json:"name"`
	DeviceCount int64     `json:"device_count"`
	APIKeyCount int64     `json:"api_key_count"`
	CreatedAt   time.Time `json:"created_at"`
}

type apiKeyResp struct {
	ID            int64     `json:"id"`
	DeviceGroupID int64     `json:"device_group_id"`
	KeyPrefix     string    `json:"key_prefix"`
	Note          string    `json:"note"`
	CreatedAt     time.Time `json:"created_at"`
}

type createdAPIKeyResp struct {
	apiKeyResp
	APIKey string `json:"api_key"`
}

func TestDeviceGroupsRequireAuth(t *testing.T) {
	env := newEnv(t)

	routes := []struct {
		method string
		path   string
		body   any
	}{
		{http.MethodGet, "/api/v1/workspaces/1/device-groups", nil},
		{http.MethodPost, "/api/v1/workspaces/1/device-groups", map[string]any{"name": "Lab"}},
		{http.MethodPatch, "/api/v1/workspaces/1/device-groups/1", map[string]any{"name": "Lab"}},
		{http.MethodDelete, "/api/v1/workspaces/1/device-groups/1", nil},
		{http.MethodGet, "/api/v1/workspaces/1/device-groups/1/api-keys", nil},
		{http.MethodPost, "/api/v1/workspaces/1/device-groups/1/api-keys", map[string]any{"note": "agent"}},
		{http.MethodDelete, "/api/v1/workspaces/1/device-groups/1/api-keys/1", nil},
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

func TestDeviceGroupsCreate(t *testing.T) {
	t.Run("trims name and accepts max length in runes", func(t *testing.T) {
		env := newEnv(t)
		token := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, token, "WS")

		g := createDeviceGroup(t, env, token, ws.ID, "  Home Lab  ")
		if g.ID == 0 || g.WorkspaceID != ws.ID || g.Name != "Home Lab" || g.DeviceCount != 0 || g.APIKeyCount != 0 || g.CreatedAt.IsZero() {
			t.Fatalf("POST /device-groups: got %+v", g)
		}

		maxName := strings.Repeat("ж", domain.MaxDeviceGroupNameLen)
		long := createDeviceGroup(t, env, token, ws.ID, maxName)
		if long.Name != maxName {
			t.Fatalf("POST /device-groups (max runes): got len %d, want %d", len([]rune(long.Name)), domain.MaxDeviceGroupNameLen)
		}
	})

	invalidCases := []struct {
		name       string
		wsID       string
		raw        string
		wantStatus int
	}{
		{name: "zero workspace id", wsID: "0", raw: `{"name": "Lab"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "non-numeric workspace id", wsID: "abc", raw: `{"name": "Lab"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "overflow workspace id", wsID: "99999999999999999999999", raw: `{"name": "Lab"}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "empty body", wsID: "valid", raw: "", wantStatus: http.StatusBadRequest},
		{name: "malformed json", wsID: "valid", raw: "{bad", wantStatus: http.StatusBadRequest},
		{name: "wrong name type", wsID: "valid", raw: `{"name": 123}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "missing name", wsID: "valid", raw: `{}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "empty name", wsID: "valid", raw: `{"name": ""}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "whitespace only", wsID: "valid", raw: `{"name": "   \t  "}`, wantStatus: http.StatusUnprocessableEntity},
		{name: "too long unicode", wsID: "valid", raw: fmt.Sprintf(`{"name": %q}`, strings.Repeat("ж", domain.MaxDeviceGroupNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
	}

	for _, tc := range invalidCases {
		t.Run(tc.name, func(t *testing.T) {
			env := newEnv(t)
			token := env.loginUser("alice", "alice@example.com")
			ws := createWorkspace(t, env, token, "WS")

			wsID := tc.wsID
			if wsID == "valid" {
				wsID = fmt.Sprint(ws.ID)
			}
			headers := map[string]string{
				"Authorization": "Bearer " + token,
				"Content-Type":  "application/json",
			}
			resp := env.doRaw(http.MethodPost, "/api/v1/workspaces/"+wsID+"/device-groups", headers, []byte(tc.raw))
			if resp.Status != tc.wantStatus {
				t.Fatalf("POST /workspaces/%s/device-groups (%s): status = %d, want %d; body = %s", wsID, tc.name, resp.Status, tc.wantStatus, resp.Body)
			}
		})
	}

	t.Run("missing or foreign workspace returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodPost, fmt.Sprintf("/api/v1/workspaces/%d/device-groups", wsID), alice, map[string]any{"name": "Lab"})
			if resp.Status != http.StatusNotFound {
				t.Fatalf("POST /workspaces/%d/device-groups: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})
}

func TestDeviceGroupsList(t *testing.T) {
	t.Run("empty list returns json array", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups", ws.ID), alice, nil)
		if resp.Status != http.StatusOK {
			t.Fatalf("GET /device-groups: status = %d, want %d; body = %s", resp.Status, http.StatusOK, resp.Body)
		}
		if got := strings.TrimSpace(string(resp.Body)); got != "[]" {
			t.Fatalf("GET /device-groups body = %s, want []", got)
		}
	})

	t.Run("isolates groups between workspaces and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")

		g1 := createDeviceGroup(t, env, alice, ws1.ID, "G1")
		_ = createDeviceGroup(t, env, alice, ws2.ID, "G2")

		list := listDeviceGroups(t, env, alice, ws1.ID)
		if len(list) != 1 || list[0].ID != g1.ID {
			t.Fatalf("GET /workspaces/%d/device-groups: got %+v, want only %+v", ws1.ID, list, g1)
		}

		for _, wsID := range []int64{999999, bobWS.ID} {
			resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups", wsID), alice, nil)
			if resp.Status != http.StatusNotFound {
				t.Fatalf("GET /workspaces/%d/device-groups: status = %d, want %d; body = %s", wsID, resp.Status, http.StatusNotFound, resp.Body)
			}
		}
	})

	t.Run("api_key_count and device_count reflect current resources", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")

		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")
		syncResp := env.do(http.MethodPatch, "/api/v1/devices/statuses", key.APIKey, map[string]any{
			"devices": []map[string]any{
				{"device_id": "11111111-1111-1111-1111-111111111111", "status": "online"},
				{"device_id": "22222222-2222-2222-2222-222222222222", "status": "offline"},
			},
		})
		if syncResp.Status != http.StatusNoContent {
			t.Fatalf("PATCH /devices/statuses: status = %d, want %d; body = %s", syncResp.Status, http.StatusNoContent, syncResp.Body)
		}

		list := listDeviceGroups(t, env, alice, ws.ID)
		if len(list) != 1 || list[0].APIKeyCount != 1 || list[0].DeviceCount != 2 {
			t.Fatalf("GET /device-groups counts: got %+v, want api_key_count=1 device_count=2", list)
		}
	})
}

func TestDeviceGroupsUpdate(t *testing.T) {
	t.Run("updates and trims name", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "Old")

		resp := env.do(http.MethodPatch, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", ws.ID, g.ID), alice, map[string]any{"name": "  New  "})
		if resp.Status != http.StatusOK {
			t.Fatalf("PATCH /device-groups/%d: status = %d, want %d; body = %s", g.ID, resp.Status, http.StatusOK, resp.Body)
		}
		var updated deviceGroupResp
		resp.decodeJSON(t, &updated)
		if updated.ID != g.ID || updated.Name != "New" {
			t.Fatalf("PATCH /device-groups/%d: got %+v, want name=New", g.ID, updated)
		}

		if list := listDeviceGroups(t, env, alice, ws.ID); len(list) != 1 || list[0].Name != "New" {
			t.Fatalf("GET /device-groups after PATCH: got %+v, want name=New", list)
		}
	})

	t.Run("rejects invalid path ids and body", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "Valid")

		cases := []struct {
			name       string
			wsID       string
			groupID    string
			raw        string
			wantStatus int
		}{
			{name: "zero group id", wsID: fmt.Sprint(ws.ID), groupID: "0", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
			{name: "non-numeric group id", wsID: fmt.Sprint(ws.ID), groupID: "abc", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
			{name: "overflow group id", wsID: fmt.Sprint(ws.ID), groupID: "99999999999999999999999", raw: `{"name": "X"}`, wantStatus: http.StatusUnprocessableEntity},
			{name: "malformed json", wsID: fmt.Sprint(ws.ID), groupID: fmt.Sprint(g.ID), raw: "{bad", wantStatus: http.StatusBadRequest},
			{name: "empty name", wsID: fmt.Sprint(ws.ID), groupID: fmt.Sprint(g.ID), raw: `{"name": ""}`, wantStatus: http.StatusUnprocessableEntity},
			{name: "whitespace name", wsID: fmt.Sprint(ws.ID), groupID: fmt.Sprint(g.ID), raw: `{"name": "   "}`, wantStatus: http.StatusUnprocessableEntity},
			{name: "too long name", wsID: fmt.Sprint(ws.ID), groupID: fmt.Sprint(g.ID), raw: fmt.Sprintf(`{"name": %q}`, strings.Repeat("a", domain.MaxDeviceGroupNameLen+1)), wantStatus: http.StatusUnprocessableEntity},
		}

		headers := map[string]string{
			"Authorization": "Bearer " + alice,
			"Content-Type":  "application/json",
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				path := fmt.Sprintf("/api/v1/workspaces/%s/device-groups/%s", tc.wsID, tc.groupID)
				resp := env.doRaw(http.MethodPatch, path, headers, []byte(tc.raw))
				if resp.Status != tc.wantStatus {
					t.Fatalf("PATCH %s (%s): status = %d, want %d; body = %s", path, tc.name, resp.Status, tc.wantStatus, resp.Body)
				}
			})
		}
	})

	t.Run("missing, wrong workspace, or foreign group returns 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws1 := createWorkspace(t, env, alice, "WS1")
		ws2 := createWorkspace(t, env, alice, "WS2")
		bobWS := createWorkspace(t, env, bob, "Bob WS")
		bobGroup := createDeviceGroup(t, env, bob, bobWS.ID, "Bob Group")
		ws2Group := createDeviceGroup(t, env, alice, ws2.ID, "WS2 Group")

		targets := []struct {
			name    string
			wsID    int64
			groupID int64
		}{
			{name: "missing group", wsID: ws1.ID, groupID: 999999},
			{name: "group in another workspace", wsID: ws1.ID, groupID: ws2Group.ID},
			{name: "foreign user workspace", wsID: bobWS.ID, groupID: bobGroup.ID},
		}

		for _, tc := range targets {
			t.Run(tc.name, func(t *testing.T) {
				path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", tc.wsID, tc.groupID)
				resp := env.do(http.MethodPatch, path, alice, map[string]any{"name": "Hijack"})
				if resp.Status != http.StatusNotFound {
					t.Fatalf("PATCH %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusNotFound, resp.Body)
				}
			})
		}
	})
}

func TestDeviceGroupsDelete(t *testing.T) {
	t.Run("invalid id returns 422", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")

		for _, badID := range []string{"0", "-1", "abc", "99999999999999999999999"} {
			resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%s", ws.ID, badID), alice, nil)
			if resp.Status != http.StatusUnprocessableEntity {
				t.Fatalf("DELETE group %s: status = %d, want %d; body = %s", badID, resp.Status, http.StatusUnprocessableEntity, resp.Body)
			}
		}
	})

	t.Run("deletes group, revokes its api keys, and subsequent calls return 404", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "Temp")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "agent")

		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", ws.ID, g.ID)
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusNoContent, resp.Body)
		}
		if list := listDeviceGroups(t, env, alice, ws.ID); len(list) != 0 {
			t.Fatalf("GET /device-groups after delete: got %+v, want empty", list)
		}
		if resp := env.do(http.MethodDelete, path, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", key.APIKey, map[string]any{"devices": []any{}}); resp.Status != http.StatusUnauthorized {
			t.Fatalf("deleted group api key: status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}
	})

	t.Run("concurrent delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "Race")
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", ws.ID, g.ID)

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

	t.Run("concurrent update and delete stay consistent", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "Race")
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d", ws.ID, g.ID)

		statuses := make(chan int, 2)
		var wg sync.WaitGroup
		wg.Go(func() {
			statuses <- env.do(http.MethodPatch, path, alice, map[string]any{"name": "Updated"}).Status
		})
		wg.Go(func() {
			statuses <- env.do(http.MethodDelete, path, alice, nil).Status
		})
		wg.Wait()
		close(statuses)

		for s := range statuses {
			if s != http.StatusOK && s != http.StatusNoContent && s != http.StatusNotFound {
				t.Errorf("concurrent update/delete: unexpected status %d", s)
			}
		}
		if list := listDeviceGroups(t, env, alice, ws.ID); len(list) != 0 {
			t.Fatalf("GET /device-groups after delete race: got %+v, want empty", list)
		}
	})
}

func TestDeviceGroupAPIKeys(t *testing.T) {
	t.Run("create returns raw key once, list hides raw key, and delete revokes it", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")

		emptyResp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys", ws.ID, g.ID), alice, nil)
		if emptyResp.Status != http.StatusOK || strings.TrimSpace(string(emptyResp.Body)) != "[]" {
			t.Fatalf("GET empty api-keys: status = %d body = %s, want 200 []", emptyResp.Status, emptyResp.Body)
		}

		created := createAPIKey(t, env, alice, ws.ID, g.ID, "  Main router  ")
		if created.Note != "Main router" || !strings.HasPrefix(created.APIKey, "ndr_") || !strings.HasPrefix(created.APIKey, created.KeyPrefix) {
			t.Fatalf("unexpected created api key: %+v", created)
		}

		// List endpoint exposes key_prefix without raw api_key.
		listResp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys", ws.ID, g.ID), alice, nil)
		if listResp.Status != http.StatusOK {
			t.Fatalf("GET /api-keys: status = %d, want %d; body = %s", listResp.Status, http.StatusOK, listResp.Body)
		}
		if strings.Contains(string(listResp.Body), created.APIKey) {
			t.Fatalf("GET /api-keys leaked raw api_key in response: %s", listResp.Body)
		}
		var keys []apiKeyResp
		listResp.decodeJSON(t, &keys)
		if len(keys) != 1 || keys[0].ID != created.ID || keys[0].KeyPrefix != created.KeyPrefix {
			t.Fatalf("GET /api-keys: got %+v, want key %d", keys, created.ID)
		}

		// Raw key authenticates device status sync.
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", created.APIKey, map[string]any{"devices": []any{}}); resp.Status != http.StatusNoContent {
			t.Fatalf("valid api key sync: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}

		// Session token cannot be used in place of API key.
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", alice, map[string]any{"devices": []any{}}); resp.Status != http.StatusUnauthorized {
			t.Fatalf("session token on api-key route: status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}

		// API key cannot be used on session-protected routes.
		if resp := env.do(http.MethodGet, fmt.Sprintf("/api/v1/workspaces/%d/device-groups", ws.ID), created.APIKey, nil); resp.Status != http.StatusUnauthorized {
			t.Fatalf("api key on session route: status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}

		// Delete revokes key and second delete returns 404.
		delPath := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys/%d", ws.ID, g.ID, created.ID)
		if resp := env.do(http.MethodDelete, delPath, alice, nil); resp.Status != http.StatusNoContent {
			t.Fatalf("DELETE api key: status = %d, want %d; body = %s", resp.Status, http.StatusNoContent, resp.Body)
		}
		if resp := env.do(http.MethodDelete, delPath, alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("second DELETE api key: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPatch, "/api/v1/devices/statuses", created.APIKey, map[string]any{"devices": []any{}}); resp.Status != http.StatusUnauthorized {
			t.Fatalf("revoked api key sync: status = %d, want %d", resp.Status, http.StatusUnauthorized)
		}
	})

	t.Run("accepts empty and max-length note, rejects note over limit", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")

		emptyNote := createAPIKey(t, env, alice, ws.ID, g.ID, "")
		if emptyNote.Note != "" {
			t.Fatalf("empty note: got %q, want empty", emptyNote.Note)
		}

		maxNote := strings.Repeat("ж", domain.MaxAPIKeyNoteLen)
		longNote := createAPIKey(t, env, alice, ws.ID, g.ID, maxNote)
		if longNote.Note != maxNote {
			t.Fatalf("max note: got len %d, want %d", len([]rune(longNote.Note)), domain.MaxAPIKeyNoteLen)
		}

		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys", ws.ID, g.ID)
		resp := env.do(http.MethodPost, path, alice, map[string]any{"note": strings.Repeat("ж", domain.MaxAPIKeyNoteLen+1)})
		if resp.Status != http.StatusUnprocessableEntity {
			t.Fatalf("too long note: status = %d, want %d; body = %s", resp.Status, http.StatusUnprocessableEntity, resp.Body)
		}
	})

	t.Run("isolates api keys across groups and users", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		bob := env.loginUser("bob", "bob@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g1 := createDeviceGroup(t, env, alice, ws.ID, "G1")
		g2 := createDeviceGroup(t, env, alice, ws.ID, "G2")
		key := createAPIKey(t, env, alice, ws.ID, g1.ID, "k1")

		// Deleting key through wrong group returns 404.
		if resp := env.do(http.MethodDelete, fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys/%d", ws.ID, g2.ID, key.ID), alice, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("wrong group delete: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		// Bob cannot list, create, or delete alice's keys.
		base := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys", ws.ID, g1.ID)
		if resp := env.do(http.MethodGet, base, bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign GET api-keys: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodPost, base, bob, map[string]any{"note": "hijack"}); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign POST api-keys: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
		if resp := env.do(http.MethodDelete, fmt.Sprintf("%s/%d", base, key.ID), bob, nil); resp.Status != http.StatusNotFound {
			t.Fatalf("foreign DELETE api-key: status = %d, want %d", resp.Status, http.StatusNotFound)
		}
	})

	t.Run("concurrent api key delete allows exactly one 204", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		g := createDeviceGroup(t, env, alice, ws.ID, "G1")
		key := createAPIKey(t, env, alice, ws.ID, g.ID, "race")
		path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys/%d", ws.ID, g.ID, key.ID)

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
				t.Errorf("concurrent api key delete: unexpected status %d", s)
			}
		}
		if deleted != 1 || notFound != n-1 {
			t.Fatalf("concurrent api key delete: got deleted=%d notFound=%d, want 1 and %d", deleted, notFound, n-1)
		}
	})
}

func createDeviceGroup(t *testing.T, env *testEnv, token string, wsID int64, name string) deviceGroupResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups", wsID)
	resp := env.do(http.MethodPost, path, token, map[string]any{"name": name})
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s (%q): status = %d, want %d; body = %s", path, name, resp.Status, http.StatusCreated, resp.Body)
	}
	var g deviceGroupResp
	resp.decodeJSON(t, &g)
	return g
}

func listDeviceGroups(t *testing.T, env *testEnv, token string, wsID int64) []deviceGroupResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups", wsID)
	resp := env.do(http.MethodGet, path, token, nil)
	if resp.Status != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want %d; body = %s", path, resp.Status, http.StatusOK, resp.Body)
	}
	var list []deviceGroupResp
	resp.decodeJSON(t, &list)
	return list
}

func createAPIKey(t *testing.T, env *testEnv, token string, wsID, groupID int64, note string) createdAPIKeyResp {
	t.Helper()
	path := fmt.Sprintf("/api/v1/workspaces/%d/device-groups/%d/api-keys", wsID, groupID)
	resp := env.do(http.MethodPost, path, token, map[string]any{"note": note})
	if resp.Status != http.StatusCreated {
		t.Fatalf("POST %s (%q): status = %d, want %d; body = %s", path, note, resp.Status, http.StatusCreated, resp.Body)
	}
	var key createdAPIKeyResp
	resp.decodeJSON(t, &key)
	return key
}
