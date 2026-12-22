import { oxfmt } from "@iivanpopov/oxfmt"
import { defineConfig } from "vite-plus"

export default defineConfig({
  fmt: oxfmt({
    svelte: true,
    ignorePatterns: [
      "web/generated/**",
      "desktop/src-tauri/**",
      "server/**",
      "master/**",
      "slave/**",
      "**/.svelte-kit/**",
      "**/build/**",
    ],
  }),
  lint: {
    plugins: ["oxc", "typescript", "unicorn", "import"],
    jsPlugins: [{ name: "vite-plus", specifier: "vite-plus/oxlint-plugin" }],
    ignorePatterns: [
      "web/generated/**",
      "desktop/src-tauri/**",
      "server/**",
      "master/**",
      "slave/**",
      "**/.svelte-kit/**",
      "**/build/**",
      "**/dist/**",
    ],
    categories: {
      correctness: "error",
    },
    rules: {
      "vite-plus/prefer-vite-plus-imports": "error",
    },
  },
})
