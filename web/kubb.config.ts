import { defineConfig } from "@iivanpopov/kubb"

export default defineConfig({
  input: `${process.env.VITE_BACKEND_URL}/openapi.json`,
  adapter: {
    integerType: "number",
  },
  output: {
    path: "./generated/api",
    clean: true,
    barrel: {
      type: "named",
    },
  },
  svelteQuery: true,
  valibot: true,
})
