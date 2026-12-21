import { defineConfig } from '@x18n/core'

export default defineConfig({
  resources: [
    {
      pattern: 'i18n/locales/{locale}.{ext}',
    },
  ],
})
