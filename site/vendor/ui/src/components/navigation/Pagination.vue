<script setup lang="ts">
import type { PaginationControlProps } from '../../vue'
import { computed, onBeforeUnmount, onMounted, onUpdated, ref, useTemplateRef, watch } from 'vue'
import { currentPage, pageCount, paginationEntries, prefersReducedMotion } from '../../core'

const props = withDefaults(
  defineProps<{
    label: string
    pages: number
    previousLabel: string
    nextLabel: string
    pageLabel: (page: number) => string
    siblingCount?: number
    disabled?: boolean
    href?: (page: number) => string
  }>(),
  { siblingCount: 1, disabled: false },
)
defineSlots<{
  control?: (scope: {
    page: number
    kind: 'page' | 'previous' | 'next'
    tag: 'a' | 'button'
    props: PaginationControlProps
  }) => unknown
}>()
const model = defineModel<number>({ default: 1 })
const count = computed(() => pageCount(props.pages))
const current = computed(() => currentPage(model.value, count.value))
const entries = computed(() => paginationEntries(current.value, count.value, props.siblingCount))
// The first page and the last page stay outside the band even after a gap closes.
// Otherwise page 1 moves into the band when the window opens toward the start, and it is rebuilt.
// The band clips a leaving page before it reaches those ends.
const band = computed(() => {
  const row = entries.value
  const start = row.indexOf('start-gap')
  const end = row.indexOf('end-gap')
  if (start < 0 && end < 0) {
    const pages: number[] = []
    for (const entry of row) if (typeof entry === 'number') pages.push(entry)
    return { before: [] as typeof row, pages, after: [] as typeof row }
  }
  const from = start < 0 ? 1 : start + 1
  const to = end < 0 ? Math.max(from, row.length - 1) : end
  const pages: number[] = []
  for (const entry of row.slice(from, to)) if (typeof entry === 'number') pages.push(entry)
  return {
    before: row.slice(0, from),
    pages,
    after: row.slice(to),
  }
})
const previous = computed(() => Math.max(1, current.value - 1))
const next = computed(() => Math.min(Math.max(1, count.value), current.value + 1))
const root = useTemplateRef<HTMLElement>('root')
const frame = useTemplateRef<HTMLElement>('frame')
const forward = ref(true)
let resizeObserver: ResizeObserver | undefined

// Page numbers slide with a transform. The frame must follow layout, not that in-flight transform,
// or a one-step window shift sends the frame the wrong way.
function layoutPoint(active: HTMLElement, nav: HTMLElement): { x: number; y: number } {
  let x = 0
  let y = 0
  let node: HTMLElement | null = active
  while (node && node !== nav) {
    x += node.offsetLeft
    y += node.offsetTop
    const parent: Element | null = node.offsetParent
    if (!(parent instanceof HTMLElement) || (parent !== nav && !nav.contains(parent))) {
      const bounds = nav.getBoundingClientRect()
      const rect = active.getBoundingClientRect()
      return { x: rect.left - bounds.left, y: rect.top - bounds.top }
    }
    node = parent
  }
  return { x, y }
}

function place(animate = true): void {
  const nav = root.value
  const mark = frame.value
  if (!nav || !mark) return
  const active = nav.querySelector<HTMLElement>('.ui-pagination-control[aria-current]')
  if (!active) {
    mark.hidden = true
    return
  }
  const point = layoutPoint(active, nav)
  const transform = `translate(${point.x}px, ${point.y}px)`
  const width = `${active.offsetWidth}px`
  const height = `${active.offsetHeight}px`
  if (
    !mark.hidden &&
    mark.style.transform === transform &&
    mark.style.width === width &&
    mark.style.height === height
  )
    return
  mark.style.transition = animate && !mark.hidden && !prefersReducedMotion() ? '' : 'none'
  mark.style.transform = transform
  mark.style.width = width
  mark.style.height = height
  mark.hidden = false
  mark.getBoundingClientRect()
  mark.style.transition = ''
}

onMounted(() => {
  place(false)
  resizeObserver = new ResizeObserver(() => place())
  if (root.value) resizeObserver.observe(root.value)
})
watch(
  current,
  (next, previous) => {
    forward.value = next >= previous
  },
  { flush: 'pre' },
)
watch([current, entries], () => place(), { flush: 'post' })
onBeforeUnmount(() => resizeObserver?.disconnect())

// Positions from before the window changes. A leave starts after the row has already
// reflowed, so the live offset is the new cell, not the one the page is leaving.
const slotBox = new Map<string, { left: number; top: number; width: number; height: number }>()

function listPoint(el: HTMLElement, list: HTMLElement): { left: number; top: number } {
  const origin = list.getBoundingClientRect()
  const rect = el.getBoundingClientRect()
  return { left: rect.left - origin.left, top: rect.top - origin.top }
}

function captureSlots(): void {
  const list = root.value?.querySelector<HTMLElement>('.ui-pagination-list')
  const bandEl = root.value?.querySelector<HTMLElement>('.ui-pagination-window')
  if (!list || !bandEl) return
  slotBox.clear()
  for (const slot of bandEl.querySelectorAll<HTMLElement>(':scope > .ui-pagination-slot')) {
    const point = listPoint(slot, list)
    slotBox.set(slot.textContent?.trim() ?? '', {
      left: point.left,
      top: point.top,
      width: slot.offsetWidth,
      height: slot.offsetHeight,
    })
  }
}

let shiftPending = false
watch(
  [current, entries],
  () => {
    captureSlots()
    shiftPending = true
  },
  { flush: 'pre' },
)

function translation(el: HTMLElement): { x: number; y: number } {
  const transform = getComputedStyle(el).transform
  if (!transform || transform === 'none') return { x: 0, y: 0 }
  const matrix = new DOMMatrix(transform)
  return { x: matrix.m41, y: matrix.m42 }
}

// The start gap is patched before this band. Inserting or removing it moves the band,
// and TransitionGroup records the old page positions only after that move. The recorded
// shift is then one cell too far. The end gap is patched later, so that side stays right.
// Replay the move from the positions captured before the row changed.
function replayShift(): void {
  const list = root.value?.querySelector<HTMLElement>('.ui-pagination-list')
  const bandEl = root.value?.querySelector<HTMLElement>('.ui-pagination-window')
  if (!list || !bandEl || prefersReducedMotion()) return
  for (const slot of bandEl.querySelectorAll<HTMLElement>(':scope > .ui-pagination-slot')) {
    if (slot.classList.contains('ui-page-leave-active')) {
      // Vue has already started a move from the shifted cell. Clearing the inline
      // transform does not cancel that transition. Drop it, then let the leave run
      // from the cell captured before the row changed.
      slot.classList.remove('ui-page-move')
      slot.style.transition = 'none'
      slot.style.transform = 'none'
      slot.getBoundingClientRect()
      slot.style.transition = ''
      slot.style.transform = ''
      slot.style.transitionDuration = ''
      continue
    }
    if (slot.classList.contains('ui-page-enter-active')) continue
    const box = slotBox.get(slot.textContent?.trim() ?? '')
    if (!box) continue
    const point = listPoint(slot, list)
    const shift = translation(slot)
    const dx = box.left - (point.left - shift.x)
    const dy = box.top - (point.top - shift.y)
    if (!dx && !dy) {
      slot.classList.remove('ui-page-move')
      slot.style.transform = ''
      slot.style.transitionDuration = ''
      continue
    }
    slot.classList.add('ui-page-move')
    slot.style.transition = 'none'
    slot.style.transform = `translate(${dx}px, ${dy}px)`
    slot.getBoundingClientRect()
    slot.style.transition = ''
    slot.style.transform = ''
    slot.style.transitionDuration = ''
  }
}

// TransitionGroup applies its move in its own updated hook, after this component's
// post watchers. Replay here, in the parent updated hook, so that pass cannot put
// the leaving pages back onto the wrong shift.
onUpdated(() => {
  if (!shiftPending) return
  shiftPending = false
  replayShift()
})

// A flex item made absolute with auto insets jumps to the start of the row. Pin it to the
// cell it occupied before the change, so a leaving page slides out of its own cell.
function pinLeave(el: Element): void {
  if (!(el instanceof HTMLElement)) return
  const box = slotBox.get(el.textContent?.trim() ?? '')
  const list = el.closest('.ui-pagination-list')
  const point =
    list instanceof HTMLElement ? listPoint(el, list) : { left: el.offsetLeft, top: el.offsetTop }
  // Leave the flow before the move pass measures. A page that is still a flex item gets
  // pushed when a gap opens, and the move transform then fights the leave transform.
  el.style.position = 'absolute'
  // Pin to the list, not the band. The band moves when a gap opens, and a page pinned
  // inside it would move with it.
  el.style.left = `${box?.left ?? point.left}px`
  el.style.top = `${box?.top ?? point.top}px`
  el.style.width = `${box?.width ?? el.offsetWidth}px`
  el.style.height = `${box?.height ?? el.offsetHeight}px`
  // The move pass runs after this hook and may still tag a leaving page. Drop that tag
  // once the pass has finished, so the leave transform is the only one left.
  requestAnimationFrame(() => {
    el.classList.remove('ui-page-move')
    el.style.transform = ''
    el.style.transitionDuration = ''
  })
}

function isDisabled(page: number, kind: 'page' | 'previous' | 'next'): boolean {
  return props.disabled || !count.value || (kind !== 'page' && page === current.value)
}
function tag(page: number, kind: 'page' | 'previous' | 'next'): 'a' | 'button' {
  return props.href && !isDisabled(page, kind) ? 'a' : 'button'
}
function controlProps(page: number, kind: 'page' | 'previous' | 'next'): PaginationControlProps {
  const blocked = isDisabled(page, kind)
  const isLink = tag(page, kind) === 'a'
  return {
    'class': 'ui-pagination-control',
    'type': isLink ? undefined : 'button',
    'href': isLink ? props.href?.(page) : undefined,
    'disabled': blocked || undefined,
    'aria-disabled': blocked || undefined,
    'aria-label':
      kind === 'previous'
        ? props.previousLabel
        : kind === 'next'
          ? props.nextLabel
          : props.pageLabel(page),
    'aria-current': kind === 'page' && page === current.value ? 'page' : undefined,
    'onClick': event => {
      if (blocked) {
        event.preventDefault()
        return
      }
      if (
        event.defaultPrevented ||
        (isLink &&
          (event.button !== 0 || event.metaKey || event.ctrlKey || event.shiftKey || event.altKey))
      )
        return
      model.value = page
    },
  }
}
</script>

<template>
  <nav
    ref="root"
    class="ui-pagination"
    :class="{ 'is-back': !forward }"
    :aria-label="label"
  >
    <span
      ref="frame"
      class="ui-pagination-frame"
      aria-hidden="true"
      hidden
    />
    <ul
      class="ui-pagination-list"
      role="list"
    >
      <li>
        <slot
          name="control"
          :page="previous"
          kind="previous"
          :tag="tag(previous, 'previous')"
          :props="controlProps(previous, 'previous')"
        >
          <component
            :is="tag(previous, 'previous')"
            v-bind="controlProps(previous, 'previous')"
          >
            {{ previousLabel }}
          </component>
        </slot>
      </li>
      <li
        v-for="entry in band.before"
        :key="entry"
      >
        <span
          v-if="typeof entry !== 'number'"
          class="ui-pagination-gap"
          aria-hidden="true"
          >…</span
        >
        <slot
          v-else
          name="control"
          :page="entry"
          kind="page"
          :tag="tag(entry, 'page')"
          :props="controlProps(entry, 'page')"
        >
          <component
            :is="tag(entry, 'page')"
            v-bind="controlProps(entry, 'page')"
          >
            {{ entry }}
          </component>
        </slot>
      </li>
      <TransitionGroup
        v-if="band.pages.length"
        tag="li"
        name="ui-page"
        class="ui-pagination-window"
        @before-leave="pinLeave"
      >
        <span
          v-for="page in band.pages"
          :key="page"
          class="ui-pagination-slot"
        >
          <slot
            name="control"
            :page="page"
            kind="page"
            :tag="tag(page, 'page')"
            :props="controlProps(page, 'page')"
          >
            <component
              :is="tag(page, 'page')"
              v-bind="controlProps(page, 'page')"
            >
              {{ page }}
            </component>
          </slot>
        </span>
      </TransitionGroup>
      <li
        v-for="entry in band.after"
        :key="entry"
      >
        <span
          v-if="typeof entry !== 'number'"
          class="ui-pagination-gap"
          aria-hidden="true"
          >…</span
        >
        <slot
          v-else
          name="control"
          :page="entry"
          kind="page"
          :tag="tag(entry, 'page')"
          :props="controlProps(entry, 'page')"
        >
          <component
            :is="tag(entry, 'page')"
            v-bind="controlProps(entry, 'page')"
          >
            {{ entry }}
          </component>
        </slot>
      </li>
      <li>
        <slot
          name="control"
          :page="next"
          kind="next"
          :tag="tag(next, 'next')"
          :props="controlProps(next, 'next')"
        >
          <component
            :is="tag(next, 'next')"
            v-bind="controlProps(next, 'next')"
          >
            {{ nextLabel }}
          </component>
        </slot>
      </li>
    </ul>
  </nav>
</template>

<style scoped>
.ui-pagination {
  position: relative;
  color: var(--ui-muted);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
}

.ui-pagination-window {
  display: flex;
  align-items: center;
  gap: 0.5em;
  overflow: hidden;
}

.ui-pagination-list {
  position: relative;
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  gap: 0.5em;
  margin: 0;
  padding: 0;
  list-style: none;
}

:deep(.ui-pagination-control),
.ui-pagination-gap {
  box-sizing: border-box;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  min-width: 2.5em;
  min-height: 2.5em;
  padding: 0.25em 0.5em;
  border: 1px solid transparent;
  border-radius: var(--ui-radius);
  background: none;
  color: inherit;
  font: inherit;
  font-variant-numeric: tabular-nums;
  text-decoration: none;
}

.ui-pagination-frame {
  position: absolute;
  z-index: 0;
  box-sizing: border-box;
  border: 1px solid var(--ui-fg);
  border-radius: var(--ui-radius);
  background: var(--ui-wash);
  pointer-events: none;
  transition:
    transform var(--ui-dur) var(--ui-ease),
    width var(--ui-dur) var(--ui-ease),
    height var(--ui-dur) var(--ui-ease);
}

:deep(.ui-pagination-control) {
  position: relative;
  z-index: 1;
  cursor: pointer;
  transition:
    color var(--ui-dur) var(--ui-ease),
    border-color var(--ui-dur) var(--ui-ease),
    background-color var(--ui-dur) var(--ui-ease);
}

:deep(.ui-pagination-control:hover:not(:disabled):not([aria-current])) {
  color: var(--ui-fg);
  border-color: var(--ui-muted);
  background: var(--ui-wash);
}

:deep(.ui-pagination-control[aria-current]) {
  color: var(--ui-fg);
}

:deep(.ui-pagination-control:disabled) {
  cursor: not-allowed;
  opacity: 0.5;
}

:deep(.ui-pagination-control:focus-visible) {
  outline: 1px solid var(--ui-accent);
  outline-offset: 3px;
}

/* Forward: new pages arrive from the end side and old pages leave toward the start.
   Back reverses it. The move itself is the shared FLIP on pages that stay. */
/* One step is a cell plus the 0.5em gap. The band clips anything past its edge, so a
   leaving page fades out inside the band and never paints on the ellipsis. */
.ui-page-move,
.ui-page-enter-active,
.ui-page-leave-active {
  transition:
    transform var(--ui-dur) var(--ui-ease),
    opacity var(--ui-dur) var(--ui-ease);
}

.ui-page-enter-from {
  transform: translateX(calc(100% + 0.5em));
}

.ui-page-leave-to {
  transform: translateX(calc(-100% - 0.5em));
  opacity: 0;
}

.is-back .ui-page-enter-from {
  transform: translateX(calc(-100% - 0.5em));
}

.is-back .ui-page-leave-to {
  transform: translateX(calc(100% + 0.5em));
}

.ui-pagination:dir(rtl) .ui-page-enter-from,
.ui-pagination.is-back:dir(rtl) .ui-page-leave-to {
  transform: translateX(calc(-100% - 0.5em));
}

.ui-pagination:dir(rtl) .ui-page-leave-to,
.ui-pagination.is-back:dir(rtl) .ui-page-enter-from {
  transform: translateX(calc(100% + 0.5em));
}

.ui-page-leave-active {
  position: absolute;
  z-index: 2;
  pointer-events: none;
}

@media (prefers-reduced-motion: reduce) {
  .ui-pagination-frame,
  :deep(.ui-pagination-control),
  .ui-page-move,
  .ui-page-enter-active,
  .ui-page-leave-active {
    transition: none;
  }
}
</style>
