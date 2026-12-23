<script setup lang="ts" generic="T extends string">
import type { SlideBox } from '../../core'
import type { ChoiceOption } from '../../vue'
import { nextTick, onBeforeUnmount, onMounted, useId, useTemplateRef, watch } from 'vue'
import { useTabs } from '../../vue'
import { ruleBox, useRuleMark } from '../../vue/useRuleMark'

const props = withDefaults(
  defineProps<{
    items: ChoiceOption<T>[]
    label: string
    orientation?: 'horizontal' | 'vertical'
    activation?: 'automatic' | 'manual'
  }>(),
  { orientation: 'horizontal', activation: 'automatic' },
)
defineSlots<{
  label?: (scope: { item: ChoiceOption<T>; active: boolean }) => unknown
  default?: (scope: { item: ChoiceOption<T>; active: boolean }) => unknown
}>()
const model = defineModel<T>({ required: true })
const id = useId()
const { tabindex, select, onKeydown } = useTabs(
  () => props.items,
  model,
  () => props.orientation,
  () => props.activation,
)
const itemId = (value: T) => `${id}-${encodeURIComponent(value)}`
const root = useTemplateRef<HTMLElement>('root')
const listEl = useTemplateRef<HTMLElement>('list')
const { mark, rest, placed, move } = useRuleMark()
const triggers: HTMLElement[] = []
let resizeObserver: ResizeObserver | undefined
let disposed = false

function triggerOf(value: T | undefined): HTMLElement | undefined {
  if (value === undefined) return
  return triggers[props.items.findIndex(item => item.value === value)]
}

function measure(trigger: HTMLElement): SlideBox | undefined {
  const list = listEl.value
  if (!list) return
  return ruleBox(trigger, list)
}

function boxFor(value: T | undefined): SlideBox | undefined {
  const trigger = triggerOf(value)
  return trigger ? measure(trigger) : undefined
}

function place(): void {
  const box = boxFor(model.value)
  move(box, box, props.orientation)
}

onMounted(async () => {
  place()
  resizeObserver = new ResizeObserver(() => place())
  if (listEl.value) resizeObserver.observe(listEl.value)
  await document.fonts?.ready
  if (disposed) return
  place()
})
onBeforeUnmount(() => {
  disposed = true
  resizeObserver?.disconnect()
})
watch(model, (next, previous) =>
  nextTick(() => move(boxFor(previous), boxFor(next), props.orientation)),
)
watch(
  () =>
    [props.orientation, props.items.map(item => `${item.value}:${item.label}`).join('|')] as const,
  () => nextTick(place),
)
watch(model, (next, previous) => {
  if (typeof document === 'undefined') return
  const panel = document.getElementById(`${itemId(previous)}-panel`)
  if (panel?.contains(document.activeElement)) {
    const target =
      props.items.find(item => item.value === next && !item.disabled) ??
      props.items.find(item => !item.disabled)
    if (target) document.getElementById(`${itemId(target.value)}-tab`)?.focus()
    else root.value?.focus()
  }
})
</script>

<template>
  <div
    ref="root"
    class="ui-tabs"
    tabindex="-1"
    :class="{ 'is-vertical': orientation === 'vertical' }"
  >
    <div
      ref="list"
      class="ui-tabs-list"
      role="tablist"
      :aria-label="label"
      :aria-orientation="orientation"
    >
      <button
        v-for="(item, index) in items"
        :id="`${itemId(item.value)}-tab`"
        :key="item.value"
        :ref="
          el => {
            if (el) triggers[index] = el as HTMLElement
          }
        "
        class="ui-tabs-trigger"
        type="button"
        role="tab"
        :disabled="item.disabled"
        :aria-selected="model === item.value"
        :aria-controls="`${itemId(item.value)}-panel`"
        :tabindex="tabindex(item.value)"
        @click="select(item.value)"
        @keydown="onKeydown($event, item.value)"
      >
        <slot
          name="label"
          :item="item"
          :active="model === item.value"
        >
          {{ item.label }}
        </slot>
      </button>
      <span
        v-show="placed"
        ref="mark"
        class="ui-tabs-mark"
        :style="{
          left: `${rest.x}px`,
          top: `${rest.y}px`,
          width: `${rest.w}px`,
          height: `${rest.h}px`,
        }"
        aria-hidden="true"
      />
    </div>
    <div
      v-for="item in items"
      :id="`${itemId(item.value)}-panel`"
      :key="item.value"
      class="ui-tabs-panel"
      role="tabpanel"
      :aria-labelledby="`${itemId(item.value)}-tab`"
      :hidden="model !== item.value"
      :inert="model !== item.value ? true : undefined"
      tabindex="0"
    >
      <slot
        :item="item"
        :active="model === item.value"
      />
    </div>
  </div>
</template>

<style scoped>
.ui-tabs {
  min-width: 0;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
}

.ui-tabs-list {
  position: relative;
  display: flex;
  gap: 0.25em;
  overflow-x: auto;
}

.ui-tabs-trigger {
  position: relative;
  z-index: 1;
  flex: none;
  padding: 0.5em 0.75em;
  border: 0;
  border-radius: var(--ui-radius);
  background: none;
  color: var(--ui-muted);
  cursor: pointer;
  font: inherit;
  line-height: 1.4;
  text-align: start;
  transition: color var(--ui-dur) var(--ui-ease);
}

.ui-tabs-trigger[aria-selected='true'] {
  color: var(--ui-fg);
}

/* The wash is one box. It slides to the next tab the way the old rule did. */
.ui-tabs-mark {
  position: absolute;
  z-index: 0;
  border-radius: var(--ui-radius);
  background: var(--ui-wash);
  pointer-events: none;
}

.ui-tabs-trigger:hover:not(:disabled) {
  color: var(--ui-fg);
}

/* Unselected is already muted, so colour alone cannot show disabled. Same 0.4 as Choice. */
.ui-tabs-trigger:disabled {
  opacity: 0.4;
  cursor: not-allowed;
}

.ui-tabs-trigger:focus-visible,
.ui-tabs-panel:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

.ui-tabs-panel {
  min-width: 0;
  padding-block: 1.25em;
}

.ui-tabs-panel[hidden] {
  display: none;
}

.ui-tabs.is-vertical {
  display: grid;
  grid-template-columns: max-content minmax(0, 1fr);
  gap: 1.75em;
}

.ui-tabs.is-vertical .ui-tabs-list {
  flex-direction: column;
  align-items: stretch;
}

@media (prefers-reduced-motion: reduce) {
  .ui-tabs-trigger {
    transition: none;
  }
}
</style>
