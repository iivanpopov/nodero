import { svelte } from '@sveltejs/vite-plugin-svelte'
import { defineConfig } from 'vite-plus'

export default defineConfig({
  plugins: [svelte()],
  resolve: {
    tsconfigPaths: true,
  },
  test: {
    server: {
      deps: {
        inline: ['@tanstack/svelte-query'],
      },
    },
  },
  pack: {
    entry: ['src/index.ts'],
    outDir: 'dist',
    format: ['esm'],
    fixedExtension: false,
    platform: 'node',
    tsconfig: './tsconfig.build.json',
    dts: true,
    clean: true,
  },
})
