# Ticket 04: Web API client and UI follow-up for split policy endpoints

- **Spec**: [policy-overrides-and-schedules.md](../policy-overrides-and-schedules.md)
- **Target size**: ~250–400 LOC (excluding generated API files)
- **Scope**: `web/generated/api/*`, policy UI components/hooks, `web/test/browser/schedules.browser.ts`, `web/test/browser/devices/device-groups.browser.ts`
- **Out of scope**: backend changes (Tickets 01–03)

## Goal

Regenerate the web API client for the 5 split policy endpoints and `clear_schedule`, enable single-rule overrides on device groups, and update browser tests.

## Deliverables

1. Regenerate `web/generated/api/*` from the running backend OpenAPI schema (`mise run web-generate`).
2. Replace calls to the removed `PUT /policies/{scope}/{id}` route with the matching explicit endpoint.
3. Expose single-rule `inherit` / `on` / `off` controls in the `device-group` policy view.
4. Expose 3-state schedule selection in the UI: inherit (`clear_schedule: false, schedule_id: null`), always on 24x7 (`clear_schedule: true`), or a specific schedule (`schedule_id: <id>`).
5. Disable/clear schedule controls when `override === 'off'` or `is_active === false`.
6. Update browser tests for the new routes and states.

## Rules

- Follow repository `rofd`, `rofd-sveltekit`, and `rofd-styles` conventions in `web/`.
- Read `docs/DESIGN.md` before styling or adding UI controls.
- Never send `(clear_schedule: true, schedule_id: <id>)` or schedule fields when `override === 'off'` / `override === 'inherit'` / `is_active === false`.
- Verify with `pnpm check` and targeted browser tests.

## Test cases (`should` observable behavior)

- should call `PUT /rule-groups/{id}/policy` with `{ is_active, schedule_id?, clear_schedule? }` when toggling a rule group globally
- should call `PUT /device-groups/{id}/policies/rules/{rule_id}` when overriding a single rule on a device group
- should call `PUT /devices/{id}/policies/rules/{rule_id}` when overriding a single rule on a device
- should send `clear_schedule: true` (without `schedule_id`) when the user selects always-on (24x7)
- should send neither `schedule_id` nor `clear_schedule` when the user resets a binding to inherit
- should clear/hide schedule selection when `override` is switched to `off` or `is_active` is switched to `false`
- should keep policy bindings editable when `GET /policies/{scope}/{id}` returns `200` with `compilation_error`
