<script setup lang="ts">
import type { DateValue } from '@internationalized/date'
import type { ComponentPublicInstance } from 'vue'
import type { DateRangeValue } from '../../vue'
import {
  RangeCalendarCell,
  RangeCalendarCellTrigger,
  RangeCalendarGrid,
  RangeCalendarGridBody,
  RangeCalendarGridHead,
  RangeCalendarGridRow,
  RangeCalendarHeadCell,
  RangeCalendarHeader,
  RangeCalendarHeading,
  RangeCalendarNext,
  RangeCalendarPrev,
  RangeCalendarRoot,
} from 'reka-ui'
import { computed, nextTick, onMounted, shallowRef, useTemplateRef, watch } from 'vue'
import { calendarDateBounds, parseCalendarDate } from '../../core'

const props = withDefaults(
  defineProps<{
    label: string
    locale: string
    initialDate: string
    prevLabel: string
    nextLabel: string
    min?: string
    max?: string
    today?: string
    isDateDisabled?: (date: string) => boolean
    disabled?: boolean
    readonly?: boolean
    weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6
    dir?: 'ltr' | 'rtl'
    initialFocus?: boolean
  }>(),
  { disabled: false, readonly: false, initialFocus: false },
)
const emit = defineEmits<{
  select: [value: DateRangeValue]
  viewChange: [date: string]
}>()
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
const root = useTemplateRef<ComponentPublicInstance>('root')
const initial = computed(() => {
  const date = parseCalendarDate(props.initialDate)
  if (!date) throw new RangeError('RangeCalendar initialDate must be a nonempty YYYY-MM-DD date')
  return date
})
const value = computed(() => ({
  start: parseCalendarDate(model.value.start),
  end: parseCalendarDate(model.value.end),
}))
const bounds = computed(() => calendarDateBounds(props.min, props.max))
const todayValue = computed(() =>
  props.today === undefined ? undefined : parseCalendarDate(props.today)?.toString(),
)
const placeholder = shallowRef<DateValue>(value.value.start ?? initial.value)
const anchor = shallowRef('')
watch(placeholder, date => emit('viewChange', date.toString()))
watch(initial, date => {
  if (!model.value.start) placeholder.value = date
})
function spanRange() {
  const start = model.value.start
  const end = model.value.end
  if (start && end) return start <= end ? ([start, end] as const) : ([end, start] as const)
  if (!start || !anchor.value) return null
  return start <= anchor.value ? ([start, anchor.value] as const) : ([anchor.value, start] as const)
}
function inSpan(date: string) {
  const span = spanRange()
  return Boolean(span && date >= span[0] && date <= span[1])
}
function joins(week: DateValue[], date: DateValue, step: number) {
  const index = week.findIndex(day => day.compare(date) === 0)
  const neighbor = week[index + step]
  return Boolean(neighbor && inSpan(date.toString()) && inSpan(neighbor.toString()))
}
function trackAnchor(event: Event) {
  const node = event.target
  if (!(node instanceof Element)) return
  const value = node.closest('[data-value]')?.getAttribute('data-value')
  if (value) anchor.value = value
}
function dateDisabled(date: DateValue) {
  return (
    props.disabled ||
    Boolean(bounds.value.min && date.compare(bounds.value.min) < 0) ||
    Boolean(bounds.value.max && date.compare(bounds.value.max) > 0) ||
    Boolean(props.isDateDisabled?.(date.toString()))
  )
}
function update(range: { start?: DateValue; end?: DateValue } | null) {
  if (props.disabled || props.readonly) return
  const next = {
    start: range?.start?.toString() ?? '',
    end: range?.end?.toString() ?? '',
  }
  model.value = next
  emit('select', next)
}
function focus() {
  const element = root.value?.$el
  if (props.disabled || typeof HTMLElement === 'undefined' || !(element instanceof HTMLElement))
    return
  const target =
    element.querySelector<HTMLElement>('[data-focused]:not([disabled])') ??
    element.querySelector<HTMLElement>('button:not([disabled])') ??
    element
  target.focus()
}
onMounted(() => {
  if (props.initialFocus) nextTick(focus)
})
defineExpose({ focus })
</script>

<template>
  <RangeCalendarRoot
    ref="root"
    v-slot="{ grid, weekDays }"
    v-model:placeholder="placeholder"
    class="ui-range-calendar"
    tabindex="-1"
    :model-value="value"
    :calendar-label="label"
    :locale="locale"
    :min-value="bounds.min"
    :max-value="bounds.max"
    :is-date-disabled="dateDisabled"
    :disabled="disabled"
    :readonly="readonly"
    :week-starts-on="weekStartsOn"
    :dir="dir"
    fixed-weeks
    weekday-format="short"
    @update:model-value="update"
    @pointerover="trackAnchor"
    @focusin="trackAnchor"
  >
    <RangeCalendarHeader class="ui-range-calendar-header">
      <RangeCalendarPrev
        class="ui-range-calendar-nav"
        :aria-label="prevLabel"
      >
        <span
          class="ui-range-calendar-mark is-prev"
          aria-hidden="true"
        />
      </RangeCalendarPrev>
      <RangeCalendarHeading class="ui-range-calendar-heading" />
      <RangeCalendarNext
        class="ui-range-calendar-nav"
        :aria-label="nextLabel"
      >
        <span
          class="ui-range-calendar-mark is-next"
          aria-hidden="true"
        />
      </RangeCalendarNext>
    </RangeCalendarHeader>
    <RangeCalendarGrid
      v-for="month in grid"
      :key="month.value.toString()"
      class="ui-range-calendar-grid"
      role="grid"
      :aria-label="label"
      @mouseleave="anchor = ''"
    >
      <RangeCalendarGridHead>
        <RangeCalendarGridRow>
          <RangeCalendarHeadCell
            v-for="(day, index) in weekDays"
            :key="index"
            class="ui-range-calendar-weekday"
            scope="col"
          >
            {{ day }}
          </RangeCalendarHeadCell>
        </RangeCalendarGridRow>
      </RangeCalendarGridHead>
      <RangeCalendarGridBody>
        <RangeCalendarGridRow
          v-for="(week, index) in month.rows"
          :key="index"
        >
          <RangeCalendarCell
            v-for="date in week"
            :key="date.toString()"
            :date="date"
            :data-span="inSpan(date.toString()) ? '' : undefined"
            :data-join-prev="joins(week, date, -1) ? '' : undefined"
            :data-join-next="joins(week, date, 1) ? '' : undefined"
          >
            <RangeCalendarCellTrigger
              v-slot="{ dayValue, selected, selectionStart, selectionEnd }"
              v-bind="
                date.month === month.value.month && date.year === month.value.year
                  ? {}
                  : { tabindex: -1 }
              "
              class="ui-range-calendar-day"
              as="button"
              type="button"
              :day="date"
              :month="month.value"
              :disabled="dateDisabled(date)"
              :data-today="date.toString() === todayValue ? '' : undefined"
              :aria-current="date.toString() === todayValue ? 'date' : undefined"
            >
              <slot
                name="day"
                :date="date.toString()"
                :day="dayValue"
                :selected="selected"
                :disabled="dateDisabled(date)"
                :today="date.toString() === todayValue"
                :start="selectionStart"
                :end="selectionEnd"
              >
                {{ dayValue }}
              </slot>
            </RangeCalendarCellTrigger>
          </RangeCalendarCell>
        </RangeCalendarGridRow>
      </RangeCalendarGridBody>
    </RangeCalendarGrid>
  </RangeCalendarRoot>
</template>

<style scoped>
.ui-range-calendar {
  box-sizing: border-box;
  width: max-content;
  max-width: 100%;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}

.ui-range-calendar-header {
  display: grid;
  grid-template-columns: 2em 1fr 2em;
  align-items: center;
  gap: 0.25em;
  margin-block-end: 0.5em;
}

.ui-range-calendar-heading {
  font: inherit;
  text-align: center;
}

/* Horizontal spacing moves into the cell so neighboring cells touch and can share one band. */
.ui-range-calendar-grid {
  width: max-content;
  padding-inline: 0.125em;
  border-spacing: 0 0.25em;
}

.ui-range-calendar-grid :deep(td) {
  position: relative;
  width: 2.25em;
  padding: 0;
  text-align: center;
}

.ui-range-calendar-weekday {
  width: 2.25em;
  padding: 0;
  color: var(--ui-muted);
  font: inherit;
  line-height: 2em;
  text-align: center;
}

.ui-range-calendar-day,
.ui-range-calendar-nav {
  display: grid;
  place-items: center;
  box-sizing: border-box;
  width: 2em;
  height: 2em;
  padding: 0;
  border: 0;
  border-radius: 50%;
  background: transparent;
  color: inherit;
  font: inherit;
  cursor: pointer;
}

.ui-range-calendar-day {
  position: relative;
  z-index: 1;
  margin-inline: auto;
}

.ui-range-calendar-nav {
  color: var(--ui-muted);
}

.ui-range-calendar-mark {
  width: 5px;
  height: 5px;
  border-inline-end: 1px solid currentColor;
  border-block-end: 1px solid currentColor;
}

.ui-range-calendar-mark.is-prev {
  transform: rotate(135deg);
}

.ui-range-calendar-mark.is-next {
  transform: rotate(-45deg);
}

.ui-range-calendar[dir='rtl'] .ui-range-calendar-mark.is-prev {
  transform: rotate(-45deg);
}

.ui-range-calendar[dir='rtl'] .ui-range-calendar-mark.is-next {
  transform: rotate(135deg);
}

.ui-range-calendar-day[data-outside-view] {
  color: var(--ui-muted);
}

.ui-range-calendar-day[data-today]:not(
    [data-selection-start],
    [data-selection-end],
    [data-highlighted-start],
    [data-highlighted-end]
  ) {
  box-shadow: inset 0 0 0 1px var(--ui-accent);
}

/* Cells in a row touch, so one wash on each cell reads as a single band. */
.ui-range-calendar-grid :deep(td[data-span])::before {
  content: '';
  position: absolute;
  z-index: 0;
  inset: 0;
  border-radius: 1em;
  background: var(--ui-wash);
  pointer-events: none;
}

.ui-range-calendar-grid :deep(td[data-span]:not([data-join-prev]))::before {
  inset-inline-start: 0.125em;
}

.ui-range-calendar-grid :deep(td[data-span]:not([data-join-next]))::before {
  inset-inline-end: 0.125em;
}

.ui-range-calendar-grid :deep(td[data-join-prev])::before {
  border-start-start-radius: 0;
  border-end-start-radius: 0;
}

.ui-range-calendar-grid :deep(td[data-join-next])::before {
  border-start-end-radius: 0;
  border-end-end-radius: 0;
}

.ui-range-calendar-day[data-selection-start],
.ui-range-calendar-day[data-selection-end],
.ui-range-calendar-day[data-highlighted-start],
.ui-range-calendar-day[data-highlighted-end] {
  background: var(--ui-fg);
  color: var(--ui-bg);
}

.ui-range-calendar-day:hover:not(
    :disabled,
    [data-selected],
    [data-highlighted],
    [data-selection-start],
    [data-selection-end]
  ),
.ui-range-calendar-nav:hover:not(:disabled) {
  background: var(--ui-wash);
}

.ui-range-calendar-nav:hover:not(:disabled) {
  color: var(--ui-fg);
}

.ui-range-calendar-day:disabled,
.ui-range-calendar-nav:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.ui-range-calendar:focus-visible,
.ui-range-calendar-day:focus-visible,
.ui-range-calendar-nav:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}
</style>
