import { defineConfig } from "@playwright/test"

const BASE_URL = "http://127.0.0.1:4173"
const DEV_SERVER = "pnpm exec vp dev --host 127.0.0.1 --port 4173 --strictPort --bypass-lock"

export default defineConfig({
  testDir: "./test/browser",
  testMatch: "**/*.browser.ts",
  outputDir: "./node_modules/.cache/playwright",
  use: { baseURL: BASE_URL },
  webServer: {
    command: DEV_SERVER,
    url: BASE_URL,
  },
})
