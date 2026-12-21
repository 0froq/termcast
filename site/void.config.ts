import { defineConfig } from 'void/config'

export default defineConfig({
  target: 'cloudflare',
  inference: {
    appType: 'static',
    build: 'pnpm exec vp run generate',
    outputDir: 'dist',
  },
  cloudflare: {
    name: 'termcast-site',
    routes: [{ pattern: 'termcast.froq.me', custom_domain: true }],
    workers_dev: false,
    preview_urls: true,
    assets: {
      html_handling: 'drop-trailing-slash',
      not_found_handling: '404-page',
    },
    compatibility_date: '2026-12-21',
  },
})
