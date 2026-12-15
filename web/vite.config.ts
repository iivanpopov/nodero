import adapter from '@sveltejs/adapter-static'
import { sveltekit } from '@sveltejs/kit/vite'
import icons from 'unplugin-icons/vite'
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
    icons({
      compiler: 'svelte',
      scale: 1,
      iconCustomizer(collection, _icon, props) {
        props['data-icon'] = collection
        props['aria-hidden'] = 'true'
      },
    }),
    sveltekit({
      compilerOptions: {
        runes: true,
      },
      adapter: adapter({ fallback: 'index.html' }),
    }),
  ],
})
