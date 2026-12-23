<script setup lang="ts" generic="T extends string">
import type { ChoiceOption } from '../../vue'
import { nextTick, onBeforeUnmount, onMounted, reactive, ref, useId, watch } from 'vue'
import { looseEllipse, prefersReducedMotion, SLIDE_MS, slideFrames, toPath } from '../../core'
import { useChoice } from '../../vue'

interface Rule {
  left: number
  top: number
  width: number
  height: number
}

const props = withDefaults(
  defineProps<{
    options: ChoiceOption<T>[]
    label?: string
    disabled?: boolean
    /** `rule` slides a line along the word, `circle` draws a ring around it. */
    flavor?: 'rule' | 'circle'
    orientation?: 'horizontal' | 'vertical'
    /** The line and the ring. Defaults to the accent. */
    color?: string
    /** Submits the chosen value through a hidden input. Not a native radio. */
    name?: string
  }>(),
  { flavor: 'rule', orientation: 'horizontal', disabled: false },
)
defineSlots<{ option?: (scope: { option: ChoiceOption<T>; active: boolean }) => unknown }>()
const model = defineModel<T>({ required: true })

const labelId = useId()
const { values, signature, isDisabled, tabindex, onKeydown } = useChoice(
  () => props.options,
  model,
  () => props.disabled,
)

const words: HTMLElement[] = []
const optionsRow = ref<HTMLElement>()
const mark = ref<HTMLElement>()
const rest = reactive({ x: 0, y: 0, w: 0, h: 0 })
const box = reactive({ x: 0, y: 0, w: 0, h: 0 })
const leaveBox = reactive({ x: 0, y: 0, w: 0, h: 0 })
const placed = ref(false)
const drawn = ref(0)
const fading = ref(0)
let motion: Animation | undefined
let disposed = false

const ring = toPath(looseEllipse(50, 20, 47, 17))

function wordOf(value: T): HTMLElement | undefined {
  return (
    words[values.value.indexOf(value)]?.querySelector<HTMLElement>('.ui-choice-word-text') ??
    undefined
  )
}

/* The line sits against the word: under it in a row, at its leading edge in a column. The
   gap keeps it off the glyphs either way. */
const gap = 6
function measure(word: HTMLElement): Rule {
  const row = optionsRow.value?.getBoundingClientRect()
  const rect = word.getBoundingClientRect()
  const left = rect.left - (row?.left ?? 0)
  const top = rect.top - (row?.top ?? 0)
  if (props.orientation === 'vertical')
    return { left: left - gap, top, width: 1, height: rect.height }
  return { left, top: rect.bottom - (row?.top ?? 0) + 3, width: rect.width, height: 1 }
}

function current(el: HTMLElement): Rule {
  const style = getComputedStyle(el)
  return {
    left: el.offsetLeft,
    top: el.offsetTop,
    width: Number.parseFloat(style.width) || el.offsetWidth,
    height: Number.parseFloat(style.height) || el.offsetHeight,
  }
}

function settle(): void {
  const word = wordOf(model.value)
  if (!word) {
    placed.value = false
    return
  }
  const rule = measure(word)
  rest.x = rule.left
  rest.y = rule.top
  rest.w = rule.width
  rest.h = rule.height
  placed.value = true
}

function place(): void {
  const word = words[values.value.indexOf(model.value)]
  if (!word) {
    placed.value = false
    return
  }
  box.x = word.offsetLeft - 14
  box.y = word.offsetTop - 9
  box.w = word.offsetWidth + 28
  box.h = word.offsetHeight + 18
  placed.value = true
}

function travel(from: T, to: T): void {
  const el = mark.value
  const a = wordOf(from)
  const b = wordOf(to)
  if (!el || !a || !b) {
    settle()
    return
  }
  const start = motion?.playState === 'running' ? current(el) : measure(a)
  const end = measure(b)
  motion?.cancel()
  settle()
  if (prefersReducedMotion()) return
  // Stretch across both words, then settle on the new one. A column stretches in height.
  motion = el.animate(slideFrames(start, end, props.orientation), { duration: SLIDE_MS })
}

function follow(): void {
  if (props.flavor === 'circle') place()
  else if (props.flavor === 'rule') settle()
}

function choose(next: T): void {
  if (isDisabled(next) || next === model.value) return
  const from = model.value
  if (props.flavor === 'circle') {
    // The ring that was around the previous word stays put and fades while the next
    // one is drawn, so the change reads as moving the ring rather than replacing it.
    if (placed.value) {
      leaveBox.x = box.x
      leaveBox.y = box.y
      leaveBox.w = box.w
      leaveBox.h = box.h
      fading.value++
    }
    drawn.value++
  }
  model.value = next
  if (props.flavor === 'rule') nextTick(() => travel(from, next))
}

function onResize(): void {
  motion?.cancel()
  follow()
}

watch(model, () => nextTick(follow))
watch(signature, () => nextTick(onResize))

onMounted(async () => {
  follow()
  addEventListener('resize', onResize)
  await document.fonts?.ready
  if (disposed) return
  follow()
})

onBeforeUnmount(() => {
  disposed = true
  motion?.cancel()
  removeEventListener('resize', onResize)
})
</script>

<template>
  <div
    class="ui-choice"
    :class="[`is-${flavor}`, { 'is-vertical': orientation === 'vertical' }]"
    :style="color ? { '--choice-mark': color } : undefined"
  >
    <span
      v-if="label"
      :id="labelId"
      class="ui-choice-label"
      >{{ label }}</span
    >
    <input
      v-if="name"
      type="hidden"
      :name="name"
      :value="model"
    />
    <div
      ref="optionsRow"
      class="ui-choice-options"
      role="radiogroup"
      :aria-disabled="disabled || undefined"
      :aria-labelledby="label ? labelId : undefined"
    >
      <button
        v-for="(option, index) in options"
        :key="option.value"
        :ref="
          el => {
            if (el) words[index] = el as HTMLElement
          }
        "
        type="button"
        role="radio"
        class="ui-choice-word"
        :class="{ 'is-active': model === option.value }"
        :aria-checked="model === option.value"
        :disabled="isDisabled(option.value)"
        :tabindex="tabindex(option.value)"
        @click="choose(option.value)"
        @keydown="onKeydown($event, choose, option.value)"
      >
        <span class="ui-choice-word-text">
          <slot
            name="option"
            :option="option"
            :active="model === option.value"
          >
            {{ option.label }}
          </slot>
        </span>
      </button>
      <span
        v-show="flavor === 'rule' && placed"
        ref="mark"
        class="ui-choice-mark"
        :style="{
          left: `${rest.x}px`,
          top: `${rest.y}px`,
          width: `${rest.w}px`,
          height: `${rest.h}px`,
        }"
        aria-hidden="true"
      />
      <svg
        v-show="flavor === 'circle' && placed"
        :key="drawn"
        class="ui-choice-ring"
        :class="{ 'is-drawn': drawn > 0 }"
        viewBox="0 0 100 40"
        preserveAspectRatio="none"
        :style="{
          left: `${box.x}px`,
          top: `${box.y}px`,
          width: `${box.w}px`,
          height: `${box.h}px`,
        }"
        aria-hidden="true"
      >
        <path
          :d="ring"
          pathLength="1"
        />
      </svg>
      <svg
        v-show="flavor === 'circle' && fading > 0"
        :key="`leave-${fading}`"
        class="ui-choice-ring is-leaving"
        viewBox="0 0 100 40"
        preserveAspectRatio="none"
        :style="{
          left: `${leaveBox.x}px`,
          top: `${leaveBox.y}px`,
          width: `${leaveBox.w}px`,
          height: `${leaveBox.h}px`,
        }"
        aria-hidden="true"
      >
        <path
          :d="ring"
          pathLength="1"
        />
      </svg>
    </div>
  </div>
</template>

<style scoped>
/* One single-choice group, two marks. `rule` lays a line along the word, `circle` draws a
   ring around it. Both read --choice-mark, so a caller colours them together. */
.ui-choice {
  --choice-mark: var(--ui-accent);

  display: flex;
  flex-wrap: wrap;
  gap: 8px 32px;
  align-items: baseline;
}

.ui-choice-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.ui-choice-options {
  position: relative;
  display: flex;
  flex-wrap: wrap;
}

.is-vertical .ui-choice-options {
  flex-direction: column;
  align-items: flex-start;
}

.ui-choice-word {
  border: 0;
  background: none;
  color: var(--ui-muted);
  cursor: pointer;
  font: inherit;
  white-space: nowrap;
  transition:
    color var(--ui-dur) var(--ui-ease),
    border-color var(--ui-dur) var(--ui-ease),
    background-color var(--ui-dur) var(--ui-ease);
}

/* Dimmer than an unselected word, which is already muted. The colour stays, so a
   chosen word in a locked group is still the chosen one, only faded. */
.ui-choice-word:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

/* The rule hugs the word and slides to the next one. */
.is-rule .ui-choice-options {
  gap: 4px;
  font-family: var(--ui-font-meta);
  font-size: 11px;
  line-height: 1.4;
}

.is-rule .ui-choice-word {
  position: relative;
  min-height: 36px;
  padding: 4px 8px;
}

.is-rule .ui-choice-word:hover:not(:disabled),
.is-rule .ui-choice-word.is-active {
  color: var(--ui-fg);
}

.is-rule .ui-choice-word:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: -2px;
}

.ui-choice-mark {
  position: absolute;
  background: var(--choice-mark);
  pointer-events: none;
}

/* The pen circles the chosen word. */
.is-circle .ui-choice-options {
  gap: 14px 36px;
  padding: 0 6px;
  font-family: var(--ui-font-meta);
  font-size: 11px;
}

.is-circle .ui-choice-word {
  padding: 0;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.is-circle .ui-choice-word:hover:not(:disabled),
.is-circle .ui-choice-word:focus-visible,
.is-circle .ui-choice-word.is-active {
  color: var(--ui-fg);
}

.is-circle .ui-choice-word:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 3px;
}

.ui-choice-ring {
  position: absolute;
  overflow: visible;
  pointer-events: none;
}

.ui-choice-ring :deep(path) {
  fill: none;
  stroke: var(--choice-mark);
  stroke-width: 1.2;
  stroke-linecap: round;
  stroke-linejoin: round;
  stroke-dasharray: 1;
  stroke-dashoffset: 0;
}

.ui-choice-ring.is-drawn :deep(path) {
  animation: ui-choice-draw 0.8s var(--ui-ease) both;
}

/* The ring left behind retracts along its own stroke while the next one draws. Base
   dashoffset 1 keeps it hidden when reduced motion turns the animation off. */
.ui-choice-ring.is-leaving :deep(path) {
  stroke-dashoffset: 1;
  animation: ui-choice-undraw 0.8s var(--ui-ease) both;
}

@media (prefers-reduced-motion: reduce) {
  .ui-choice-word {
    transition: none;
  }

  .ui-choice-ring.is-drawn :deep(path) {
    animation: none;
  }

  .ui-choice-ring.is-leaving :deep(path) {
    animation: none;
  }
}

@keyframes ui-choice-draw {
  from {
    stroke-dashoffset: 1;
  }
}

@keyframes ui-choice-undraw {
  from {
    stroke-dashoffset: 0;
  }

  to {
    stroke-dashoffset: 1;
  }
}
</style>
