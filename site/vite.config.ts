import { defineConfig, globalIgnores, recommended } from 'oxlint-flat-config/vite-plus'

export default defineConfig({
  fmt: {
    semi: false,
    singleQuote: true,
    arrowParens: 'avoid',
    singleAttributePerLine: true,
    ignorePatterns: ['vendor/ui/**', 'public/**', 'pnpm-lock.yaml'],
  },
  lint: [
    globalIgnores(['.nuxt', '.output', '.void', 'dist', 'vendor/ui']),
    recommended,
    { name: 'base', rules: { 'no-console': 'warn' } },
  ],
})
