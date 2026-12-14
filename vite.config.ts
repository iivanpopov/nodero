import { defineConfig } from 'vite-plus'

export default defineConfig({
  fmt: {
    printWidth: 100,
    semi: false,
    singleQuote: true,
    sortPackageJson: true,
    sortImports: {
      groups: [
        'type-builtin',
        'builtin',
        'type-external',
        'external',
        'type-internal',
        'internal',
        'type-parent',
        'parent',
        'type-sibling',
        'sibling',
        'type-index',
        'index',
        'style',
        ['side_effect', 'side_effect_style'],
        'unknown',
      ],
    },
    ignorePatterns: ['web/generated/**', 'pnpm-lock.yaml'],
  },
  lint: {
    ignorePatterns: ['web/generated/**'],
  },
})
