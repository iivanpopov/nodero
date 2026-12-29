# Ticket 01: Policy schema, `clear_schedule` invariants, and repository layer

- **Spec**: [policy-overrides-and-schedules.md](../policy-overrides-and-schedules.md)
- **Target size**: ~250–350 LOC (excluding generated `sqlc` boilerplate)
- **Scope**: migration, `sqlc` queries/bindings, `domain`, `repository/postgres`, DB/repo tests
- **Out of scope**: resolver logic (Ticket 02), service/HTTP routes (Ticket 03), `web/` (Ticket 04)

## Goal

Add the `device_group_rules` binding table and `clear_schedule` support across all policy/rule-group tables, enforcing schedule invariants in PostgreSQL and updating repository queries/methods.

## Deliverables

1. **Migration** (new Goose migration under `server/migrations/`):
   - Create `device_group_rules` symmetric with `device_rules`:
     `device_group_id`, `rule_id`, `override CHECK (override IN ('on', 'off'))`, `schedule_id REFERENCES schedules (id) ON DELETE SET NULL`, `clear_schedule BOOLEAN NOT NULL DEFAULT FALSE`, `deleted_at TIMESTAMPTZ`.
   - Add unique partial index `(device_group_id, rule_id) WHERE deleted_at IS NULL` and partial index `(schedule_id) WHERE schedule_id IS NOT NULL`.
   - Add `clear_schedule BOOLEAN NOT NULL DEFAULT FALSE` to `rule_groups`, `device_group_rule_groups`, `device_rule_groups`, and `device_rules`.
   - Add `CHECK (NOT (clear_schedule AND schedule_id IS NOT NULL))` to all 5 tables.
   - Add `CHECK (override = 'on' OR (NOT clear_schedule AND schedule_id IS NULL))` to all 4 binding tables.
   - Add `CHECK (is_active OR (NOT clear_schedule AND schedule_id IS NULL))` to `rule_groups`.
2. **Domain** (`server/internal/core/domain/`):
   - Add `ClearSchedule bool` to `Binding` and `RuleGroup`.
   - Add `GroupRules map[int64]Binding` to `Bindings`.
3. **SQL & `sqlc`** (`server/internal/features/rules/repository/postgres/queries/policy.sql` + `sqlc` bindings):
   - Add `ListGroupRuleBindings`, `SetGroupRuleBinding`, `RemoveGroupRuleBinding`.
   - Update `SetGroupBinding`, `SetDeviceBinding`, `SetRuleBinding`, `SetGroupPolicy` to persist `clear_schedule` (and clear `schedule_id = NULL, clear_schedule = FALSE` when `SetGroupPolicy` sets `is_active = false`).
   - Update `UnlinkSchedule` to clear `schedule_id = NULL` in all 5 tables (`WHERE schedule_id = $1`).
   - Update `DeleteBindingsForRule` to soft-delete in both `device_group_rules` and `device_rules`.
   - Keep `IsWorkspaceMember` query in `workspaces/repository/postgres/queries/workspaces.sql`.
4. **Repository** (`server/internal/features/rules/repository/postgres/`):
   - Load `GroupRules` in `ListBindings` (for both `device-group` and `device` scopes).
   - Add support for writing/removing `device_group_rules` bindings.
   - Keep `(*RulesRepository).IsWorkspaceMember` in `repository.go`.

## Rules

- Do **not** alter `rules` table (no global `rules.schedule_id`).
- Keep `ON DELETE SET NULL` on `schedule_id` — it must remain compatible with all `CHECK` constraints (`(false, 42)` -> `(false, NULL)` = inherit).
- Do **not** touch `clear_schedule = TRUE` rows in `UnlinkSchedule`.
- Keep all `RulesRepository` interface methods inline in `rules/service/service.go` (no single-use embedded sub-interfaces).
- Regenerate `sqlc` bindings with `sqlc v1.31.1` when available (`mise run sql-fmt`).

## Test cases (`should` observable behavior)

- should enforce `CHECK` in PostgreSQL rejecting `(clear_schedule: true, schedule_id: <id>)` on all 5 tables
- should enforce `CHECK` in PostgreSQL rejecting `override = 'off'` with `schedule_id` or `clear_schedule = true` on all 4 binding tables
- should enforce `CHECK` in PostgreSQL rejecting `rule_groups.is_active = false` with `schedule_id` or `clear_schedule = true`
- should turn `(clear_schedule: false, schedule_id: <id>)` into `(false, NULL)` without violating `CHECK` on schedule hard-delete (`ON DELETE SET NULL`)
- should reset `schedule_id = NULL` across all 5 tables on `UnlinkSchedule` without altering unrelated `clear_schedule = TRUE` rows
- should clear `schedule_id` and `clear_schedule` when `SetGroupPolicy` sets `is_active = false` on a scheduled rule group
- should soft-delete active rows in both `device_group_rules` and `device_rules` on `DeleteBindingsForRule`
- should load `GroupRules` bindings for both `device-group` and `device` policy scopes
