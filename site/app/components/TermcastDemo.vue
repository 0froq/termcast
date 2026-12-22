<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from 'vue'

interface DemoRow {
  tag: string
  title: string
  meta: string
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
  view: string
  query: string
  placeholder?: string
  counter: string
  rows: DemoRow[]
  active: number
  preview: DemoPreview
  footerLeft: string
  footerRight: string
}

defineProps<{ label: string }>()

const scenes: DemoScene[] = [
  {
    view: 'SEARCH',
    query: '100usd',
    counter: '1 / 1',
    rows: [{ tag: 'FX', title: '100 USD = 710.00 CNY', meta: 'Currency · Enter to copy' }],
    active: 0,
    preview: {
      title: '100 USD = 710.00 CNY',
      lines: [
        { text: '100 USD = 710.00 CNY' },
        { text: '1 USD = 7.1 CNY · updated 2026-12-21 13:03', tone: 'muted' },
      ],
    },
    footerLeft: 'filter: all · daemon online',
    footerRight: '↑↓ move · Enter copy · Ctrl+K actions · Esc quit',
  },
  {
    view: 'SEARCH',
    query: '3cm',
    counter: '1 / 4',
    rows: [
      { tag: 'UNIT', title: '3 cm = 1.18 in', meta: 'Unit conversion · Enter to copy' },
      { tag: 'UNIT', title: '3 cm = 0.03 m', meta: 'Unit conversion · Enter to copy' },
      { tag: 'UNIT', title: '3 cm = 0.1 ft', meta: 'Unit conversion · Enter to copy' },
      { tag: 'UNIT', title: '3 cm = 0.00003 km', meta: 'Unit conversion · Enter to copy' },
    ],
    active: 0,
    preview: {
      title: '3 cm = 1.18 in',
      lines: [{ text: '3 cm = 1.18 in' }, { text: '1 in = 2.54 cm', tone: 'muted' }],
    },
    footerLeft: 'filter: all · daemon online',
    footerRight: '↑↓ move · Enter copy · Ctrl+K actions · Esc quit',
  },
  {
    view: 'EMOJI',
    query: 'holding back tears',
    counter: '1 / 1',
    rows: [
      { tag: 'EMOJI', title: '🥹 Face holding back tears', meta: 'admiration aww back crying' },
    ],
    active: 0,
    preview: {
      title: '🥹 Face holding back tears',
      lines: [{ text: '🥹 Face holding back tears' }, { text: 'Chinese: 忍住泪水', tone: 'muted' }],
    },
    footerLeft: 'filter: all · daemon online',
    footerRight: '↑↓ move · Enter copy · Ctrl+K actions · Esc back',
  },
  {
    view: 'CLIPBOARD',
    query: '',
    placeholder: 'Search clipboard history…',
    counter: '3 / 4',
    rows: [
      { tag: 'CLIP', title: 'go install github.com/0froq/ter…', meta: 'Pinned · Text · Ghostt…' },
      { tag: 'CLIP', title: 'https://artideck.dev/a/IdiwhbeW…', meta: 'Text · Safari · Dec 21…' },
      { tag: 'CLIP', title: 'Image 1280×720 · PNG · 209…', meta: 'Image · Preview · Dec 21…' },
      { tag: 'CLIP', title: 'git status --short && git diff …', meta: 'Text · Terminal · Dec 21…' },
    ],
    active: 2,
    preview: {
      title: 'Image 1280×720 · PNG · 209.0 KB',
      image: '/screens/clipboard-demo.png',
      lines: [
        { text: 'Dimensions: 1280×720' },
        { text: 'Format: PNG', tone: 'muted' },
        { text: 'Source: Preview', tone: 'muted' },
      ],
    },
    footerLeft: 'filter: all · daemon online',
    footerRight: '↑↓ move · Enter paste · Ctrl+K actions · Esc back',
  },
  {
    view: 'SEARCH',
    query: 'empty',
    counter: '1 / 1',
    rows: [{ tag: 'SYS', title: 'Empty Trash', meta: 'Permanently empty the …' }],
    active: 0,
    preview: {
      title: 'Empty Trash',
      lines: [
        { text: 'Permanently empty the Trash (cannot be undone)' },
        { text: '⚠ This action asks for confirmation', tone: 'warning' },
      ],
    },
    footerLeft: 'filter: all · daemon online',
    footerRight: '↑↓ move · Enter run · Ctrl+K actions · Esc quit',
  },
]

const sceneIndex = ref(0)
const typed = ref('')
const scene = computed(() => scenes[sceneIndex.value]!)
let timer: number | undefined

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
  <div
    class="term-demo"
    role="img"
    :aria-label="label"
  >
    <div
      class="term-demo-screen"
      aria-hidden="true"
    >
      <div class="term-demo-head">
        <div class="term-demo-title">
          <span class="term-demo-brand">termcast</span>
          <span class="term-demo-sep">›</span>
          <span class="term-demo-view">{{ scene.view }}</span>
        </div>
        <span>{{ scene.counter }}</span>
      </div>

      <div class="term-demo-input">
        <span class="term-demo-prompt">›</span>
        <span
          v-if="typed"
          class="term-demo-typed"
          >{{ typed }}</span
        >
        <span class="term-demo-cursor" />
        <span
          v-if="!typed"
          class="term-demo-placeholder"
          >{{
            scene.placeholder || 'Search apps, commands, snippets, calculations, or oo targets…'
          }}</span
        >
      </div>

      <div class="term-demo-body">
        <div class="term-demo-list">
          <div
            v-for="(row, index) in scene.rows"
            :key="`${sceneIndex}-${index}`"
            class="term-demo-row"
            :class="{ 'is-active': index === scene.active }"
          >
            <span class="term-demo-mark">{{ index === scene.active ? '▌' : '' }}</span>
            <span class="term-demo-tag">{{ row.tag }}</span>
            <span class="term-demo-title-text">{{ row.title }}</span>
            <span class="term-demo-meta">{{ row.meta }}</span>
          </div>
        </div>

        <div class="term-demo-preview">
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
            v-for="(line, index) in scene.preview.lines"
            :key="index"
            class="term-demo-preview-line"
            :class="line.tone ? `is-${line.tone}` : ''"
          >
            {{ line.text }}
          </div>
        </div>
      </div>

      <div class="term-demo-footer">
        <span>{{ scene.footerLeft }}</span>
        <span>{{ scene.footerRight }}</span>
      </div>
    </div>
  </div>
</template>
