# Component Testing

Rules for writing component tests across `packages/vessel` and `packages/ui`.

## Ownership split

- **`packages/vessel`**: test behavior, ARIA attributes, keyboard navigation, controlled state (`bind:open`, `bind:value`), attachments, context guards, and full polymorphic parity.
- **`packages/ui`**: test visual styling, design tokens, transitions/animations, `nds-*` class merging (default and `render`), and components unique to `@nodero/ui` (`Badge`, `Typography`, `IconButton`, `Input`, `CopyButton`, `Empty`, `InputGroup`).

## Contract suites for polymorphic components (`packages/vessel`, `packages/ui`)

Every polymorphic component runs its test suite twice — first against its default rendering, then against its polymorphic `render` rendering — via `describeContract` from `tests/contract.ts` (present in both `packages/vessel/tests/contract.ts` and `packages/ui/tests/contract.ts`).

### Fixture layout

Place paired fixtures under `tests/fixtures/<component>/`:

- `default.svelte` — renders default elements.
- `polymorphic.svelte` — renders every polymorphic part through `{#snippet render(props)}` using alternate tags where valid (e.g. `<a>`, `<section>`, `<li>`, `<textarea>`, `<h2>`, `<div>`).
- Additional single-purpose fixtures (`bare.svelte`, `form.svelte`, `pair.svelte`, `button-typography.svelte`) live beside them when a scenario tests a separate structure.

Keep each fixture's `Props` interface local to its `<script lang="ts">` block and use it to type `$props()`. Do not export it.

Give `default.svelte` and `polymorphic.svelte` matching props (including `attachments?: AttachmentLog`) and the same `data-testid` attributes. `describeContract` infers the shared props from the component types through `Component<Props>`.

Pass the Svelte API props from `tests/contract.ts` on **every DOM-rendering component and sub-component** in both fixtures.

- `class={[SVELTE_API_CLASS, SVELTE_API_CONDITIONAL_CLASS]}`
- `style={SVELTE_API_STYLE}`
- `--test-api-token="<part>"` (unique per sub-component so CSS inheritance from an ancestor cannot mask a dropped prop; inside literal `<table>`/`<thead>`/`<tbody>`/`<tfoot>`/`<tr>` tags in `render`, pass `--test-api-token: <part>` via `style` because Svelte's `<svelte-css-wrapper>` is foster-parented by the HTML parser)
- `{@attach attach("<part>")}`

### Test structure

1. **Contract suite (`describeContract`)**: pass `{ default, polymorphic }` to `describeContract` and place every shared behavior, ARIA, keyboard, state, design-system (`nds-*`/tokens/animations in `packages/ui`), and Svelte API test inside the callback. Include one `it("Should support class, style, --style-props, and @attach on every part", ...)` calling `expectSvelteApi` for every sub-component and `expectAttachmentsCleared` after `unmount()`.
2. **Polymorphic-only assertions**: add one standalone `it` after `describeContract` asserting custom tag names, omitted native-only defaults (such as `type="button"` on links), and custom ID syncing.
3. **Standalone cases**: add structural edge cases (`bare`, `form`, `pair`, `button-typography`) and missing-context `toThrow()` checks outside `describeContract`.

Non-polymorphic components (`Switch`, `Spinner`) use a `default.svelte` fixture with the same Svelte API test and flat `it("Should ...", ...)` cases without `describeContract`.

### Completion bar

A component test change is complete when every DOM-rendering component and sub-component passes `expectSvelteApi` + `expectAttachmentsCleared` in both `default` and `polymorphic` runs, every polymorphic part is exercised inside `polymorphic.svelte`, Chromium tests pass, and `svelte-check` plus `vp lint` report zero diagnostics.
