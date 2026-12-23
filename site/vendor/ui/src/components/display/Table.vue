<script setup lang="ts" generic="T extends object">
import type { TableColumn } from '../../vue'
import { onBeforeUnmount, onMounted, ref, useId, useTemplateRef } from 'vue'

defineOptions({ inheritAttrs: false })
defineProps<{
  caption: string
  rows: T[]
  columns: TableColumn<T>[]
  rowKey: (row: T) => string | number
}>()
defineSlots<{
  header?: (scope: { column: TableColumn<T> }) => unknown
  cell?: (scope: { row: T; column: TableColumn<T>; value: T[keyof T]; index: number }) => unknown
  empty?: () => unknown
}>()

const captionId = useId()
const scroller = useTemplateRef<HTMLElement>('scroller')
const fadeLeft = ref(false)
const fadeRight = ref(false)
let resizeObserver: ResizeObserver | undefined

/** Which physical edges still hide content. RTL scroll offsets differ by engine. */
function hiddenSides(el: HTMLElement): { left: boolean; right: boolean } {
  const max = el.scrollWidth - el.clientWidth
  if (max <= 1) return { left: false, right: false }
  const pos = el.scrollLeft
  if (getComputedStyle(el).direction !== 'rtl') return { left: pos > 1, right: pos < max - 1 }
  if (pos < 0) return { left: pos > -max + 1, right: pos < -1 }
  return { left: pos < max - 1, right: pos > 1 }
}

function syncFade(): void {
  const el = scroller.value
  if (!el) return
  const sides = hiddenSides(el)
  fadeLeft.value = sides.left
  fadeRight.value = sides.right
}

onMounted(() => {
  const el = scroller.value
  if (!el) return
  syncFade()
  el.addEventListener('scroll', syncFade, { passive: true })
  resizeObserver = new ResizeObserver(syncFade)
  resizeObserver.observe(el)
  const table = el.querySelector('table')
  if (table) resizeObserver.observe(table)
})

onBeforeUnmount(() => {
  scroller.value?.removeEventListener('scroll', syncFade)
  resizeObserver?.disconnect()
})
</script>

<template>
  <div class="ui-table-frame">
    <div
      :id="captionId"
      class="ui-table-caption"
    >
      {{ caption }}
    </div>
    <div
      ref="scroller"
      class="ui-table-scroll"
      :class="{ 'is-fade-left': fadeLeft, 'is-fade-right': fadeRight }"
      role="region"
      :aria-labelledby="captionId"
      tabindex="0"
    >
      <table
        v-bind="$attrs"
        class="ui-table"
        :aria-labelledby="captionId"
      >
        <thead>
          <tr>
            <th
              v-for="column in columns"
              :key="column.key"
              scope="col"
              :style="{ textAlign: column.align ?? 'start' }"
            >
              <slot
                name="header"
                :column="column"
              >
                {{ column.label }}
              </slot>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr
            v-for="(row, index) in rows"
            :key="rowKey(row)"
          >
            <td
              v-for="column in columns"
              :key="column.key"
              :style="{ textAlign: column.align ?? 'start' }"
            >
              <slot
                name="cell"
                :row="row"
                :column="column"
                :value="row[column.key]"
                :index="index"
              >
                {{ row[column.key] }}
              </slot>
            </td>
          </tr>
          <tr v-if="!rows.length && $slots.empty">
            <td :colspan="Math.max(1, columns.length)">
              <slot name="empty" />
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
/* The ring stays on the frame. A mask on the scroller would clip an outline drawn on it. */
.ui-table-frame:has(.ui-table-scroll:focus-visible) {
  outline: 1px solid var(--ui-accent);
  outline-offset: 4px;
}

/* Registered so the fade width can ease in. An unregistered length snaps. */
@property --ui-table-fade-left {
  syntax: '<length>';
  inherits: false;
  initial-value: 0px;
}

@property --ui-table-fade-right {
  syntax: '<length>';
  inherits: false;
  initial-value: 0px;
}

.ui-table-scroll {
  --ui-table-fade-left: 0px;
  --ui-table-fade-right: 0px;
  overflow-x: auto;
  /* A mask, not a colour wash: the edge fades into whatever sits behind the table. */
  mask-image: linear-gradient(
    to right,
    transparent,
    #000 var(--ui-table-fade-left),
    #000 calc(100% - var(--ui-table-fade-right)),
    transparent
  );
  transition:
    --ui-table-fade-left var(--ui-dur) var(--ui-ease),
    --ui-table-fade-right var(--ui-dur) var(--ui-ease);
}

.ui-table-scroll.is-fade-left {
  --ui-table-fade-left: 24px;
}

.ui-table-scroll.is-fade-right {
  --ui-table-fade-right: 24px;
}

@media (prefers-reduced-motion: reduce) {
  .ui-table-scroll {
    transition: none;
  }
}

.ui-table {
  width: 100%;
  border-collapse: collapse;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
}

.ui-table-caption {
  padding-block-end: 0.75em;
  padding-inline: 1em;
  color: var(--ui-muted);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
  text-align: start;
}

.ui-table :deep(th),
.ui-table :deep(td) {
  padding: 0.75em 1em;
  border-bottom: 1px solid var(--ui-line);
}

.ui-table :deep(th) {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-weight: normal;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
</style>
