package tests

import (
	"context"
	"testing"
	"time"

	"server/internal/core/domain"
	devicespostgres "server/internal/features/devices/repository/postgres"
	devicesservice "server/internal/features/devices/service"
)

func TestDevicesLivenessMonitor(t *testing.T) {
	t.Run("marks only stale online devices offline", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		key := createAPIKey(t, env, alice, ws.ID, dg.ID, "agent")

		const (
			staleUUID   = "11111111-1111-1111-1111-111111111111"
			freshUUID   = "22222222-2222-2222-2222-222222222222"
			offlineUUID = "33333333-3333-3333-3333-333333333333"
		)
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": staleUUID, "status": "online"},
			{"device_id": freshUUID, "status": "online"},
			{"device_id": offlineUUID, "status": "offline"},
		})

		// Time-travel only the stale device's heartbeat past the 3-minute threshold.
		ctx := t.Context()
		if _, err := env.db.Executor(ctx).Exec(ctx,
			`UPDATE devices SET last_heartbeat_at = now() - interval '4 minutes' WHERE device_id = $1`,
			staleUUID,
		); err != nil {
			t.Fatalf("backdate heartbeat: %v", err)
		}

		svc := devicesservice.NewDevicesService(devicespostgres.NewDevicesRepository(env.db))
		updated, err := svc.MarkStaleDevicesOffline(ctx)
		if err != nil {
			t.Fatalf("MarkStaleDevicesOffline: %v", err)
		}
		if updated != 1 {
			t.Fatalf("MarkStaleDevicesOffline updated = %d, want 1", updated)
		}

		byUUID := indexDevicesByUUID(listDevices(t, env, alice, ws.ID, dg.ID))
		if got := byUUID[staleUUID].Status; got != domain.DeviceStatusOffline {
			t.Fatalf("stale device status = %q, want %q", got, domain.DeviceStatusOffline)
		}
		if got := byUUID[freshUUID].Status; got != domain.DeviceStatusOnline {
			t.Fatalf("fresh device status = %q, want %q", got, domain.DeviceStatusOnline)
		}
		if got := byUUID[offlineUUID].Status; got != domain.DeviceStatusOffline {
			t.Fatalf("offline device status = %q, want %q", got, domain.DeviceStatusOffline)
		}

		// Calling again is a no-op.
		updated, err = svc.MarkStaleDevicesOffline(ctx)
		if err != nil {
			t.Fatalf("second MarkStaleDevicesOffline: %v", err)
		}
		if updated != 0 {
			t.Fatalf("second MarkStaleDevicesOffline updated = %d, want 0", updated)
		}
	})

	t.Run("background ticker flips stale device offline and stops on cancel", func(t *testing.T) {
		env := newEnv(t)
		alice := env.loginUser("alice", "alice@example.com")
		ws := createWorkspace(t, env, alice, "WS")
		dg := createDeviceGroup(t, env, alice, ws.ID, "Office")
		key := createAPIKey(t, env, alice, ws.ID, dg.ID, "agent")

		const staleUUID = "44444444-4444-4444-4444-444444444444"
		syncStatuses(t, env, key.APIKey, []map[string]any{
			{"device_id": staleUUID, "status": "online"},
		})

		ctx := t.Context()
		if _, err := env.db.Executor(ctx).Exec(ctx,
			`UPDATE devices SET last_heartbeat_at = now() - interval '4 minutes' WHERE device_id = $1`,
			staleUUID,
		); err != nil {
			t.Fatalf("backdate heartbeat: %v", err)
		}

		svc := devicesservice.NewDevicesService(devicespostgres.NewDevicesRepository(env.db))
		monCtx, cancel := context.WithCancel(ctx)
		done := make(chan struct{})
		go func() {
			defer close(done)
			svc.RunLivenessMonitor(monCtx, 20*time.Millisecond)
		}()

		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			if listDevices(t, env, alice, ws.ID, dg.ID)[0].Status == domain.DeviceStatusOffline {
				break
			}
			time.Sleep(20 * time.Millisecond)
		}

		cancel()
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("RunLivenessMonitor did not stop after context cancel")
		}

		if got := listDevices(t, env, alice, ws.ID, dg.ID)[0].Status; got != domain.DeviceStatusOffline {
			t.Fatalf("device status after monitor tick = %q, want %q", got, domain.DeviceStatusOffline)
		}
	})
}
