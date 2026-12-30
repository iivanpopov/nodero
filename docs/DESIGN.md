# Design Guidelines

Rules for UI design and frontend components across `packages/ui` and `web`. Visual tokens and component specs live in [`design/`](../design/README.md) (source of truth for web, viewed with `core-design`).

## Layout and grouping

- **Do not use cards to group content.** Place sections and settings rows directly on `--background`.
- **Minimize dividers.** Use spacing (`gap`) and typography hierarchy instead of `border-bottom` lines or `<hr>` separators. Use a divider only where layout boundaries require separation (such as the app shell header/sidebar or separating non-interactive menu metadata from actions).
- **Keep copy terse and free of chrome.** Do not repeat the same explanation across a section header, empty state, and modal. Do not join metadata items with middle dots (`·`, e.g. `0 devices · 1 API key`). Skip decorative badges, redundant counts, duplicate action buttons, and extra bordered callout boxes.
- **Center page content in a container.** Keep `<main>` full-width so the scrollbar stays at the viewport edge, and center inner content with `max-width: 75rem; margin-inline: auto`.
- **Do not add top-level page titles.** Omit redundant visible page headings such as `Home`, `Devices`, `Rules`, or `Settings` inside the app shell; active navigation state and `<title>` already show where the user is.

## Style and tokens

- Dark Supabase-inspired palette with compact corners defined in `packages/ui/src/styles/tokens.css`:
  - `--radius-sm: 6px` for small controls and elements (`Checkbox`, `Badge`, `Code`, `Tooltip`, `Tabs.Tab`).
  - `--radius-md: 8px` for controls and overlays (`Button`, `IconButton`, `Input`, `Popover.Popup`, `Menu.Popup`, `Dialog.Popup`, `Table`).
  - `--radius-full: 9999px` for pills, spinners, and switches.
- Use `--control` and `--border` for secondary buttons. On hover, lightly tint the background and highlight the border with `--border-strong`.
- Keep destructive actions (`Button` and `Menu.Item` with `variant="danger"`) in `--danger` color by default, with a `--danger` border and subtle tint on hover and focus.
- **Standardize button variants and labels:**
  - `variant="primary"` — single primary affirmative submit/CTA in a dialog, form, empty state, or section (`Create`, `Save`, `Done`).
  - `variant="danger"` — destructive actions (`Delete`, `Revoke`), both on the trigger and the `AlertDialog` confirmation button.
  - `variant="secondary"` — secondary standalone actions.
  - `variant="ghost"` — `Cancel` in dialogs, nav/icon triggers, and footer actions inside popovers or comboboxes (e.g. `Create workspace` in the switcher dropdown).
  - **Labels:** use **verb + object** outside dialogs where context is not obvious (`Create workspace`, `Create API key`, `Delete workspace`), and a **short verb only** inside dialog/alert-dialog footers where the title already names the object (`Create`, `Save`, `Cancel`, `Done`, `Delete`, `Revoke`).
- Use `color-mix(in oklab, ...)` rather than `in oklch` when mixing neutral colors to avoid Chromium powerless-hue tinting.
- Keep `--danger` and text tokens at WCAG AA contrast (`>= 4.5:1`) against `--surface` and `--background`.

## Components

- Standardize reusable UI components in `packages/ui/src/components/{atoms,molecules,organisms}/<name>/` (`<name>.svelte`, `types.ts`, `index.ts`, `<name>.test.ts`). Do not duplicate one-off styled controls in `web`.
- Keep imports unidirectional (`atoms → molecules → organisms`, enforced in `vite.config.ts`), keep `packages/ui/src/index.ts` flat, and keep domain logic out of `packages/ui`.
- Use native HTML elements and platform APIs (`<dialog>`, `popover`, `commandfor`, `role="switch"`, `<hr aria-hidden="true">`). Target fresh Chromium; do not add legacy polyfills unless requested.
- **Disabled controls:** use `aria-disabled="true"` so controls stay focusable, hoverable, and tappable (`cursor: auto; opacity: 0.5;`); block pointer and keyboard activation in JS (including `keyup` for Space on checkboxes), and pair pending submits with `aria-busy="true"`, `<Spinner />`, and an early `return` in the handler. Explain non-obvious disabled states (multi-field forms, permissions, limits, unmet preconditions) with visible copy or a click/tap hint (`role="status"` or `Popover` so touch devices see it). Because `@iivanpopov/vessel`'s `Button` swallows `onclick` when `aria-disabled="true"`, attach `popovertarget` natively or render the hint outside that guard when opening an explanation popover.
- Use `min-block-size` instead of fixed `height` on controls that contain text.

### Component props

- Use a single `variant` prop to choose a complete visual treatment. Name variants by role. For example, `Typography` offers `title`, `heading`, `body`, `description`, and `caption`. Each defines its own size, weight, and color.
- Expose `size` only when the component supports multiple sizes independently of its variant.
- Keep functional states such as `disabled`, `invalid`, and `loading` separate from `variant`. Use native or ARIA attributes where applicable.
- Avoid props that toggle individual CSS properties, such as `mono`, `muted`, `bold`, or `selectable`. Use a variant for a distinct text role or style the semantic element directly. For example, `InputGroup.Text` rendered as `<code>` uses `--font-mono` and `user-select: all`.

### Overlay behavior

- Keep `Popover`, `Menu`, and `Combobox` non-modal. Let the browser dismiss an auto popover and activate the outside control in the same click or tap. Do not intercept outside clicks globally.
- When the background must be inert, use `Dialog` or `Drawer` backed by a native `<dialog>` opened with `showModal()` or `command="show-modal"`.
- Keep `Popover`, `Menu`, and `Combobox` anchored to their triggers on every screen size. Flip to the side with room and allow scrolling when the content cannot fit.
- Center `Dialog` and `AlertDialog` in the viewport with space around the edges. Reserve edge placement for an explicit `Drawer`.
- Adapt dimensions, spacing, and internal layout first. Screen width alone is never a reason to change modality, replace a popover with a dialog, or turn a dialog into a bottom sheet. Any change in interaction needs a specific user need.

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
