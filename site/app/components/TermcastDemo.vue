<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { Card } from '@froq/ui'

interface DemoRow {
  tag: string
  title: string
}

interface DemoLine {
  text: string
  tone?: 'muted' | 'warning'
}

interface DemoPreview {
  title: string
  image?: string
  lines: DemoLine[]
}

interface DemoScene {
  prefix?: string
  query: string
  placeholder?: string
  rows: DemoRow[]
  active: number
  preview: DemoPreview
  footerLeft: string
  footerRight: string
}

defineProps<{ label: string }>()

const defaultPlaceholder = 'Search apps, commands, snippets, calculations, or oo targets…'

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
    footerRight: '↑↓ move · Enter run · Ctrl+K actions · Esc quit',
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
    footerRight: '↑↓ move · Enter run · Ctrl+K actions · Esc quit',
  },
  {
    prefix: 'emoji',
    query: 'holding back tears',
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
    footerRight: '↑↓ move · Enter run · Ctrl+K actions · Esc quit',
  },
]

const sceneIndex = ref(0)
const typed = ref('')
let timer: number | undefined

function shownQuery(item: DemoScene, index: number): string {
  return index === sceneIndex.value ? typed.value : item.query
}

function clearTimer(): void {
  if (timer !== undefined) {
    window.clearTimeout(timer)
    timer = undefined
  }
}

function typeNext(): void {
  const current = scenes[sceneIndex.value]!
  if (typed.value.length < current.query.length) {
    typed.value = current.query.slice(0, typed.value.length + 1)
    timer = window.setTimeout(typeNext, 65)
    return
  }
  timer = window.setTimeout(advance, current.query.length === 0 ? 2800 : 2100)
}

function advance(): void {
  sceneIndex.value = (sceneIndex.value + 1) % scenes.length
  typed.value = ''
  timer = window.setTimeout(typeNext, 140)
}

onMounted(() => {
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) {
    const imageScene = scenes.findIndex(item => item.preview.image)
    sceneIndex.value = imageScene >= 0 ? imageScene : 0
    typed.value = scenes[sceneIndex.value]!.query
    return
  }
  typed.value = ''
  sceneIndex.value = 0
  timer = window.setTimeout(typeNext, 350)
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
      <div
        v-for="(item, index) in scenes"
        :key="index"
        class="term-demo-screen"
        :class="{ 'is-active': index === sceneIndex }"
      >
        <div class="term-demo-input">
          <span
            v-if="item.prefix"
            class="term-demo-prefix"
            >{{ item.prefix }}</span
          >
          <span
            v-if="shownQuery(item, index)"
            class="term-demo-typed"
            >{{ shownQuery(item, index) }}</span
          >
          <span
            v-if="index === sceneIndex"
            class="term-demo-cursor"
          />
          <span
            v-if="!shownQuery(item, index)"
            class="term-demo-placeholder"
            >{{ item.placeholder || defaultPlaceholder }}</span
          >
        </div>

        <div class="term-demo-body">
          <div class="term-demo-list">
            <div
              v-for="(row, rowIndex) in item.rows"
              :key="rowIndex"
              class="term-demo-row"
              :class="{ 'is-active': rowIndex === item.active }"
            >
              <span
                class="term-demo-mark"
                :class="{ 'is-on': rowIndex === item.active }"
              />
              <span class="term-demo-title-text">{{ row.title }}</span>
              <span class="term-demo-tag">{{ row.tag }}</span>
            </div>
          </div>

          <div class="term-demo-preview">
            <div class="term-demo-preview-head">
              <span class="term-demo-preview-label">PREVIEW</span>
              <span class="term-demo-sep">·</span>
              <span class="term-demo-preview-title">{{ item.preview.title }}</span>
            </div>
            <div class="term-demo-preview-rule" />
            <div
              v-if="item.preview.image"
              class="term-demo-preview-image"
            >
              <img
                :src="item.preview.image"
                alt=""
              />
            </div>
            <div
              v-for="(line, lineIndex) in item.preview.lines"
              :key="lineIndex"
              class="term-demo-preview-line"
              :class="line.tone ? `is-${line.tone}` : ''"
            >
              {{ line.text }}
            </div>
          </div>
        </div>

        <div class="term-demo-footer">
          <span class="term-demo-footer-left">{{ item.footerLeft }}</span>
          <span class="term-demo-footer-right">{{ item.footerRight }}</span>
        </div>
      </div>
    </div>
  </Card>
</template>
