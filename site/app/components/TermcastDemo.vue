<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'
import { Card } from '@froq/ui'

interface DemoRow {
  tag: string
  title: string
  subtitle?: string
}

interface DemoLine {
  text: string
  tone?: 'muted' | 'warning'
  wrap?: boolean
}

interface DemoPreview {
  title: string
  image?: string
  lines: DemoLine[]
}

interface DemoShellLine {
  text: string
  tone?: 'muted' | 'prompt'
  cursor?: boolean
}

interface DemoShell {
  lines: DemoShellLine[]
}

interface DemoScene {
  prefix?: string
  prefixSubtitle?: string
  prefixHoldMs?: number
  query: string
  placeholder?: string
  holdMs?: number
  rows?: DemoRow[]
  active?: number
  preview?: DemoPreview
  shell?: DemoShell
  footerLeft: string
  footerRight: string
}

defineProps<{ label: string }>()

const defaultPlaceholder = 'Search apps, commands, snippets, calculations, or oo targets…'
const rootHints = '↑↓ move · Enter run · Ctrl+K actions · Ctrl+Q quit'

const scenes: DemoScene[] = [
  {
    query: '100usd',
    rows: [{ tag: 'FX', title: '100 USD = 710.00 CNY' }],
    active: 0,
    preview: {
      title: '100 USD = 710.00 CNY',
      lines: [
        { text: '100 USD = 710.00 CNY' },
        { text: '1 USD = 7.1 CNY · updated 2026-12-21 13:03', tone: 'muted' },
      ],
    },
    footerLeft: '1 / 1',
    footerRight: rootHints,
  },
  {
    query: '3cm',
    rows: [
      { tag: 'UNIT', title: '3 cm = 1.18 in' },
      { tag: 'UNIT', title: '3 cm = 0.03 m' },
      { tag: 'UNIT', title: '3 cm = 0.1 ft' },
      { tag: 'UNIT', title: '3 cm = 0.00003 km' },
    ],
    active: 0,
    preview: {
      title: '3 cm = 1.18 in',
      lines: [{ text: '3 cm = 1.18 in' }, { text: '1 in = 2.54 cm', tone: 'muted' }],
    },
    footerLeft: '1 / 4',
    footerRight: rootHints,
  },
  {
    prefix: 'emoji',
    prefixSubtitle: 'Emoji',
    prefixHoldMs: 1000,
    query: 'holding back tears',
    placeholder: 'Search emoji by keyword…',
    rows: [{ tag: 'EMOJI', title: '🥹 Holding back tears' }],
    active: 0,
    preview: {
      title: '🥹 Holding back tears',
      lines: [{ text: '🥹 Holding back tears' }, { text: 'Chinese: 忍住泪水', tone: 'muted' }],
    },
    footerLeft: '1 / 1',
    footerRight: '↑↓ move · Enter run · Ctrl+K actions · Esc back',
  },
  {
    prefix: 'clip',
    prefixSubtitle: 'Clipboard history',
    prefixHoldMs: 1000,
    query: '',
    placeholder: 'Search clipboard history…',
    rows: [
      { tag: 'CLIP', title: 'go install termcast' },
      { tag: 'CLIP', title: 'artideck.dev/a/IdiwhbeW' },
      { tag: 'CLIP', title: 'Image 1280×720 · PNG' },
      { tag: 'CLIP', title: 'git status --short' },
    ],
    active: 2,
    preview: {
      title: 'Image 1280×720 · PNG',
      image: '/screens/clipboard-demo.png',
      lines: [
        { text: 'Dimensions: 1280×720' },
        { text: 'PNG · 209.0 KB', tone: 'muted' },
        { text: 'Source: Preview', tone: 'muted' },
      ],
    },
    footerLeft: 'filter: all · online · 3 / 4',
    footerRight: '↑↓ move · Enter paste · Ctrl+K actions · Esc back',
  },
  {
    prefix: '>',
    prefixSubtitle: 'Shell session',
    prefixHoldMs: 1600,
    query: '',
    holdMs: 3200,
    shell: {
      lines: [
        { text: '~/code/termcast', tone: 'muted' },
        { text: '❯ git status --short', tone: 'prompt' },
        { text: ' M internal/tui/view.go' },
        { text: '?? site/public/og.png' },
        { text: '~/code/termcast', tone: 'muted' },
        { text: '❯ go test ./...', tone: 'prompt' },
        { text: 'ok  github.com/0froq/termcast/internal/tui', tone: 'muted' },
        { text: '~/code/termcast', tone: 'muted' },
        { text: '❯ ', tone: 'prompt', cursor: true },
      ],
    },
    footerLeft: 'shell: zsh',
    footerRight: 'PgUp scroll · Esc / Ctrl+] termcast · exit closes',
  },
  {
    query: 'empty',
    rows: [{ tag: 'SYS', title: 'Empty Trash' }],
    active: 0,
    preview: {
      title: 'Empty Trash',
      lines: [
        { text: 'Permanently empty the Trash (cannot be undone)' },
        { text: '⚠ This action asks for confirmation', tone: 'warning' },
      ],
    },
    footerLeft: '1 / 1',
    footerRight: rootHints,
  },
]

const sceneIndex = ref(0)
const typed = ref('')
const prefixPhase = ref(false)
let timer: number | undefined

const renderedScenes = computed(() =>
  scenes.map((item, index) => {
    const active = index === sceneIndex.value
    const prefixes = active && prefixPhase.value && Boolean(item.prefix)
    const shellView = Boolean(item.shell) && (!active || !prefixPhase.value)
    const prefix = prefixes ? '' : (item.prefix ?? '')
    const currentTyped = active ? typed.value : item.query
    const subtitle = item.prefixSubtitle ?? 'View'
    const rows: DemoRow[] = prefixes
      ? [{ title: item.prefix ?? '', subtitle: item.prefixSubtitle, tag: 'VIEW' }]
      : (item.rows ?? [])
    const preview: DemoPreview | undefined = prefixes
      ? {
          title: item.prefix ?? '',
          lines: [
            { text: `Open the ${subtitle} view.` },
            { text: '\u00a0' },
            {
              text: `Prefix: ${item.prefix} (type it followed by a space at the start of the query)`,
              wrap: true,
            },
          ],
        }
      : item.preview
    return {
      item,
      index,
      active,
      shellView,
      prefix,
      typed: currentTyped,
      rows,
      preview,
      footerLeft: prefixes ? '1 / 1' : item.footerLeft,
      footerRight: prefixes ? rootHints : item.footerRight,
    }
  }),
)

function clearTimer(): void {
  if (timer !== undefined) {
    window.clearTimeout(timer)
    timer = undefined
  }
}

function typeQueryNext(): void {
  const current = scenes[sceneIndex.value]!
  if (typed.value.length < current.query.length) {
    typed.value = current.query.slice(0, typed.value.length + 1)
    timer = window.setTimeout(typeQueryNext, 65)
    return
  }
  const hold = current.holdMs ?? (current.query.length === 0 ? 2800 : 2100)
  timer = window.setTimeout(advance, hold)
}

function typePrefixNext(): void {
  const current = scenes[sceneIndex.value]!
  const prefix = current.prefix ?? ''
  if (typed.value.length < prefix.length) {
    typed.value = prefix.slice(0, typed.value.length + 1)
    timer = window.setTimeout(typePrefixNext, 65)
    return
  }
  timer = window.setTimeout(enterPrefixMode, current.prefixHoldMs ?? 1000)
}

function enterPrefixMode(): void {
  const current = scenes[sceneIndex.value]!
  prefixPhase.value = false
  typed.value = ''
  if (current.shell) {
    timer = window.setTimeout(advance, current.holdMs ?? 3200)
    return
  }
  timer = window.setTimeout(typeQueryNext, 140)
}

function advance(): void {
  sceneIndex.value = (sceneIndex.value + 1) % scenes.length
  typed.value = ''
  const next = scenes[sceneIndex.value]!
  if (next.prefix) {
    prefixPhase.value = true
    timer = window.setTimeout(typePrefixNext, 140)
    return
  }
  prefixPhase.value = false
  timer = window.setTimeout(typeQueryNext, 140)
}

onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    const imageScene = scenes.findIndex(item => item.preview?.image)
    sceneIndex.value = imageScene >= 0 ? imageScene : 0
    prefixPhase.value = false
    typed.value = scenes[sceneIndex.value]!.query
    return
  }
  typed.value = ''
  prefixPhase.value = false
  sceneIndex.value = 0
  timer = window.setTimeout(typeQueryNext, 350)
})

onBeforeUnmount(clearTimer)
</script>

<template>
  <Card
    class="term-demo"
    role="img"
    :aria-label="label"
  >
    <div
      class="term-demo-screens"
      aria-hidden="true"
    >
      <template
        v-for="scene in renderedScenes"
        :key="scene.index"
      >
        <div
          v-if="scene.shellView"
          class="term-demo-screen"
          :class="{ 'is-active': scene.active }"
        >
          <div class="term-demo-shell-head">
            <span class="term-demo-shell-brand">termcast</span>
            <span class="term-demo-shell-mode"> · shell · zsh</span>
          </div>
          <div class="term-demo-shell">
            <div
              v-for="(line, lineIndex) in scene.item.shell?.lines || []"
              :key="lineIndex"
              class="term-demo-shell-line"
              :class="line.tone ? `is-${line.tone}` : ''"
            >
              {{ line.text
              }}<span
                v-if="line.cursor"
                class="term-demo-cursor"
              />
            </div>
          </div>
          <div class="term-demo-footer">
            <span class="term-demo-footer-left">{{ scene.footerLeft }}</span>
            <span class="term-demo-footer-right">{{ scene.footerRight }}</span>
          </div>
        </div>

        <div
          v-else
          class="term-demo-screen"
          :class="{ 'is-active': scene.active }"
        >
          <div class="term-demo-input">
            <span
              v-if="scene.prefix"
              class="term-demo-prefix"
              >{{ scene.prefix }}</span
            >
            <span
              v-if="scene.typed"
              class="term-demo-typed"
              >{{ scene.typed }}</span
            >
            <span
              v-if="scene.active"
              class="term-demo-cursor"
            />
            <span
              v-if="!scene.typed"
              class="term-demo-placeholder"
              >{{ scene.item.placeholder || defaultPlaceholder }}</span
            >
          </div>

          <div class="term-demo-body">
            <div class="term-demo-list">
              <div
                v-for="(row, rowIndex) in scene.rows"
                :key="rowIndex"
                class="term-demo-row"
                :class="{ 'is-active': rowIndex === scene.item.active }"
              >
                <span
                  class="term-demo-mark"
                  :class="{ 'is-on': rowIndex === scene.item.active }"
                />
                <span class="term-demo-title-text">{{ row.title }}</span>
                <span class="term-demo-row-meta">
                  <span
                    v-if="row.subtitle"
                    class="term-demo-row-subtitle"
                    >{{ row.subtitle }}</span
                  >
                  <span class="term-demo-tag">{{ row.tag }}</span>
                </span>
              </div>
            </div>

            <div
              v-if="scene.preview"
              class="term-demo-preview"
            >
              <div class="term-demo-preview-head">
                <span class="term-demo-preview-label">PREVIEW</span>
                <span class="term-demo-sep">·</span>
                <span class="term-demo-preview-title">{{ scene.preview.title }}</span>
              </div>
              <div class="term-demo-preview-rule" />
              <div
                v-if="scene.preview.image"
                class="term-demo-preview-image"
              >
                <img
                  :src="scene.preview.image"
                  alt=""
                />
              </div>
              <div
                v-for="(line, lineIndex) in scene.preview.lines"
                :key="lineIndex"
                class="term-demo-preview-line"
                :class="[line.tone ? `is-${line.tone}` : '', { 'is-wrap': line.wrap }]"
              >
                {{ line.text }}
              </div>
            </div>
          </div>

          <div class="term-demo-footer">
            <span class="term-demo-footer-left">{{ scene.footerLeft }}</span>
            <span class="term-demo-footer-right">{{ scene.footerRight }}</span>
          </div>
        </div>
      </template>
    </div>
  </Card>
</template>
