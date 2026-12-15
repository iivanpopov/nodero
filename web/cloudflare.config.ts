import { defineConfig } from 'cf/config'

export default defineConfig({
  worker: {
    name: 'nodero-web',
    compatibilityDate: '2026-12-15',
    assets: {
      notFoundHandling: 'single-page-application',
    },
  },
})
