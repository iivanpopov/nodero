# Policies, Overrides, and Schedules

## Status

Approved specification — pending implementation.

## Scope & Out of Scope

- **In scope (backend)**: migration, `sqlc` queries/bindings, `domain`, `repository/postgres`, `service`, `transport/http`, and Go tests.
- **Follow-up (`web/`)**: generated API client (`web/generated/api/*`) and browser tests (`web/test/browser/schedules.browser.ts`, `web/test/browser/devices/device-groups.browser.ts`) still call the old `PUT /policies/{scope}/{id}` route and must be updated after the backend routes change.
- **Naming kept as-is**: `PolicyNotAttached` (`"Not attached"`) remains the fallback reason when neither device nor device-group layer has an explicit `on` (it represents "not enabled anywhere along the path").
- **Not changed in this spec**: global `rules` table does not have a `schedule_id` column (only `rule_groups` and the 4 binding tables do).

## 1. Public API

The single `PUT /workspaces/{workspace_id}/policies/{scope}/{id}` endpoint is split into explicit routes so invalid `scope`/`target` combinations are impossible at the route and schema level.

| Method & Path                                                                            | Request Body                                   | Purpose                                             |
| ---------------------------------------------------------------------------------------- | ---------------------------------------------- | --------------------------------------------------- |
| `GET /workspaces/{workspace_id}/policies/{scope}/{id}`                                   | — (`scope`: `device-group` \| `device`)        | Return resolved policy for a device group or device |
| `PUT /workspaces/{workspace_id}/rule-groups/{id}/policy`                                 | `{ is_active, schedule_id?, clear_schedule? }` | Set global switch and schedule of a rule group      |
| `PUT /workspaces/{workspace_id}/device-groups/{id}/policies/rule-groups/{rule_group_id}` | `{ override, schedule_id?, clear_schedule? }`  | Bind a rule group to a device group                 |
| `PUT /workspaces/{workspace_id}/device-groups/{id}/policies/rules/{rule_id}`             | `{ override, schedule_id?, clear_schedule? }`  | Bind a single rule to a device group                |
| `PUT /workspaces/{workspace_id}/devices/{id}/policies/rule-groups/{rule_group_id}`       | `{ override, schedule_id?, clear_schedule? }`  | Bind a rule group to a device                       |
| `PUT /workspaces/{workspace_id}/devices/{id}/policies/rules/{rule_id}`                   | `{ override, schedule_id?, clear_schedule? }`  | Bind a single rule to a device                      |

Statuses for every `PUT`:

- `204 No Content` — applied (for `override: "inherit"`, active binding row is soft-deleted).
- `400 Bad Request` — invariant violation.
- `404 Not Found` — missing workspace membership, owner, target rule/group, or schedule.

`GET /workspaces/{workspace_id}/policies/{scope}/{id}` compilation error behavior:

- If `compiler.CompilePolicy` returns `*compiler.TemplateError` (e.g. fan-out or `MaxDeviceRules` exceeded), the handler still returns `200 OK` with `groups`, `rules`, `compiled_count: 0`, and `compilation_error` populated so bindings remain editable to fix the overflow.

### `BindingDTO`

Used in `GET /policies/...` responses (and the binding `PUT` request bodies):

- `override`: `"inherit" | "on" | "off"`
- `schedule_id?: number` (`minimum: 1`)
- `clear_schedule?: boolean`

Schedule state mapping (identical across API and DB):

| `clear_schedule`  | `schedule_id`    | Meaning                                    |
| ----------------- | ---------------- | ------------------------------------------ |
| `false` / omitted | `null` / omitted | Inherit schedule from parent / lower layer |
| `true`            | `null` / omitted | Explicitly no schedule (always on, 24x7)   |
| `false` / omitted | `42`             | Apply schedule `42`                        |
| `true`            | `42`             | **Invalid** (`400` + DB `CHECK`)           |

> Why flat fields instead of a tagged union: neither Go/Huma nor PostgreSQL has native sum types. Keeping the exact `(clear_schedule, schedule_id)` pair end-to-end avoids conversion glue and stays compatible with `ON DELETE SET NULL`.

## 2. Database Schema & Invariants

### Changes

- Add table `device_group_rules` (symmetric with `device_rules`):
  - `device_group_id BIGINT NOT NULL REFERENCES device_groups (id) ON DELETE CASCADE`
  - `rule_id BIGINT NOT NULL REFERENCES rules (id) ON DELETE CASCADE`
  - `override TEXT NOT NULL CHECK (override IN ('on', 'off'))`
  - `schedule_id BIGINT REFERENCES schedules (id) ON DELETE SET NULL`
  - `clear_schedule BOOLEAN NOT NULL DEFAULT FALSE`
  - `deleted_at TIMESTAMPTZ`
  - Unique partial index on `(device_group_id, rule_id) WHERE deleted_at IS NULL`
  - Partial index on `(schedule_id) WHERE schedule_id IS NOT NULL`
- Add `clear_schedule BOOLEAN NOT NULL DEFAULT FALSE` to:
  - `rule_groups`
  - `device_group_rule_groups`
  - `device_rule_groups`
  - `device_rules`

### Invariants (enforced in both service -> `400` and DB `CHECK`)

1. **No conflicting schedule state** (all 5 tables):
   `CHECK (NOT (clear_schedule AND schedule_id IS NOT NULL))`
2. **No schedule on `off` bindings** (all 4 binding tables):
   `CHECK (override = 'on' OR (NOT clear_schedule AND schedule_id IS NULL))`
3. **No schedule on globally disabled rule group** (`rule_groups`):
   `CHECK (is_active OR (NOT clear_schedule AND schedule_id IS NULL))`
   When setting `is_active: false` via `PUT /rule-groups/{id}/policy`, the request must omit `schedule_id` and `clear_schedule`, and the SQL update sets `schedule_id = NULL, clear_schedule = FALSE` so disabling an already-scheduled group succeeds without violating the `CHECK`.
4. **No schedule on `inherit` bindings** (API/service):
   when `override == "inherit"`, both `schedule_id == nil` and `clear_schedule == false` are required.
5. **Delete & concurrency behavior**:
   - `Set*Policy` / binding writes hold `LockSchedule` (`FOR SHARE`) until commit whenever `schedule_id != nil`, preventing a concurrent `DeleteSchedule` from leaving a stale reference.
   - `ON DELETE SET NULL` on `schedule_id` turns `(false, 42)` into `(false, NULL)` (inherit) without breaking any `CHECK`.
   - `DeleteSchedule` soft-deletes the schedule and runs `UnlinkSchedule` in the same transaction, resetting `schedule_id = NULL` in all 5 tables (`WHERE schedule_id = $1`, which leaves `clear_schedule = TRUE` rows untouched).
   - `DeleteBindingsForRule` soft-deletes rows in both `device_group_rules` and `device_rules`.
   - `DeleteBindingsForRuleGroups` soft-deletes rows in both `device_group_rule_groups` and `device_rule_groups`.

## 3. Semantics: Two Independent Inheritance Axes

Availability (`on`/`off`) and schedule (`schedule_id`/`clear_schedule`) are resolved independently. In the current `resolver.go` both axes are coupled inside `policyPath.resolve`; implementation should split them into explicit, separate helpers (e.g. `resolveEnabled` and `resolveSchedule`). The only coupling between the axes is the invariant above: you cannot attach or clear a schedule on an `off` binding.

### What each level controls

- **Global master switch** (`rule_groups.is_active`, `rules.is_active`):
  - When `true`, the group/rule is available to be turned on or off per device group or per device.
  - When `false`, it is off across the entire workspace (e.g. draft or workspace-wide pause) and cannot be turned on by a single device or device group.
- **Device group** (`device_group_rule_groups`, `device_group_rules`):
  - Can set `inherit` / `on` / `off` for any rule group or any single rule — affects **only that device group** (and devices in it unless overridden).
- **Device** (`device_rule_groups`, `device_rules`):
  - Can set `inherit` / `on` / `off` for any rule group or any single rule — affects **only that device**.

### Axis 1: Enabled / Disabled precedence (highest to lowest)

1. `globalOff`: any ancestor `rule_group.is_active == false` -> `Off: rule group`; or `rule.is_active == false` -> `Off: rule`.
2. **Device layer**: nearest explicit `on`/`off` along the rule-group path; for a rule, `device_rules` overrides the rule's group path.
3. **Device-group layer**: nearest explicit `on`/`off` along the rule-group path; for a rule, `device_group_rules` overrides the rule's group path.
4. Otherwise (no explicit `on` anywhere): `Not attached`.

### Axis 2: Schedule precedence (3 layers: `device` > `device-group` > `rule-group`)

Each layer tracks a resolved schedule state (`unset`, `schedule(id)`, or `cleared`):

- Walking from root rule group to child (and then to the rule binding):
  - `schedule_id != nil` sets the layer to `schedule(id)`.
  - `clear_schedule == true` sets the layer to `cleared` (always-on, overriding parent schedules).
  - `(false, nil)` leaves the layer unchanged (inherits from parent).
  - `override == "off"` does not change the schedule layer (and cannot store a schedule).
- Effective schedule picks the first layer from highest to lowest that is **not `unset`**:
  1. `device` (`schedule(id)` -> use `id`; `cleared` -> `nil`, stops search!)
  2. `device-group` (`schedule(id)` -> use `id`; `cleared` -> `nil`, stops search!)
  3. `rule-group` (`schedule(id)` -> use `id`; `cleared` -> `nil`, stops search!)
  4. All `unset` -> `nil` (no schedule, always on).

Consequence:

- `device` always beats `device-group`, even when `device` sets its schedule on a parent rule group and `device-group` sets its schedule on a specific rule inside that group.
- Because `cleared` stops the search across lower layers too, a device (or device group) setting `on` + `clear_schedule: true` overrides even a global `rule-group` schedule and runs 24x7.

### Schedule evaluation (`Schedule.ActiveAt`)

- Compares local wall clock time in `schedule.Timezone` using half-open intervals `[Start, End)` (so adjacent slots like `10:00-12:00` and `12:00-24:00` do not overlap; `24:00` matches all `"00:00".."23:59"`).
- On a repeated DST fallback hour, **both occurrences** of the local hour match; on a skipped spring-forward hour, the missing hour does not match.
- An invalid/unloadable timezone evaluates as `false`.
- `activeSchedules` stores **only** active schedule IDs (missing key defaults to `false`).

### Final `PolicyState` reason order

1. `Off: rule group` / `Off: rule` (`globalOff`)
2. `Off: device` (`deviceOverride == "off"`)
3. `Off: device group` (`deviceOverride == ""` and `groupOverride == "off"`)
4. `Not attached` (not selected by either layer)
5. `Off: schedule` (effective `ScheduleID != nil` and not active at evaluation time)
6. `Active` (`Active = true`)

### Special cases

- **Rule in multiple groups**: each membership produces its own `RuleState` in the policy response; the compiled policy includes the rule **once** if at least one path is active.
- **Rule with no groups**: evaluated from virtual root `0` (empty `policyPath`), so it can be enabled/disabled directly via `device_group_rules` or `device_rules`.

## 4. Test Cases (observable behavior)

In Go these are implemented as table-driven `t.Run(...)` subtests asserting observable state and errors.

### Override precedence

- should report `Not attached` when no binding exists on any ancestor or rule
- should enable a rule when an ancestor rule group is `on` for its device group
- should keep a globally disabled rule group off even when a device or device group sets explicit `on` on a subgroup or rule
- should keep a globally disabled rule off even when a device or device group sets explicit `on`
- should allow a device group to disable a single rule inside an enabled rule group (without affecting other device groups)
- should allow a device group to enable a single rule inside a disabled device-group binding
- should let a device override beat a device-group override in both directions (`device off` beats `group on`, `device on` beats `group off`)
- should let a device rule override beat a device group rule override
- should let a device rule override beat a device rule-group override
- should let a device-group rule override beat a device-group rule-group override
- should leave sibling subgroups unaffected when one subgroup overrides its parent
- should ignore device bindings when resolving `device-group` scope (`device-group` sees only its own group and rule bindings)
- should resolve a shared rule per group membership and compile it only once when at least one path is active
- should allow direct device or device-group override on a rule with no groups

### Schedules & `clear_schedule`

- should prefer `device` schedule over `device-group` and `rule-group` schedules
- should prefer `device-group` schedule over `rule-group` schedule
- should keep an ancestor `device` schedule when a child rule group or rule sets a `device-group` schedule
- should inherit parent schedule when a child sets `on` with `schedule_id: null` and `clear_schedule: false`
- should clear an inherited same-layer schedule and run always-on when a child sets `on` with `clear_schedule: true`
- should clear a lower-layer schedule (e.g. `rule-group` schedule) when `device` or `device-group` sets `on` with `clear_schedule: true`
- should allow a child rule group to clear its parent rule group's global schedule via `clear_schedule: true`
- should clear existing `schedule_id` / `clear_schedule` when a rule group is switched to `is_active: false`
- should return `Off: schedule` when the effective schedule is inactive at evaluation time
- should treat both occurrences of a repeated DST fallback hour as active
- should not leak any schedule to descendants from an `off` binding
- should revert bindings to inherit (`schedule_id = NULL`) when a schedule is deleted via `UnlinkSchedule`, without altering unrelated `clear_schedule = TRUE` rows

### API & DB invariants

- should reject (`400`) when `clear_schedule` is `true` and `schedule_id` is provided
- should reject (`400`) when `override` is `off` and `schedule_id` is provided
- should reject (`400`) when `override` is `off` and `clear_schedule` is `true`
- should reject (`400`) when `override` is `inherit` and `schedule_id` is provided or `clear_schedule` is `true`
- should reject (`400`) when rule-group policy sets `is_active: false` with `schedule_id` or `clear_schedule: true`
- should return `204` and soft-delete the binding when `override` is `inherit`
- should return `404` when `schedule_id`, `rule_id`, `rule_group_id`, `device_id`, or `device_group_id` does not exist in the workspace
- should return `200` with `compilation_error` and `compiled_count: 0` when `GET /policies/...` hits a `*compiler.TemplateError`
- should soft-delete both `device_group_rules` and `device_rules` when a rule is deleted
- should enforce `CHECK` constraints in PostgreSQL when invalid `(clear_schedule, schedule_id)` or `(override, schedule)` rows are inserted directly

## 5. Implementation Conventions (from review)

- Keep pure input validation before `IsWorkspaceMember` and before opening DB transactions (matches `CreateVariable`, `UpdateVariable`, `SaveSchedule`).
- Keep `-- name: IsWorkspaceMember :one` in `workspaces/repository/postgres/queries/workspaces.sql` and `(*RulesRepository).IsWorkspaceMember` in `rules/repository/postgres/repository.go`.
- Keep all `RulesRepository` methods directly in `rules/service/service.go` (no single-use embedded sub-interfaces).
- Inline `IsWorkspaceMember` checks in service methods (no `requireMember` wrapper).
- Store only active schedule IDs in `activeSchedules` (`if schedule.ActiveAt(at) { ... = true }`).
- Validate referencing rules on `UpdateVariable` under `LockWorkspaceVariables` advisory lock so updates cannot exceed `MaxTemplateFanOut`.
- Format/regenerate SQL bindings with `sqlc` (`v1.31.1`) when available in `PATH` (`mise run sql-fmt`).
