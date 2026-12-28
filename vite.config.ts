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
    ignorePatterns: [...IGNORE_PATTERNS, "**/.svelte-kit/**", ".agents/**"],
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
      overrides: [
        {
          files: ["**/*.{ts,js,svelte}"],
          rules: {
            "rofd/only-why-comments": "error",
          },
        },
      ],
    }),
    {
      overrides: [
        {
          files: ["packages/vessel/src/**/*.{ts,js,svelte}"],
          rules: {
            "no-restricted-imports": [
              "error",
              {
                patterns: [
                  {
                    group: ["@nodero/ui", "@nodero/ui/**"],
                    message: "Vessel must not depend on the UI package.",
                  },
                  {
                    regex: "^\\.\\./(?:.*\\/)?(?:packages/ui|ui/src|web|desktop)(?:/|$)",
                    message: "Vessel must not import from the UI package or applications.",
                  },
                ],
              },
            ],
          },
        },
        {
          files: ["packages/ui/src/components/atoms/**/*.{ts,js,svelte}"],
          rules: {
            "no-restricted-imports": [
              "error",
              {
                patterns: [
                  {
                    group: [
                      "**/atoms",
                      "**/atoms/**",
                      "**/molecules",
                      "**/molecules/**",
                      "**/organisms",
                      "**/organisms/**",
                    ],
                    message: "Atoms must not import other components.",
                  },
                  {
                    regex: "^\\.\\./[^.]",
                    message: "Atoms must not import other atoms.",
                  },
                ],
              },
            ],
          },
        },
        {
          files: ["packages/ui/src/components/molecules/**/*.{ts,js,svelte}"],
          rules: {
            "no-restricted-imports": [
              "error",
              {
                patterns: [
                  {
                    group: ["**/organisms", "**/organisms/**"],
                    message: "Molecules must not import from organisms.",
                  },
                ],
              },
            ],
          },
        },
      ],
    },
  ),
})
