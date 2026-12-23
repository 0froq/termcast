<script setup lang="ts">
import type { ComponentPublicInstance } from 'vue'
import { PopoverContent, PopoverPortal, PopoverRoot, PopoverTrigger } from 'reka-ui'
import { computed, nextTick, ref, useId, useTemplateRef, watch } from 'vue'
import { calendarDateBounds, formatCalendarDate, parseCalendarDate } from '../../core'
import { useControlAttrs, usePortalTarget } from '../../vue'
import FloatingWindow from '../overlay/FloatingWindow.vue'
import Calendar from './Calendar.vue'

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
    /** Kept so existing callers still compile. The panel has no close control. */
    closeLabel: string
    min?: string
    max?: string
    today?: string
    /** Renders the platform `type="date"` field instead of the calendar popover. */
    native?: boolean
    isDateDisabled?: (date: string) => boolean
    disabled?: boolean
    readonly?: boolean
    weekStartsOn?: 0 | 1 | 2 | 3 | 4 | 5 | 6
    dir?: 'ltr' | 'rtl'
    name?: string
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
  }) => unknown
}>()
const model = defineModel<string>({ default: '' })
const open = defineModel<boolean>('open', { default: false })
const viewDate = ref(props.initialDate)
watch(
  () => props.initialDate,
  date => {
    if (!model.value) viewDate.value = date
  },
)
const id = useId()
const scope = useTemplateRef<HTMLElement>('scope')
const trigger = useTemplateRef<ComponentPublicInstance>('trigger')
const calendar = useTemplateRef<InstanceType<typeof Calendar>>('calendar')
const target = usePortalTarget(scope)
const { wrapperAttrs, controlAttrs } = useControlAttrs()
function updateNative(event: Event): void {
  model.value = (event.currentTarget as HTMLInputElement).value
}
const display = computed(() => formatCalendarDate(model.value, props.locale))
const invalid = computed(() => {
  const date = parseCalendarDate(model.value)
  const bounds = calendarDateBounds(props.min, props.max)
  return Boolean(
    date &&
    ((bounds.min && date.compare(bounds.min) < 0) ||
      (bounds.max && date.compare(bounds.max) > 0) ||
      props.isDateDisabled?.(model.value)),
  )
})
function updateOpen(next: boolean) {
  if (!props.disabled || !next) open.value = next
}
function clear() {
  if (props.disabled || props.readonly) return
  const button = trigger.value?.$el
  if (typeof HTMLElement !== 'undefined' && button instanceof HTMLElement) button.focus()
  model.value = ''
  open.value = false
}
function focusCalendar(event: Event) {
  event.preventDefault()
  nextTick(() => calendar.value?.focus())
}
</script>

<template>
  <!-- The native flavor wears the same value line and leaves display and picking to
       the platform. It is the escape hatch for mobile keyboards and for native form
       validation, not a second design. -->
  <label
    v-if="native"
    v-bind="wrapperAttrs()"
    class="ui-date-picker"
  >
    <span class="ui-field-label">{{ label }}</span>
    <input
      v-bind="controlAttrs()"
      class="ui-date-picker-native"
      type="date"
      :value="model"
      :min="min"
      :max="max"
      :disabled="disabled"
      :readonly="readonly"
      :name="name"
      :form="form"
      :dir="dir"
      :aria-invalid="invalid || undefined"
      @input="updateNative"
    />
  </label>
  <div
    v-else
    ref="scope"
    v-bind="wrapperAttrs()"
    class="ui-date-picker"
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
      <div class="ui-date-picker-control">
        <PopoverTrigger
          ref="trigger"
          v-bind="controlAttrs()"
          class="ui-date-picker-trigger"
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
            class="ui-date-picker-chevron"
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
          class="ui-date-picker-clear"
          :aria-label="clearLabel"
          :disabled="disabled || readonly || !model"
          @click="clear"
        >
          <span
            class="ui-date-picker-cross"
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
            class="ui-date-picker-content"
          >
            <Calendar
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
              :prevent-deselect="true"
              :prev-label="prevLabel"
              :next-label="nextLabel"
              @select="open = false"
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
            </Calendar>
          </FloatingWindow>
        </PopoverContent>
      </PopoverPortal>
    </PopoverRoot>
    <input
      v-if="name"
      type="hidden"
      :name="name"
      :form="form"
      :value="model"
      :disabled="disabled"
    />
  </div>
</template>

<style scoped>
.ui-date-picker-trigger:focus-visible,
.ui-date-picker-clear:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

.ui-date-picker {
  display: grid;
  gap: 8px;
  min-width: 0;
}

/* The same value line Select and Combobox draw: one hairline, 45% ink under the
   gaze, accent while the field is focused or the calendar is open. */
.ui-date-picker-control {
  display: flex;
  gap: 2px;
  align-items: center;
  border-bottom: 1px solid var(--ui-line);
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-date-picker-control:where(:hover:not(:has(:disabled))) {
  border-bottom-color: var(--ui-line-strong);
}

.ui-date-picker-control:focus-within {
  border-bottom-color: var(--ui-accent);
}

.ui-date-picker-trigger {
  position: relative;
  display: flex;
  flex: 1;
  align-items: center;
  min-width: 0;
  padding-block: 6px 3px;
  /* 11px mark plus the 12px gap it used to take in the row. */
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

.ui-date-picker-trigger .is-placeholder {
  color: var(--ui-muted);
}

/* The platform field keeps our value line and its own picker glyph. `appearance`
   clears Safari's inner rounding, the glyph stays because it is the only thing that
   opens the platform picker by itself. */
.ui-date-picker-native {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  padding: 6px 0 3px;
  border: 0;
  border-bottom: 1px solid var(--ui-line);
  border-radius: 0;
  appearance: none;
  background: none;
  color: var(--ui-fg);
  font: inherit;
  font-family: var(--ui-font-text);
  font-size: 15px;
  line-height: 1.5;
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-date-picker-native:where(:hover:not(:disabled)) {
  border-bottom-color: var(--ui-line-strong);
}

.ui-date-picker-native:focus {
  border-bottom-color: var(--ui-accent);
  outline: none;
}

.ui-date-picker-native:disabled {
  color: var(--ui-muted);
  cursor: not-allowed;
  opacity: 0.55;
}

.ui-date-picker-native::-webkit-calendar-picker-indicator {
  opacity: 0.55;
  cursor: pointer;
}

.ui-date-picker-native:disabled::-webkit-calendar-picker-indicator {
  cursor: not-allowed;
}

@media (hover: none) {
  .ui-date-picker-native {
    font-size: 16px;
  }
}

/* One stroked path, so the point is the join rather than two bars hoped to meet.
   The ink is centered in the 11×7 box, and opening turns that box 180°. `top` does the
   centering: a translate in the same transform would spin with the mark. */
.ui-date-picker-chevron {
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

.ui-date-picker-chevron svg {
  display: block;
}

.ui-date-picker-chevron path {
  fill: none;
  stroke: currentColor;
  stroke-width: 1px;
  stroke-linejoin: miter;
}

.ui-date-picker-trigger[data-state='open'] .ui-date-picker-chevron {
  transform: rotate(180deg);
}

.ui-date-picker-clear {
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

.ui-date-picker-clear:hover:not(:disabled) {
  color: var(--ui-fg);
}

.ui-date-picker-cross {
  position: relative;
  display: block;
  width: 10px;
  height: 10px;
}

.ui-date-picker-cross::before,
.ui-date-picker-cross::after {
  position: absolute;
  top: calc(50% - 0.5px);
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-date-picker-cross::before {
  transform: rotate(45deg);
}

.ui-date-picker-cross::after {
  transform: rotate(-45deg);
}

.ui-date-picker-trigger:disabled,
.ui-date-picker-clear:disabled {
  opacity: 0.55;
  cursor: not-allowed;
}

/* Beats the shared panel padding. A calendar wants an even inset, not a text block's. */
.ui-date-picker-content.ui-window.is-panel {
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
  .ui-date-picker-native,
  .ui-date-picker-chevron,
  .ui-date-picker-clear {
    transition: none;
  }
}
</style>
