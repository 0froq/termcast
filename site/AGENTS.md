# termcast-site

Product site, docs and changelog for termcast. This directory lives inside the termcast repository; run site commands and git commands from the repo root, with site files under `site/`.

## Working rules

- 默认中文回复。
- 不对 UI 写测试，不用浏览器或 computer use 测 UI；用构建、类型和 HTML 输出检查，并在回复里列出手动验收项。
- 文案和界面文案同时维护 `en` / `zh`。运行 `pnpm i18n:check` 检查缺失和未使用的 key。x18n 的配置在 `x18n.config.ts`。
- 文档和 changelog 写在 `content/en/docs` 和 `content/zh/docs`，由 `@nuxt/content` 读取。
- landing page 建立在 `@froq/ui` 的 `.ui` token 和组件上（`Badge`、`Card`、`CodeBlock`），页面专属样式映射到 `--ui-*` tokens 并放在 `app/assets/css/site.css`，不在组件里写裸色值。保留 light/dark parity。
- 代码遵循 `froq-code-style`：显式 import，不用路径别名，文件保持小和单一职责。

## Deployment

- 站点是纯静态 `nuxt generate` 输出到 `dist`。
- 生产部署用 `void deploy --platform cloudflare`，不使用 Pages，不运行 wrangler 命令。
- `void.config.ts` 是部署配置事实源，`inference.appType` 为 `static`。`void.lock.json` 生成后提交。
- 不使用服务端 API、D1、KV 或 Durable Objects。

## Tooling

- Node 24.22.1 在 `mise.toml`、`.node-version` 和 `package.json` 的 `engines` 中保持一致。
- pnpm 12.11.2，版本放在 `pnpm-workspace.yaml` 的 named catalog（`prod` / `dev`）。
- 工具配置在根目录 `vite.config.ts`（`oxlint-flat-config/vite-plus` 加 oxfmt），不添加 `.oxlintrc.json` 或 `.oxfmtrc.json`。
- `pnpm check` 是聚合检查：lint、格式检查、Nuxt typecheck、x18n check。

## @froq/ui vendor copy

- `vendor/ui` 是 `@froq/ui` 的可编辑源码副本，不是 submodule，也没有自己的 git 目录。所有 git 命令都在站点根目录执行。
- 更新 `@froq/ui` 时从上游仓库的 `src/`、`package.json`、`README.md`、`LICENSE` 同步到 `vendor/ui`，再在站点里安装依赖并适配组件 API。
- 在站点里改 UI 就是改 `vendor/ui/src/...`，然后在本仓库提交。
- 需要推送本项目里的 UI 改动到上游时，在站点根目录执行：
  `git subtree push --prefix=vendor/ui https://github.com/0froq/ui.git main`
- 需要拉取上游 UI 时执行：
  `git subtree pull --prefix=vendor/ui https://github.com/0froq/ui.git main --squash`
- `vendor/ui` 不进入 lint 和 format 基线，见 `vite.config.ts` 的 `ignorePatterns`。
