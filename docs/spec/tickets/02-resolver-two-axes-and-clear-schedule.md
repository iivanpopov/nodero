# Ticket 02: Two-axis policy resolver (`device-group` rules and `clear_schedule`)

- **Spec**: [policy-overrides-and-schedules.md](../policy-overrides-and-schedules.md)
- **Target size**: ~200–300 LOC
- **Scope**: `server/internal/features/rules/service/resolver.go`, `server/internal/features/rules/service/resolver_test.go`
- **Out of scope**: migrations/SQL (Ticket 01), HTTP routes/service validation (Ticket 03), `web/` (Ticket 04)

## Goal

Refactor `policyResolver` to separate enabled-state inheritance and schedule inheritance into two independent, explicit helpers, and add support for `device_group_rules` bindings and `clear_schedule`.

## Deliverables

1. **Axis 1 (enabled/disabled resolution)**:
   - Evaluate independently in order: global disabled state -> device layer -> device-group layer -> `Not attached`.
   - Apply device-group rule overrides at the device-group layer and device rule overrides at the device layer.
2. **Axis 2 (schedule resolution)**:
   - Track each layer (`device`, `device-group`, `rule-group`) as a 3-state value: unset, assigned schedule, or explicitly cleared.
   - Pick the first non-unset layer in priority order `device > device-group > rule-group`.
   - Stop searching lower layers when a higher layer is explicitly cleared (effective schedule is absent, runs 24x7).
3. **Final state assembly**:
   - Preserves reason order: `globalOff` -> `Off: device` -> `Off: device group` -> `Not attached` -> `Off: schedule` -> `Active`.
   - Keeps `PolicyNotAttached` as the fallback reason.
   - Ignores `bindings.Devices` and `bindings.Rules` when resolving `device-group` scope (`forDevice == false`).
4. **Tests**:
   - Table-driven `t.Run(...)` unit tests covering the cases below.

## Rules

- Pure domain logic only — no database or HTTP dependencies in `resolver.go`.
- `device` always beats `device-group`, including when `device` overrides a parent rule group and `device-group` overrides a rule inside it.
- An `off` binding must never modify or leak a schedule layer to descendants.
- `activeSchedules` contains only active schedule IDs (missing key defaults to `false`).
- Keep `resolver.go` readable with clear blank-line separation between logical blocks.

## Test cases (`should` observable behavior)

- should allow a device group to disable a single rule inside an enabled rule group (without affecting sibling rules)
- should allow a device group to enable a single rule inside a disabled device-group binding
- should let a device rule override beat a device-group rule override in both directions (`off` over `on`, `on` over `off`)
- should let a device rule-group override beat a device-group rule override (both enabled state and schedule)
- should ignore `device` group and rule bindings when resolving `device-group` scope
- should inherit parent schedule when a child sets `on` with `schedule_id: nil` and `clear_schedule: false`
- should clear an inherited same-layer schedule and run always-on when a child sets `on` with `clear_schedule: true`
- should clear a lower-layer schedule (e.g. `rule-group` schedule) when `device` or `device-group` sets `on` with `clear_schedule: true`
- should allow a child rule group to clear its parent rule group's global schedule via `clear_schedule: true`
- should not leak any schedule to descendants from an `off` binding
