import { svelte } from "@sveltejs/vite-plugin-svelte"
import { defineConfig } from "vite-plus"
import { playwright } from "vite-plus/test/browser-playwright"

export default defineConfig({
  plugins: [svelte()],
  optimizeDeps: {
    include: ["vite-plus/test/browser"],
  },
  test: {
    include: ["src/**/*.test.ts", "tests/**/*.test.ts"],
    setupFiles: ["./tests/setup.ts"],
    browser: {
      enabled: true,
      headless: true,
      provider: playwright(),
      viewport: { width: 1024, height: 768 },
      instances: [{ browser: "chromium" }],
    },
  },
})
