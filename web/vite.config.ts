import adapter from '@sveltejs/adapter-static'
import { sveltekit as svelteKit } from '@sveltejs/kit/vite'
import extractorSvelte from '@unocss/extractor-svelte'
import unoCSS from 'unocss/vite'
import { defineConfig } from 'vite-plus'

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
    unoCSS({
      extractors: [extractorSvelte()],
    }),
    svelteKit({
      compilerOptions: {
        runes: true,
      },
      adapter: adapter({
        fallback: 'index.html',
      }),
    }),
  ],
})
