# Nodero Design System (`design/`)

Source of truth for Nodero's visual design, tokens, and UI components across `packages/ui` and `web`.

## Contents

- `variables.json` — 39 Figma-format design variables across 6 collections (`Colors`, `Spacing`, `Radius`, `Sizes`, `Typography`, `Motion`), each with `codeSyntax.WEB` mirroring `packages/ui/src/styles/tokens.css`.
- `document.json` — single `UI kit` page with 27 native-dark (`#121212`) boards (128 `COMPONENT` nodes, no duplication):
  - `Tokens` (Colors, Radius, Typography) and `Dimensions` (Spacing, Control heights, Icon sizes, Elevation & Focus).
  - `Icons` (`@iconify-json/hugeicons`) and all UI components from `packages/ui`.
- `fonts/` — local `Golos Text` and `Ioskeley Mono` `.woff2` fonts (auto-detected by `core-design`).

## Commands

```bash
# Open local viewer
core-design ui design --port 5173

# Validate document, variables, and scenes
core-design validate design

# List layers and component IDs
core-design list design

# Build static viewer
core-design build design --out ./dist-design

# Export a board to HTML/React/Vue/JSON
core-design export design --node Kit:Button --format json
```
