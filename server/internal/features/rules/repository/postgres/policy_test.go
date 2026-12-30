package postgres

import (
	"context"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"server/internal/core/domain"
	dbpostgres "server/internal/core/repository/db/postgres"
	"server/internal/core/repository/db/postgres/sqlc"

	"github.com/google/uuid"
)

type policyFixture struct {
	pool          *dbpostgres.Pool
	repo          *RulesRepository
	workspaceID   int64
	userID        int64
	deviceGroupID int64
	deviceID      int64
	ruleGroupID   int64
	ruleID        int64
	scheduleID    int64
	otherSchedID  int64
}

func setupPolicyTest(t *testing.T) policyFixture {
	t.Helper()

	dsn := os.Getenv("TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("set TEST_POSTGRES_DSN to run PostgreSQL integration tests")
	}

	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	t.Cleanup(cancel)

	adminPool, err := dbpostgres.NewPool(ctx, dbpostgres.Config{DSN: dsn, MaxConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(adminPool.Close)

	schema := "test_policy_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	if _, err := adminPool.Executor(ctx).Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		t.Fatalf("create schema: %v", err)
	}
	t.Cleanup(func() {
		dropCtx, dropCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer dropCancel()
		_, _ = adminPool.Executor(dropCtx).Exec(dropCtx, "DROP SCHEMA IF EXISTS "+schema+" CASCADE")
	})

	parsed, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_POSTGRES_DSN: %v", err)
	}
	query := parsed.Query()
	query.Set("search_path", schema)
	parsed.RawQuery = query.Encode()

	pool, err := dbpostgres.NewPool(ctx, dbpostgres.Config{DSN: parsed.String(), MaxConns: 2})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)

	applyMigrationsUp(t, ctx, pool)

	f := policyFixture{pool: pool, repo: NewRulesRepository(pool)}
	exec := pool.Executor(ctx)

	if err := exec.QueryRow(ctx, `INSERT INTO users (email) VALUES ('test@example.com') RETURNING id`).Scan(&f.userID); err != nil {
		t.Fatalf("insert user: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO workspaces (name) VALUES ('ws') RETURNING id`).Scan(&f.workspaceID); err != nil {
		t.Fatalf("insert workspace: %v", err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO workspace_members (workspace_id, user_id, role) VALUES ($1, $2, 'owner')`, f.workspaceID, f.userID); err != nil {
		t.Fatalf("insert member: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO device_groups (workspace_id, name) VALUES ($1, 'dg') RETURNING id`, f.workspaceID).Scan(&f.deviceGroupID); err != nil {
		t.Fatalf("insert device group: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO devices (device_group_id, device_id) VALUES ($1, $2) RETURNING id`, f.deviceGroupID, uuid.New()).Scan(&f.deviceID); err != nil {
		t.Fatalf("insert device: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO rule_groups (workspace_id, name, is_active) VALUES ($1, 'rg', TRUE) RETURNING id`, f.workspaceID).Scan(&f.ruleGroupID); err != nil {
		t.Fatalf("insert rule group: %v", err)
	}
	if err := exec.QueryRow(ctx, `
		INSERT INTO rules (workspace_id, name, is_active, collection, action, condition_type, condition)
		VALUES ($1, 'r', TRUE, 'exe', 'allow', 'path', '{"path":{"pattern":"C:\\\\test.exe"}}'::JSONB)
		RETURNING id`, f.workspaceID).Scan(&f.ruleID); err != nil {
		t.Fatalf("insert rule: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO schedules (workspace_id, name, timezone, windows) VALUES ($1, 's1', 'UTC', '[]'::JSONB) RETURNING id`, f.workspaceID).Scan(&f.scheduleID); err != nil {
		t.Fatalf("insert schedule: %v", err)
	}
	if err := exec.QueryRow(ctx, `INSERT INTO schedules (workspace_id, name, timezone, windows) VALUES ($1, 's2', 'UTC', '[]'::JSONB) RETURNING id`, f.workspaceID).Scan(&f.otherSchedID); err != nil {
		t.Fatalf("insert other schedule: %v", err)
	}

	return f
}

func applyMigrationsUp(t *testing.T, ctx context.Context, pool *dbpostgres.Pool) {
	t.Helper()

	pattern := filepath.Join("..", "..", "..", "..", "..", "migrations", "*.sql")
	files, err := filepath.Glob(pattern)
	if err != nil {
		t.Fatalf("glob migrations: %v", err)
	}
	if len(files) == 0 {
		t.Fatalf("no migrations found matching %s", pattern)
	}
	sort.Strings(files)

	for _, file := range files {
		raw, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("read migration %s: %v", file, err)
		}
		sqlText := string(raw)
		if _, after, ok := strings.Cut(sqlText, "-- +goose Up"); ok {
			sqlText = after
		}
		if before, _, ok := strings.Cut(sqlText, "-- +goose Down"); ok {
			sqlText = before
		}
		if _, err := pool.Executor(ctx).Exec(ctx, sqlText); err != nil {
			t.Fatalf("apply migration %s: %v", file, err)
		}
	}
}

func assertCheckConstraint(t *testing.T, err error, constraint string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected error from constraint %s, got nil", constraint)
	}
	if !strings.Contains(err.Error(), constraint) {
		t.Fatalf("expected constraint %s, got error: %v", constraint, err)
	}
}

func TestCheckRejectsClearWithScheduleOnAllFiveTables(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	cases := []struct {
		name       string
		constraint string
		exec       func() error
	}{
		{
			name:       "rule_groups",
			constraint: "chk_rule_groups_schedule_clear",
			exec: func() error {
				_, err := exec.Exec(ctx, `UPDATE rule_groups SET schedule_id = $2, clear_schedule = TRUE WHERE id = $1`, f.ruleGroupID, f.scheduleID)
				return err
			},
		},
		{
			name:       "device_group_rule_groups",
			constraint: "chk_device_group_rule_groups_schedule_clear",
			exec: func() error {
				_, err := exec.Exec(ctx, `INSERT INTO device_group_rule_groups (device_group_id, rule_group_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, TRUE)`, f.deviceGroupID, f.ruleGroupID, f.scheduleID)
				return err
			},
		},
		{
			name:       "device_group_rules",
			constraint: "chk_device_group_rules_schedule_clear",
			exec: func() error {
				_, err := exec.Exec(ctx, `INSERT INTO device_group_rules (device_group_id, rule_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, TRUE)`, f.deviceGroupID, f.ruleID, f.scheduleID)
				return err
			},
		},
		{
			name:       "device_rule_groups",
			constraint: "chk_device_rule_groups_schedule_clear",
			exec: func() error {
				_, err := exec.Exec(ctx, `INSERT INTO device_rule_groups (device_id, rule_group_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, TRUE)`, f.deviceID, f.ruleGroupID, f.scheduleID)
				return err
			},
		},
		{
			name:       "device_rules",
			constraint: "chk_device_rules_schedule_clear",
			exec: func() error {
				_, err := exec.Exec(ctx, `INSERT INTO device_rules (device_id, rule_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, TRUE)`, f.deviceID, f.ruleID, f.scheduleID)
				return err
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			assertCheckConstraint(t, tc.exec(), tc.constraint)
		})
	}
}

func TestCheckRejectsOffBindingScheduleAndClear(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	tables := []struct {
		name       string
		ownerCol   string
		targetCol  string
		ownerID    int64
		targetID   int64
		constraint string
	}{
		{"device_group_rule_groups", "device_group_id", "rule_group_id", f.deviceGroupID, f.ruleGroupID, "chk_device_group_rule_groups_off_no_schedule"},
		{"device_group_rules", "device_group_id", "rule_id", f.deviceGroupID, f.ruleID, "chk_device_group_rules_off_no_schedule"},
		{"device_rule_groups", "device_id", "rule_group_id", f.deviceID, f.ruleGroupID, "chk_device_rule_groups_off_no_schedule"},
		{"device_rules", "device_id", "rule_id", f.deviceID, f.ruleID, "chk_device_rules_off_no_schedule"},
	}

	for _, tbl := range tables {
		t.Run(tbl.name+"/schedule_id", func(t *testing.T) {
			query := fmt.Sprintf(`INSERT INTO %s (%s, %s, override, schedule_id, clear_schedule) VALUES ($1, $2, 'off', $3, FALSE)`, tbl.name, tbl.ownerCol, tbl.targetCol)
			_, err := exec.Exec(ctx, query, tbl.ownerID, tbl.targetID, f.scheduleID)
			assertCheckConstraint(t, err, tbl.constraint)
		})
		t.Run(tbl.name+"/clear_schedule", func(t *testing.T) {
			query := fmt.Sprintf(`INSERT INTO %s (%s, %s, override, schedule_id, clear_schedule) VALUES ($1, $2, 'off', NULL, TRUE)`, tbl.name, tbl.ownerCol, tbl.targetCol)
			_, err := exec.Exec(ctx, query, tbl.ownerID, tbl.targetID)
			assertCheckConstraint(t, err, tbl.constraint)
		})
	}
}

func TestCheckRejectsInactiveRuleGroupScheduleAndClear(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	t.Run("schedule_id", func(t *testing.T) {
		_, err := exec.Exec(ctx, `UPDATE rule_groups SET is_active = FALSE, schedule_id = $2, clear_schedule = FALSE WHERE id = $1`, f.ruleGroupID, f.scheduleID)
		assertCheckConstraint(t, err, "chk_rule_groups_inactive_no_schedule")
	})

	t.Run("clear_schedule", func(t *testing.T) {
		_, err := exec.Exec(ctx, `UPDATE rule_groups SET is_active = FALSE, schedule_id = NULL, clear_schedule = TRUE WHERE id = $1`, f.ruleGroupID)
		assertCheckConstraint(t, err, "chk_rule_groups_inactive_no_schedule")
	})
}

func TestScheduleHardDeleteSetsNullWithoutViolatingCheck(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	if _, err := exec.Exec(ctx, `UPDATE rule_groups SET schedule_id = $2, clear_schedule = FALSE WHERE id = $1`, f.ruleGroupID, f.scheduleID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_group_rule_groups (device_group_id, rule_group_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, FALSE)`, f.deviceGroupID, f.ruleGroupID, f.scheduleID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_group_rules (device_group_id, rule_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, FALSE)`, f.deviceGroupID, f.ruleID, f.scheduleID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_rule_groups (device_id, rule_group_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, FALSE)`, f.deviceID, f.ruleGroupID, f.scheduleID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_rules (device_id, rule_id, override, schedule_id, clear_schedule) VALUES ($1, $2, 'on', $3, FALSE)`, f.deviceID, f.ruleID, f.scheduleID); err != nil {
		t.Fatal(err)
	}

	if _, err := exec.Exec(ctx, `DELETE FROM schedules WHERE id = $1`, f.scheduleID); err != nil {
		t.Fatalf("hard delete schedule: %v", err)
	}

	for _, table := range []string{"rule_groups", "device_group_rule_groups", "device_group_rules", "device_rule_groups", "device_rules"} {
		var schedID *int64
		var clearSched bool
		if err := exec.QueryRow(ctx, `SELECT schedule_id, clear_schedule FROM `+table).Scan(&schedID, &clearSched); err != nil {
			t.Fatalf("query %s: %v", table, err)
		}
		if schedID != nil || clearSched {
			t.Fatalf("%s expected (nil, false), got (%v, %v)", table, schedID, clearSched)
		}
	}
}

func TestUnlinkScheduleResetsAllFiveTablesAndPreservesClearedRows(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	var clearedGroupID, clearedRuleID int64
	if err := exec.QueryRow(ctx, `INSERT INTO rule_groups (workspace_id, name, is_active, clear_schedule) VALUES ($1, 'cleared-rg', TRUE, TRUE) RETURNING id`, f.workspaceID).Scan(&clearedGroupID); err != nil {
		t.Fatal(err)
	}
	if err := exec.QueryRow(ctx, `
		INSERT INTO rules (workspace_id, name, is_active, collection, action, condition_type, condition)
		VALUES ($1, 'cleared-r', TRUE, 'exe', 'allow', 'path', '{"path":{"pattern":"C:\\\\c.exe"}}'::JSONB)
		RETURNING id`, f.workspaceID).Scan(&clearedRuleID); err != nil {
		t.Fatal(err)
	}

	stmts := []struct {
		query string
		args  []any
	}{
		{`UPDATE rule_groups SET schedule_id = $2 WHERE id = $1`, []any{f.ruleGroupID, f.scheduleID}},
		{`INSERT INTO device_group_rule_groups (device_group_id, rule_group_id, override, schedule_id) VALUES ($1, $2, 'on', $3)`, []any{f.deviceGroupID, f.ruleGroupID, f.scheduleID}},
		{`INSERT INTO device_group_rules (device_group_id, rule_id, override, schedule_id) VALUES ($1, $2, 'on', $3)`, []any{f.deviceGroupID, f.ruleID, f.scheduleID}},
		{`INSERT INTO device_rule_groups (device_id, rule_group_id, override, schedule_id) VALUES ($1, $2, 'on', $3)`, []any{f.deviceID, f.ruleGroupID, f.scheduleID}},
		{`INSERT INTO device_rules (device_id, rule_id, override, schedule_id) VALUES ($1, $2, 'on', $3)`, []any{f.deviceID, f.ruleID, f.scheduleID}},
		{`INSERT INTO device_group_rule_groups (device_group_id, rule_group_id, override, clear_schedule) VALUES ($1, $2, 'on', TRUE)`, []any{f.deviceGroupID, clearedGroupID}},
		{`INSERT INTO device_group_rules (device_group_id, rule_id, override, clear_schedule) VALUES ($1, $2, 'on', TRUE)`, []any{f.deviceGroupID, clearedRuleID}},
		{`INSERT INTO device_rule_groups (device_id, rule_group_id, override, clear_schedule) VALUES ($1, $2, 'on', TRUE)`, []any{f.deviceID, clearedGroupID}},
		{`INSERT INTO device_rules (device_id, rule_id, override, clear_schedule) VALUES ($1, $2, 'on', TRUE)`, []any{f.deviceID, clearedRuleID}},
	}
	for _, s := range stmts {
		if _, err := exec.Exec(ctx, s.query, s.args...); err != nil {
			t.Fatalf("seed %s: %v", s.query, err)
		}
	}

	if err := sqlc.New(exec).UnlinkSchedule(ctx, &f.scheduleID); err != nil {
		t.Fatalf("UnlinkSchedule: %v", err)
	}

	for _, table := range []string{"rule_groups", "device_group_rule_groups", "device_group_rules", "device_rule_groups", "device_rules"} {
		var linkedCount, clearedCount int
		if err := exec.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE schedule_id = $1`, f.scheduleID).Scan(&linkedCount); err != nil {
			t.Fatal(err)
		}
		if err := exec.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE clear_schedule = TRUE AND schedule_id IS NULL`).Scan(&clearedCount); err != nil {
			t.Fatal(err)
		}
		if linkedCount != 0 {
			t.Fatalf("%s still has %d rows linked to schedule", table, linkedCount)
		}
		if clearedCount != 1 {
			t.Fatalf("%s expected 1 preserved clear_schedule row, got %d", table, clearedCount)
		}
	}
}

func TestSetGroupPolicyClearsScheduleWhenDisabling(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()

	if err := f.repo.SetGroupPolicy(ctx, f.workspaceID, f.ruleGroupID, domain.Binding{
		Override:   domain.OverrideOn,
		ScheduleID: &f.scheduleID,
	}); err != nil {
		t.Fatalf("enable scheduled group: %v", err)
	}

	if err := f.repo.SetGroupPolicy(ctx, f.workspaceID, f.ruleGroupID, domain.Binding{
		Override: domain.OverrideOff,
	}); err != nil {
		t.Fatalf("disable scheduled group: %v", err)
	}

	var isActive, clearSched bool
	var schedID *int64
	if err := f.pool.Executor(ctx).QueryRow(ctx, `SELECT is_active, schedule_id, clear_schedule FROM rule_groups WHERE id = $1`, f.ruleGroupID).Scan(&isActive, &schedID, &clearSched); err != nil {
		t.Fatal(err)
	}
	if isActive || schedID != nil || clearSched {
		t.Fatalf("expected (false, nil, false), got (%v, %v, %v)", isActive, schedID, clearSched)
	}
}

func TestDeleteBindingsForRuleSoftDeletesGroupAndDeviceRules(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	if _, err := exec.Exec(ctx, `INSERT INTO device_group_rules (device_group_id, rule_id, override) VALUES ($1, $2, 'on')`, f.deviceGroupID, f.ruleID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_rules (device_id, rule_id, override) VALUES ($1, $2, 'off')`, f.deviceID, f.ruleID); err != nil {
		t.Fatal(err)
	}

	if err := sqlc.New(exec).DeleteBindingsForRule(ctx, f.ruleID); err != nil {
		t.Fatalf("DeleteBindingsForRule: %v", err)
	}

	for _, table := range []string{"device_group_rules", "device_rules"} {
		var activeCount int
		if err := exec.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE rule_id = $1 AND deleted_at IS NULL`, f.ruleID).Scan(&activeCount); err != nil {
			t.Fatal(err)
		}
		if activeCount != 0 {
			t.Fatalf("%s expected 0 active bindings, got %d", table, activeCount)
		}
	}
}

func TestDeleteBindingsForRuleGroupsSoftDeletesBothTables(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()
	exec := f.pool.Executor(ctx)

	if _, err := exec.Exec(ctx, `INSERT INTO device_group_rule_groups (device_group_id, rule_group_id, override) VALUES ($1, $2, 'on')`, f.deviceGroupID, f.ruleGroupID); err != nil {
		t.Fatal(err)
	}
	if _, err := exec.Exec(ctx, `INSERT INTO device_rule_groups (device_id, rule_group_id, override) VALUES ($1, $2, 'off')`, f.deviceID, f.ruleGroupID); err != nil {
		t.Fatal(err)
	}

	if err := sqlc.New(exec).DeleteBindingsForRuleGroups(ctx, []int64{f.ruleGroupID}); err != nil {
		t.Fatalf("DeleteBindingsForRuleGroups: %v", err)
	}

	for _, table := range []string{"device_group_rule_groups", "device_rule_groups"} {
		var activeCount int
		if err := exec.QueryRow(ctx, `SELECT COUNT(*) FROM `+table+` WHERE rule_group_id = $1 AND deleted_at IS NULL`, f.ruleGroupID).Scan(&activeCount); err != nil {
			t.Fatal(err)
		}
		if activeCount != 0 {
			t.Fatalf("%s expected 0 active bindings, got %d", table, activeCount)
		}
	}
}

func TestListBindingsLoadsGroupRulesForBothScopes(t *testing.T) {
	f := setupPolicyTest(t)
	ctx := t.Context()

	groupScope := domain.PolicyScope{WorkspaceID: f.workspaceID, DeviceGroupID: f.deviceGroupID}
	deviceScope := domain.PolicyScope{WorkspaceID: f.workspaceID, DeviceGroupID: f.deviceGroupID, DeviceID: f.deviceID}

	if err := f.repo.SetDeviceGroupRuleBinding(ctx, groupScope, f.ruleID, domain.Binding{
		Override:      domain.OverrideOn,
		ClearSchedule: true,
	}); err != nil {
		t.Fatalf("set group rule binding: %v", err)
	}
	if err := f.repo.SetDeviceRuleBinding(ctx, deviceScope, f.ruleID, domain.Binding{
		Override:   domain.OverrideOn,
		ScheduleID: &f.otherSchedID,
	}); err != nil {
		t.Fatalf("set device rule binding: %v", err)
	}

	groupBindings, err := f.repo.ListBindings(ctx, groupScope)
	if err != nil {
		t.Fatalf("list group bindings: %v", err)
	}
	if b, ok := groupBindings.GroupRules[f.ruleID]; !ok || b.Override != domain.OverrideOn || !b.ClearSchedule || b.ScheduleID != nil {
		t.Fatalf("unexpected group scope GroupRules: %+v", groupBindings.GroupRules)
	}
	if len(groupBindings.Rules) != 0 {
		t.Fatalf("device-group scope must not load device Rules, got %+v", groupBindings.Rules)
	}

	deviceBindings, err := f.repo.ListBindings(ctx, deviceScope)
	if err != nil {
		t.Fatalf("list device bindings: %v", err)
	}
	if b, ok := deviceBindings.GroupRules[f.ruleID]; !ok || b.Override != domain.OverrideOn || !b.ClearSchedule || b.ScheduleID != nil {
		t.Fatalf("unexpected device scope GroupRules: %+v", deviceBindings.GroupRules)
	}
	if b, ok := deviceBindings.Rules[f.ruleID]; !ok || b.Override != domain.OverrideOn || b.ScheduleID == nil || *b.ScheduleID != f.otherSchedID {
		t.Fatalf("unexpected device scope Rules: %+v", deviceBindings.Rules)
	}
}
