# termcast-site

Product site, docs, changelog and recipes for [termcast](https://github.com/0froq/termcast). This directory lives inside the termcast repository; run its commands from `site/`.

## Stack

- Nuxt 4, Vue 3 and TypeScript strict.
- `@nuxt/content` for docs, changelog and recipes.
- `@nuxtjs/i18n` with English and Chinese locales, managed with x18n.
- `@froq/ui` vendored from the UI repository under `vendor/ui`, used by the landing page through `.ui` tokens and its `Badge`, `Card`, `CodeBlock` and `CopyButton` components.
- Static generation, deployed with `void`.

## Commands

```sh
pnpm install
pnpm dev
pnpm generate
pnpm check
pnpm deploy
```

`pnpm check` runs oxlint, oxfmt check, Nuxt typecheck and x18n check.

## License

MIT
