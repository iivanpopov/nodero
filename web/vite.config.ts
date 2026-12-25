import adapter from "@sveltejs/adapter-static"
import { sveltekit } from "@sveltejs/kit/vite"
import icons from "unplugin-icons/vite"
import { defineConfig, loadEnv } from "vite-plus"

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, "..", "")

  return {
    envDir: "..",
    optimizeDeps: {
      // WHY: @iivanpopov/arcana@0.1.2 ships raw .svelte.ts; remove after updating to >=0.1.3.
      exclude: ["@iivanpopov/arcana"],
    },
    server: {
      port: +env.WEB_PORT,
      proxy: {
        "/api": {
          target: env.VITE_BACKEND_URL,
          changeOrigin: true,
        },
      },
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
      sveltekit({
        compilerOptions: {
          runes: true,
        },
        adapter: adapter({ fallback: "index.html" }),
      }),
    ],
  }
})
