import { svelte } from "@sveltejs/vite-plugin-svelte"
import icons from "unplugin-icons/vite"
import { defineConfig } from "vite-plus"
import { playwright } from "vite-plus/test/browser-playwright"

export default defineConfig({
  optimizeDeps: {
    include: ["vite-plus/test/browser"],
  },
  plugins: [
    icons({
      compiler: "svelte",
      scale: 1,
      iconCustomizer(collection, _icon, props) {
        props["data-icon"] = collection
        props["aria-hidden"] = "true"
      },
    }),
    svelte(),
  ],
  test: {
    include: ["src/**/*.test.ts", "tests/**/*.test.ts"],
    setupFiles: ["./tests/setup.ts"],
    browser: {
      enabled: true,
      headless: true,
      provider: playwright(),
      viewport: { width: 1024, height: 768 },
      instances: [{ browser: "chromium" }, { browser: "webkit" }],
    },
  },
})
