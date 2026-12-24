import { oxfmt } from "@iivanpopov/oxfmt"
import { oxlint } from "@iivanpopov/oxlint"
import { rofd } from "@rofd/lint"
import { defineConfig } from "vite-plus"

const IGNORE_PATTERNS = [
  "web/generated/**",
  "desktop/src-tauri/**",
  "server/**",
  "master/**",
  "slave/**",
  "**/build/**",
]

export default defineConfig({
  fmt: oxfmt({
    svelte: true,
    ignorePatterns: [...IGNORE_PATTERNS, "**/.svelte-kit/**"],
  }),
  lint: oxlint(
    {
      vitePlus: true,
      svelte: true,
      ignorePatterns: IGNORE_PATTERNS,
    },
    rofd({
      files: ["{web,desktop}/src/**/*.{ts,js,svelte}"],
      sveltekit: true,
    }),
  ),
})
