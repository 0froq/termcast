<script setup lang="ts">
import type { DateValue } from '@internationalized/date'
import type { ComponentPublicInstance } from 'vue'
import {
  CalendarCell,
  CalendarCellTrigger,
  CalendarGrid,
  CalendarGridBody,
  CalendarGridHead,
  CalendarGridRow,
  CalendarHeadCell,
  CalendarHeader,
  CalendarHeading,
  CalendarNext,
  CalendarPrev,
  CalendarRoot,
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
    preventDeselect?: boolean
    weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6
    dir?: 'ltr' | 'rtl'
    initialFocus?: boolean
  }>(),
  { disabled: false, readonly: false, preventDeselect: false, initialFocus: false },
)
const emit = defineEmits<{
  select: [value: string]
  viewChange: [date: string]
}>()
defineSlots<{
  day?: (scope: {
    date: string
    day: string
    selected: boolean
    disabled: boolean
    today: boolean
  }) => unknown
}>()
const model = defineModel<string>({ default: '' })
const root = useTemplateRef<ComponentPublicInstance>('root')
const initial = computed(() => {
  const date = parseCalendarDate(props.initialDate)
  if (!date) throw new RangeError('Calendar initialDate must be a nonempty YYYY-MM-DD date')
  return date
})
const value = computed(() => parseCalendarDate(model.value) ?? null)
const bounds = computed(() => calendarDateBounds(props.min, props.max))
const todayValue = computed(() =>
  props.today === undefined ? undefined : parseCalendarDate(props.today)?.toString(),
)
const placeholder = shallowRef<DateValue>(value.value ?? initial.value)
watch(placeholder, date => emit('viewChange', date.toString()))
watch(initial, date => {
  if (!model.value) placeholder.value = date
})
function dateDisabled(date: DateValue) {
  return (
    props.disabled ||
    Boolean(bounds.value.min && date.compare(bounds.value.min) < 0) ||
    Boolean(bounds.value.max && date.compare(bounds.value.max) > 0) ||
    Boolean(props.isDateDisabled?.(date.toString()))
  )
}
function update(date: DateValue | undefined) {
  if (props.disabled || props.readonly || (date && dateDisabled(date))) return
  const next = date?.toString() ?? ''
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
  <CalendarRoot
    ref="root"
    v-slot="{ grid, weekDays }"
    v-model:placeholder="placeholder"
    class="ui-calendar"
    tabindex="-1"
    :model-value="value"
    :calendar-label="label"
    :locale="locale"
    :min-value="bounds.min"
    :max-value="bounds.max"
    :is-date-disabled="dateDisabled"
    :disabled="disabled"
    :readonly="readonly"
    :prevent-deselect="preventDeselect"
    :week-starts-on="weekStartsOn"
    :dir="dir"
    fixed-weeks
    weekday-format="short"
    @update:model-value="update"
  >
    <CalendarHeader class="ui-calendar-header">
      <CalendarPrev
        class="ui-calendar-nav"
        :aria-label="prevLabel"
      >
        <span
          class="ui-calendar-mark is-prev"
          aria-hidden="true"
        />
      </CalendarPrev>
      <CalendarHeading class="ui-calendar-heading" />
      <CalendarNext
        class="ui-calendar-nav"
        :aria-label="nextLabel"
      >
        <span
          class="ui-calendar-mark is-next"
          aria-hidden="true"
        />
      </CalendarNext>
    </CalendarHeader>
    <CalendarGrid
      v-for="month in grid"
      :key="month.value.toString()"
      class="ui-calendar-grid"
      role="grid"
      :aria-label="label"
    >
      <CalendarGridHead>
        <CalendarGridRow>
          <CalendarHeadCell
            v-for="(day, index) in weekDays"
            :key="index"
            class="ui-calendar-weekday"
            scope="col"
          >
            {{ day }}
          </CalendarHeadCell>
        </CalendarGridRow>
      </CalendarGridHead>
      <CalendarGridBody>
        <CalendarGridRow
          v-for="(week, index) in month.rows"
          :key="index"
        >
          <CalendarCell
            v-for="date in week"
            :key="date.toString()"
            :date="date"
          >
            <CalendarCellTrigger
              v-slot="{ dayValue, selected }"
              v-bind="
                date.month === month.value.month && date.year === month.value.year
                  ? {}
                  : { tabindex: -1 }
              "
              class="ui-calendar-day"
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
              >
                {{ dayValue }}
              </slot>
            </CalendarCellTrigger>
          </CalendarCell>
        </CalendarGridRow>
      </CalendarGridBody>
    </CalendarGrid>
  </CalendarRoot>
</template>

<style scoped>
.ui-calendar {
  box-sizing: border-box;
  width: max-content;
  max-width: 100%;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  font-variant-numeric: tabular-nums;
  line-height: 1;
}

.ui-calendar-header {
  display: grid;
  grid-template-columns: 2em 1fr 2em;
  align-items: center;
  gap: 0.25em;
  margin-block-end: 0.5em;
}

.ui-calendar-heading {
  font: inherit;
  text-align: center;
}

.ui-calendar-grid {
  width: max-content;
  border-spacing: 0.25em;
}

.ui-calendar-grid :deep(td) {
  padding: 0;
}

.ui-calendar-weekday {
  width: 2em;
  padding: 0;
  color: var(--ui-muted);
  font: inherit;
  line-height: 2em;
  text-align: center;
}

.ui-calendar-day,
.ui-calendar-nav {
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

.ui-calendar-nav {
  color: var(--ui-muted);
}

/* The corner chevron the rest of the library turns: left for prev, right for next, and
   mirrored as a pair under RTL. */
.ui-calendar-mark {
  width: 5px;
  height: 5px;
  border-inline-end: 1px solid currentColor;
  border-block-end: 1px solid currentColor;
}

.ui-calendar-mark.is-prev {
  transform: rotate(135deg);
}

.ui-calendar-mark.is-next {
  transform: rotate(-45deg);
}

.ui-calendar[dir='rtl'] .ui-calendar-mark.is-prev {
  transform: rotate(-45deg);
}

.ui-calendar[dir='rtl'] .ui-calendar-mark.is-next {
  transform: rotate(135deg);
}

.ui-calendar-day[data-outside-view] {
  color: var(--ui-muted);
}

.ui-calendar-day[data-today]:not([data-selected]) {
  box-shadow: inset 0 0 0 1px var(--ui-accent);
}

.ui-calendar-day[data-selected] {
  background: var(--ui-fg);
  color: var(--ui-bg);
}

.ui-calendar-day:hover:not(:disabled, [data-selected]),
.ui-calendar-nav:hover:not(:disabled) {
  background: var(--ui-wash);
}

.ui-calendar-nav:hover:not(:disabled) {
  color: var(--ui-fg);
}

.ui-calendar-day:disabled,
.ui-calendar-nav:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

.ui-calendar:focus-visible,
.ui-calendar-day:focus-visible,
.ui-calendar-nav:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}
</style>
