# Design Guidelines

Rules for UI design and frontend components across `packages/ui` and `web`.

## Layout and grouping

- **Do not use cards to group content.** Place sections and settings rows directly on `--background`.
- **Minimize dividers.** Use spacing (`gap`) and typography hierarchy instead of `border-bottom` lines or `<hr>` separators. Use a divider only where layout boundaries require separation (such as the app shell header/sidebar or separating non-interactive menu metadata from actions).
- **Center page content in a container.** Keep `<main>` full-width so the scrollbar stays at the viewport edge, and center inner content with `max-width: 75rem; margin-inline: auto`.
- **Do not add top-level page titles.** Omit redundant visible page headings such as `Home`, `Devices`, `Rules`, or `Settings` inside the app shell; active navigation state and `<title>` already show where the user is.

## Style and tokens

- Dark Supabase-inspired palette with tighter corners defined in `packages/ui/src/styles/tokens.css`:
  - `--rounded-md: 4px` for controls (`Button`, `IconButton`, `Menu.Item`).
  - `--rounded-lg: 6px` for overlays (`Popover.Popup`, `Menu.Popup`, `Dialog.Popup`).
  - `--rounded-full: 999px` for pills and switches.
- Keep `outline` buttons transparent at rest and on hover; only highlight the border to `--border-highlight`.
- Keep destructive actions (`Button` and `Menu.Item` with `variant="danger"`) in `--danger` color by default, with a `--danger` border and subtle tint on hover and focus.
- Use `color-mix(in oklab, ...)` rather than `in oklch` when mixing neutral colors to avoid Chromium powerless-hue tinting.
- Keep `--danger` and text tokens at WCAG AA contrast (`>= 4.5:1`) against `--surface` and `--background`.

## Components

- Standardize reusable UI components in `packages/ui/src/components/{atoms,molecules,organisms}/<name>/` (`<name>.svelte`, `types.ts`, `index.ts`, `<name>.test.ts`). Do not duplicate one-off styled controls in `web`.
- Keep imports unidirectional (`atoms → molecules → organisms`, enforced in `vite.config.ts`), keep `packages/ui/src/index.ts` flat, and keep domain logic out of `packages/ui`.
- Use native HTML elements and platform APIs (`<dialog>`, `popover`, `commandfor`, `role="switch"`, `<hr aria-hidden="true">`). Target fresh Chromium; do not add legacy polyfills unless requested.
- For `aria-disabled="true"`, block pointer and keyboard activation in JS (including `keyup` for Space on checkboxes).
- Use `min-block-size` instead of fixed `height` on controls that contain text.

## Motion

- Support both OS `prefers-reduced-motion: reduce` and the app-level `data-motion="reduced"` override on `<html>` (persisted in `localStorage` under `nodero_reduce_motion` and applied before first paint in `web/src/app.html`).
- When enabling `data-motion="reduced"` from the Settings switch, wait for the switch's own transition (`element.getAnimations({ subtree: true })`) before setting the attribute so the thumb does not jump. Do not use `requestAnimationFrame` or timeout delays for this.
- Keep non-motion transitions short (`<= 0.15s`) and use compositor-friendly properties (`opacity`, `translate`, `scale`).

## Accessibility and semantics

- Give every route a unique `<title>`.
- Use real heading elements (`<h1>`–`<h6>`) for headings that are rendered (including `<h1>` inside modal `<dialog>` titles).
- Do not use `title` attributes as tooltips.
- Do not add skip links for short navigation shells.
- Use logical CSS properties (`padding-inline-end`, `border-inline-end`, `margin-inline-start`, `position-area: inline-end ...`).
