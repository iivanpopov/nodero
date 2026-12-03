import adapter from '@sveltejs/adapter-static'
import { sveltekit } from '@sveltejs/kit/vite'
import extractorSvelte from '@unocss/extractor-svelte'
import UnoCSS from 'unocss/vite'
import { defineConfig } from 'vite'

export default defineConfig({
  server: {
    port: +process.env.WEB_PORT!,
    proxy: {
      '/api': {
        target: process.env.VITE_BACKEND_URL,
        changeOrigin: true,
      },
    },
  },
  plugins: [
    UnoCSS({
      extractors: [extractorSvelte()],
    }),
    sveltekit({
      compilerOptions: {
        runes: true,
      },
      adapter: adapter({
        fallback: 'index.html',
      }),
    }),
  ],
})
