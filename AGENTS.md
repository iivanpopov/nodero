# Nodero

- **Architecture (`web/`)**: apply the `rofd`, `rofd-sveltekit`, and `rofd-styles` skills when placing files, creating domain modules, wiring SvelteKit loads or forms, or naming scoped CSS roles and states.
- **Design (`design/`, `packages/ui/`, `web/`)**: `design/` is the source of truth for visual design, tokens, and UI components (inspect with `core-design ui design` / `core-design validate design`). Read `docs/DESIGN.md` before adding or styling components, layouts, tokens, or motion.
- **Component tests (`packages/vessel/`, `packages/ui/`)**: read `packages/vessel/TESTING.md` before adding or editing headless primitive or UI wrapper tests.
- **Web platform (`packages/ui/`, `web/`)**: consult `modern-web-guidance` only for unfamiliar/new web platform APIs, complex accessibility, or performance issues; skip for routine layout and styling.
- **Verification**: run `pnpm check` (`vp check && pnpm lint:css`) after changes. Targeted tests: `pnpm --filter @iivanpopov/vessel exec vp test run <path>`, `pnpm --filter @nodero/ui exec vp test run <path>`, or `pnpm --filter web exec vp test run <path>`.
