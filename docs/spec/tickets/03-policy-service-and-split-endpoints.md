# Ticket 03: Policy service invariants and split HTTP endpoints

- **Spec**: [policy-overrides-and-schedules.md](../policy-overrides-and-schedules.md)
- **Target size**: ~300–400 LOC
- **Scope**: `server/internal/features/rules/service/policy.go`, `server/internal/features/rules/service/service.go`, `server/internal/features/rules/transport/http/{handler,policy}.go`, tests
- **Out of scope**: migrations/SQL (Ticket 01), resolver internals (Ticket 02), `web/` (Ticket 04)

## Goal

Replace the single polymorphic `PUT /workspaces/{workspace_id}/policies/{scope}/{id}` endpoint with 5 explicit routes and enforce all request/binding invariants in the service before touching the database.

## Deliverables

1. **HTTP routes** (`transport/http/handler.go`, `transport/http/policy.go`):
   - Keep `GET /workspaces/{workspace_id}/policies/{scope}/{id}` (`scope`: `device-group` | `device`).
   - Add:
     - `PUT /workspaces/{workspace_id}/rule-groups/{id}/policy` — `{ is_active, schedule_id?, clear_schedule? }`
     - `PUT /workspaces/{workspace_id}/device-groups/{id}/policies/rule-groups/{rule_group_id}` — `{ override, schedule_id?, clear_schedule? }`
     - `PUT /workspaces/{workspace_id}/device-groups/{id}/policies/rules/{rule_id}` — `{ override, schedule_id?, clear_schedule? }`
     - `PUT /workspaces/{workspace_id}/devices/{id}/policies/rule-groups/{rule_group_id}` — `{ override, schedule_id?, clear_schedule? }`
     - `PUT /workspaces/{workspace_id}/devices/{id}/policies/rules/{rule_id}` — `{ override, schedule_id?, clear_schedule? }`
   - Remove old `PUT /workspaces/{workspace_id}/policies/{scope}/{id}`.
   - Add `clear_schedule` to `BindingDTO`.
2. **Service methods & invariants** (`service/policy.go`):
   - Run pure invariant validation **before** `IsWorkspaceMember` and **before** `WithinTransaction`.
   - Reject `clear_schedule: true` with `schedule_id != nil` (`apperr.ErrInvalidArgument` -> `400`).
   - Reject `override == "off"` with `schedule_id != nil` or `clear_schedule == true`.
   - Reject `override == "inherit"` with `schedule_id != nil` or `clear_schedule == true`.
   - Reject `rule-group` policy with `is_active: false` and `schedule_id != nil` or `clear_schedule == true`.
   - Hold `LockSchedule` (`FOR SHARE`) until commit whenever `schedule_id != nil`.
   - In `ResolvePolicy`, store only active schedule IDs in `activeSchedules`.
3. **Tests**:
   - Service/HTTP tests covering the cases below.

## Rules

- Do **not** introduce a `requireMember` wrapper — inline `IsWorkspaceMember` checks matching `variables.go` and `rule_groups.go`.
- Keep all `RulesRepository` methods directly in `service/service.go` (no embedded sub-interface).
- Preserve `GET /policies/{scope}/{id}` returning `200 OK` with `compilation_error` and `compiled_count: 0` when `compiler.CompilePolicy` returns `*compiler.TemplateError`.
- Keep `SaveSchedule` validation before `IsWorkspaceMember`.

## Test cases (`should` observable behavior)

- should reject (`400`) when `clear_schedule` is `true` and `schedule_id` is provided
- should reject (`400`) when `override` is `off` and `schedule_id` is provided
- should reject (`400`) when `override` is `off` and `clear_schedule` is `true`
- should reject (`400`) when `override` is `inherit` and `schedule_id` is provided or `clear_schedule` is `true`
- should reject (`400`) when rule-group policy sets `is_active: false` with `schedule_id` or `clear_schedule: true`
- should return `204` and soft-delete the binding when `override` is `inherit`
- should return `204` when setting a single rule override on a `device-group` via `PUT /device-groups/{id}/policies/rules/{rule_id}`
- should return `404` when `schedule_id`, `rule_id`, `rule_group_id`, `device_id`, or `device_group_id` does not exist in the workspace
- should return `200` with `compilation_error` and `compiled_count: 0` when `GET /policies/{scope}/{id}` hits a `*compiler.TemplateError`
