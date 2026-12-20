import { defineConfig } from 'cf/config'

export default defineConfig(({ mode }) => {
  if (mode === 'dev') {
    return {
      worker: {
        name: 'nodero-web-dev',
        compatibilityDate: '2026-12-15',
        domains: ['dev.nodero.ivanpopov.uk'],
        assets: {
          notFoundHandling: 'single-page-application',
        },
      },
    }
  }

  return {
    worker: {
      name: 'nodero-web',
      compatibilityDate: '2026-12-15',
      assets: {
        notFoundHandling: 'single-page-application',
      },
    },
  }
})
