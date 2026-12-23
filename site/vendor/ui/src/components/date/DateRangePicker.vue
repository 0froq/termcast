<script setup lang="ts">
import type { ComponentPublicInstance } from 'vue'
import type { DateRangeValue } from '../../vue'
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'
import { computed, nextTick, ref, useId, useTemplateRef, watch } from 'vue'
import { calendarDateBounds, formatCalendarRange, parseCalendarDate } from '../../core'
import { useControlAttrs, usePortalTarget } from '../../vue'
import FloatingWindow from '../overlay/FloatingWindow.vue'
import RangeCalendar from './RangeCalendar.vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(
  defineProps<{
    label: string
    locale: string
    initialDate: string
    placeholder: string
    prevLabel: string
    nextLabel: string
    clearLabel: string
    min?: string
    max?: string
    today?: string
    isDateDisabled?: (date: string) => boolean
    disabled?: boolean
    readonly?: boolean
    weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6
    dir?: 'ltr' | 'rtl'
    name?: string
    endName?: string
    form?: string
    portalTo?: string | HTMLElement
  }>(),
  { disabled: false, readonly: false },
)
defineSlots<{
  day?: (scope: {
    date: string
    day: string
    selected: boolean
    disabled: boolean
    today: boolean
    start: boolean
    end: boolean
  }) => unknown
}>()
const model = defineModel<DateRangeValue>({
  default: () => ({ start: '', end: '' }),
})
const open = defineModel<boolean>('open', { default: false })
const viewDate = ref(props.initialDate)
watch(
  () => props.initialDate,
  date => {
    if (!model.value.start) viewDate.value = date
  },
)
const id = useId()
const scope = useTemplateRef<HTMLElement>('scope')
const trigger = useTemplateRef<ComponentPublicInstance>('trigger')
const calendar = useTemplateRef<InstanceType<typeof RangeCalendar>>('calendar')
const target = usePortalTarget(scope)
const { wrapperAttrs, controlAttrs } = useControlAttrs()
const display = computed(() =>
  formatCalendarRange(model.value.start, model.value.end, props.locale),
)
const invalid = computed(() => {
  const start = parseCalendarDate(model.value.start)
  const end = parseCalendarDate(model.value.end)
  const bounds = calendarDateBounds(props.min, props.max)
  const outside = (date: ReturnType<typeof parseCalendarDate>, raw: string) =>
    Boolean(
      date &&
      ((bounds.min && date.compare(bounds.min) < 0) ||
        (bounds.max && date.compare(bounds.max) > 0) ||
        props.isDateDisabled?.(raw)),
    )
  return Boolean(
    (start && end && start.compare(end) > 0) ||
    outside(start, model.value.start) ||
    outside(end, model.value.end),
  )
})
function updateOpen(next: boolean) {
  if (!props.disabled || !next) open.value = next
}
function clear() {
  if (props.disabled || props.readonly) return
  const button = trigger.value?.$el
  if (typeof HTMLElement !== 'undefined' && button instanceof HTMLElement) button.focus()
  model.value = { start: '', end: '' }
  open.value = false
}
function focusCalendar(event: Event) {
  event.preventDefault()
  nextTick(() => calendar.value?.focus())
}
function select(range: DateRangeValue) {
  if (range.start && range.end) open.value = false
}
</script>

<template>
  <div
    ref="scope"
    v-bind="wrapperAttrs()"
    class="ui-date-range-picker"
    :dir="dir"
  >
    <span
      :id="`${id}-label`"
      class="ui-field-label"
      >{{ label }}</span
    >
    <PopoverRoot
      :open="open && !disabled"
      @update:open="updateOpen"
    >
      <div class="ui-date-range-picker-control">
        <PopoverTrigger
          ref="trigger"
          v-bind="controlAttrs()"
          class="ui-date-range-picker-trigger"
          type="button"
          :disabled="disabled"
          :aria-labelledby="`${id}-label ${id}-value`"
          :aria-invalid="invalid || undefined"
        >
          <span
            :id="`${id}-value`"
            :class="{ 'is-placeholder': !display }"
            >{{ display || placeholder }}</span
          >
          <span
            class="ui-date-range-picker-chevron"
            aria-hidden="true"
          >
            <svg
              viewBox="0 0 11 7"
              width="11"
              height="7"
            >
              <path d="M1.5 1.5 5.5 5.5 9.5 1.5" />
            </svg>
          </span>
        </PopoverTrigger>
        <button
          type="button"
          class="ui-date-range-picker-clear"
          :aria-label="clearLabel"
          :disabled="disabled || readonly || (!model.start && !model.end)"
          @click="clear"
        >
          <span
            class="ui-date-range-picker-cross"
            aria-hidden="true"
          />
        </button>
      </div>
      <PopoverPortal
        :to="portalTo ?? target"
        :disabled="!portalTo && !target"
      >
        <PopoverContent
          as-child
          :aria-label="label"
          :dir="dir"
          align="start"
          :side-offset="6"
          :collision-padding="12"
          @open-auto-focus="focusCalendar"
        >
          <FloatingWindow
            kind="panel"
            class="ui-date-range-picker-content"
          >
            <RangeCalendar
              ref="calendar"
              v-model="model"
              :label="label"
              :locale="locale"
              :initial-date="viewDate"
              :min="min"
              :max="max"
              :today="today"
              :is-date-disabled="isDateDisabled"
              :readonly="readonly"
              :week-starts-on="weekStartsOn"
              :dir="dir"
              :disabled="disabled"
              :prev-label="prevLabel"
              :next-label="nextLabel"
              @select="select"
              @view-change="viewDate = $event"
            >
              <template #day="day">
                <slot
                  name="day"
                  v-bind="day"
                >
                  {{ day.day }}
                </slot>
              </template>
            </RangeCalendar>
          </FloatingWindow>
        </PopoverContent>
      </PopoverPortal>
    </PopoverRoot>
    <input
      v-if="name"
      type="hidden"
      :name="name"
      :form="form"
      :value="model.start"
      :disabled="disabled"
    />
    <input
      v-if="endName"
      type="hidden"
      :name="endName"
      :form="form"
      :value="model.end"
      :disabled="disabled"
    />
  </div>
</template>

<style scoped>
.ui-date-range-picker-trigger:focus-visible,
.ui-date-range-picker-clear:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

.ui-date-range-picker {
  display: grid;
  gap: 8px;
  min-width: 0;
}

.ui-date-range-picker-control {
  display: flex;
  gap: 2px;
  align-items: center;
  border-bottom: 1px solid var(--ui-line);
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-date-range-picker-control:where(:hover:not(:has(:disabled))) {
  border-bottom-color: var(--ui-line-strong);
}

.ui-date-range-picker-control:focus-within {
  border-bottom-color: var(--ui-accent);
}

.ui-date-range-picker-trigger {
  position: relative;
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  padding-block: 6px 3px;
  padding-inline: 0 23px;
  border: 0;
  background: transparent;
  color: var(--ui-fg);
  font: inherit;
  font-family: var(--ui-font-text);
  font-size: 15px;
  text-align: start;
  cursor: pointer;
}

.ui-date-range-picker-trigger .is-placeholder {
  color: var(--ui-muted);
}

.ui-date-range-picker-chevron {
  position: absolute;
  inset-inline-end: 0;
  top: 50%;
  display: block;
  width: 11px;
  height: 7px;
  margin-top: -3.5px;
  opacity: 0.6;
  transition: transform var(--ui-dur) var(--ui-ease);
}

.ui-date-range-picker-chevron svg {
  display: block;
}

.ui-date-range-picker-chevron path {
  fill: none;
  stroke: currentColor;
  stroke-width: 1px;
  stroke-linejoin: miter;
}

.ui-date-range-picker-trigger[data-state='open'] .ui-date-range-picker-chevron {
  transform: rotate(180deg);
}

.ui-date-range-picker-clear {
  display: grid;
  align-self: stretch;
  padding: 0 6px;
  place-items: center;
  border: 0;
  background: transparent;
  color: var(--ui-muted);
  font: inherit;
  cursor: pointer;
  transition: color var(--ui-dur) var(--ui-ease);
}

.ui-date-range-picker-clear:hover:not(:disabled) {
  color: var(--ui-fg);
}

.ui-date-range-picker-cross {
  position: relative;
  display: block;
  width: 10px;
  height: 10px;
}

.ui-date-range-picker-cross::before,
.ui-date-range-picker-cross::after {
  position: absolute;
  top: calc(50% - 0.5px);
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-date-range-picker-cross::before {
  transform: rotate(45deg);
}

.ui-date-range-picker-cross::after {
  transform: rotate(-45deg);
}

.ui-date-range-picker-trigger:disabled,
.ui-date-range-picker-clear:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.ui-date-range-picker-content.ui-window.is-panel {
  --ui-panel-inline-end: 0.75em;

  position: relative;
  width: max-content;
  max-width: calc(100vw - 24px);
  max-height: calc(100dvh - 24px);
  padding: 0.75em;
  overflow: auto;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

@media (prefers-reduced-motion: reduce) {
  .ui-date-range-picker-chevron,
  .ui-date-range-picker-clear {
    transition: none;
  }
}
</style>
