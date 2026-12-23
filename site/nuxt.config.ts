import { realpathSync } from 'node:fs'
import { createRequire } from 'node:module'
import { dirname } from 'node:path'
import { fileURLToPath } from 'node:url'

const requireUI = createRequire(
  realpathSync(fileURLToPath(new URL('./node_modules/@froq/ui/package.json', import.meta.url))),
)

export default defineNuxtConfig({
  compatibilityDate: '2026-12-21',
  devtools: { enabled: true },

  modules: ['@nuxt/content', '@nuxtjs/i18n'],

  build: { transpile: ['@froq/ui'] },

  alias: {
    'reka-ui': dirname(dirname(requireUI.resolve('reka-ui'))),
    '@internationalized/date': dirname(dirname(requireUI.resolve('@internationalized/date'))),
    '@froq/ui/style.css': fileURLToPath(new URL('./vendor/ui/src/style.css', import.meta.url)),
    '@froq/ui/tokens.css': fileURLToPath(new URL('./vendor/ui/src/tokens.css', import.meta.url)),
    '@froq/ui': fileURLToPath(new URL('./vendor/ui/src/index.ts', import.meta.url)),
  },

  css: [
    '@froq/ui/style.css',
    '@fontsource-variable/geist/index.css',
    '@fontsource-variable/geist-mono/index.css',
    '@fontsource/instrument-serif/400.css',
    '@fontsource/instrument-serif/400-italic.css',
    '~/assets/css/site.css',
  ],

  i18n: {
    locales: [
      { code: 'en', language: 'en-US', name: 'English', file: 'en.json' },
      { code: 'zh', language: 'zh-CN', name: '中文', file: 'zh.json' },
    ],
    defaultLocale: 'en',
    strategy: 'prefix_except_default',
    detectBrowserLanguage: false,
  },

  nitro: {
    preset: 'static',
    output: { publicDir: 'dist' },
  },

  app: {
    head: {
      htmlAttrs: { lang: 'en' },
      meta: [
        { name: 'color-scheme', content: 'light dark' },
        { name: 'theme-color', content: 'light-dark(#f4f2ec, #111113)' },
      ],
      link: [
        { rel: 'icon', type: 'image/svg+xml', href: '/icon.svg' },
        { rel: 'icon', type: 'image/x-icon', href: '/favicon.ico' },
        { rel: 'apple-touch-icon', href: '/apple-touch-icon.png' },
      ],
    },
  },

  typescript: { strict: true },
})
