<script setup lang="ts" generic="T extends string | string[] = string | string[]">
import type { ChoiceOption } from '../../vue'
import {
  ComboboxAnchor,
  ComboboxContent,
  ComboboxEmpty,
  ComboboxInput,
  ComboboxItem,
  ComboboxItemIndicator,
  ComboboxPortal,
  ComboboxRoot,
  ComboboxTrigger,
  ComboboxViewport,
  useFilter,
} from 'reka-ui'
import { computed, useId, useTemplateRef } from 'vue'
import { useControlAttrs, usePortalTarget } from '../../vue'
import FloatingWindow from '../overlay/FloatingWindow.vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(
  defineProps<{
    label: string
    options: ChoiceOption[]
    toggleLabel: string
    clearLabel: string
    emptyLabel: string
    placeholder?: string
    multiple?: boolean
    disabled?: boolean
    ignoreFilter?: boolean
    name?: string
    dir?: 'ltr' | 'rtl'
    portalTo?: string | HTMLElement
  }>(),
  { multiple: false, disabled: false, ignoreFilter: false },
)
defineSlots<{
  option?: (scope: { option: ChoiceOption; selected: boolean }) => unknown
  empty?: () => unknown
}>()
type ModelValue = T extends string[] ? T : T | ''
const model = defineModel<ModelValue>({ default: () => '' as ModelValue })
const search = defineModel<string>('search', { default: '' })
const open = defineModel<boolean>('open', { default: false })
const id = useId()
const scope = useTemplateRef<HTMLElement>('scope')
const input = useTemplateRef<{ $el: HTMLInputElement }>('input')
const target = usePortalTarget(scope)
const { wrapperAttrs, controlAttrs } = useControlAttrs()
const value = computed<string | string[]>(() => {
  const selected = model.value as string | string[]
  return props.multiple
    ? Array.isArray(selected)
      ? selected
      : selected
        ? [selected]
        : []
    : Array.isArray(selected)
      ? (selected[0] ?? '')
      : selected
})
const selectedValues = computed(() =>
  Array.isArray(value.value) ? value.value : value.value ? [value.value] : [],
)
function labelFor(value: string) {
  return props.options.find(option => option.value === value)?.label ?? value
}
const { contains } = useFilter()
// Multiple mode shows the chosen labels joined by ", ". Only text typed past that
// list, after a ", ", is a new query, so the filter follows what is being typed
// instead of the whole field. The joined labels on their own are the selection.
const query = computed(() => {
  if (!props.multiple) return search.value
  const base = selectedValues.value.map(labelFor).join(', ')
  if (search.value === base) return ''
  if (base && search.value.startsWith(`${base}, `))
    return search.value.slice(base.length + 2).trim()
  const separator = search.value.lastIndexOf(', ')
  return (separator === -1 ? search.value : search.value.slice(separator + 2)).trim()
})
const shown = computed(() =>
  props.ignoreFilter || !props.multiple || !query.value
    ? props.options
    : props.options.filter(option => contains(option.label, query.value)),
)
function displayValue(value: unknown) {
  if (Array.isArray(value)) return value.map(item => labelFor(String(item))).join(', ')
  return typeof value === 'string' ? labelFor(value) : ''
}
function update(next: unknown) {
  if (props.disabled) return
  model.value = (
    props.multiple
      ? Array.isArray(next)
        ? next.filter((item): item is string => typeof item === 'string')
        : []
      : typeof next === 'string'
        ? next
        : ''
  ) as ModelValue
}
function updateOpen(next: boolean) {
  if (!props.disabled || !next) open.value = next
}
function clear() {
  if (props.disabled) return
  // The clear button becomes disabled after this update; keep keyboard focus usable.
  input.value?.$el.focus({ preventScroll: true })
  update(props.multiple ? [] : '')
  search.value = ''
  open.value = false
}
</script>

<template>
  <div
    ref="scope"
    v-bind="wrapperAttrs()"
    class="ui-combobox-field"
  >
    <div class="ui-combobox-head">
      <label
        :for="id"
        class="ui-field-label"
        >{{ label }}</label
      >
      <!-- A count is the only thing that says "this one takes several" before you
           open it. The selected labels then read as a plain list inside the field. -->
      <span
        v-if="multiple"
        class="ui-combobox-count"
        aria-hidden="true"
        >{{ selectedValues.length }}</span
      >
    </div>
    <!-- Clicking the field opens the list, the way Select's whole trigger does. The
         chevron still toggles. Focus alone does not open it, so tabbing through a form
         leaves the list closed. -->
    <ComboboxRoot
      :model-value="value"
      :open="open && !disabled"
      :multiple="multiple"
      :disabled="disabled"
      open-on-click
      :ignore-filter="ignoreFilter || multiple"
      :name="name"
      :dir="dir"
      @update:model-value="update"
      @update:open="updateOpen"
    >
      <ComboboxAnchor class="ui-combobox-anchor">
        <ComboboxInput
          v-bind="controlAttrs()"
          :id="id"
          ref="input"
          v-model="search"
          class="ui-combobox-input"
          :placeholder="placeholder"
          :display-value="displayValue"
        />
        <button
          type="button"
          class="ui-combobox-button"
          :aria-label="clearLabel"
          :disabled="disabled || (!selectedValues.length && !search)"
          @click="clear"
        >
          <span
            class="ui-combobox-clear"
            aria-hidden="true"
          />
        </button>
        <ComboboxTrigger
          class="ui-combobox-button"
          :aria-label="toggleLabel"
        >
          <span
            class="ui-combobox-chevron"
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
        </ComboboxTrigger>
      </ComboboxAnchor>
      <ComboboxPortal
        :to="portalTo ?? target"
        :disabled="!portalTo && !target"
      >
        <ComboboxContent
          as-child
          position="popper"
          align="start"
          :side-offset="6"
          :collision-padding="12"
        >
          <FloatingWindow
            kind="list"
            class="ui-combobox-content"
          >
            <ComboboxViewport>
              <ComboboxEmpty class="ui-combobox-empty">
                <slot name="empty">
                  {{ emptyLabel }}
                </slot>
              </ComboboxEmpty>
              <ComboboxItem
                v-for="option in shown"
                :key="option.value"
                class="ui-combobox-item"
                :value="option.value"
                :text-value="option.label"
                :disabled="option.disabled"
              >
                <span>
                  <slot
                    name="option"
                    :option="option"
                    :selected="selectedValues.includes(option.value)"
                    >{{ option.label }}</slot
                  >
                </span>
                <ComboboxItemIndicator
                  class="ui-combobox-indicator"
                  aria-hidden="true"
                />
              </ComboboxItem>
            </ComboboxViewport>
          </FloatingWindow>
        </ComboboxContent>
      </ComboboxPortal>
    </ComboboxRoot>
  </div>
</template>

<style scoped>
/*List chrome and rows share the floating-list language in overlay/surface.css.*/
.ui-combobox-field {
  display: grid;
  gap: 8px;
  min-width: 0;
  max-width: 16rem;
}

.ui-combobox-head {
  display: flex;
  gap: 8px;
  align-items: baseline;
}

.ui-combobox-count {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  font-variant-numeric: tabular-nums;
}

/* The same value line Select draws: one hairline, 45% ink under the gaze, accent
   while the field has focus. The box belongs to the framed presentation, not here. */
.ui-combobox-anchor {
  display: flex;
  gap: 2px;
  align-items: center;
  border-bottom: 1px solid var(--ui-line);
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-combobox-anchor:where(:hover:not(:has(.ui-combobox-input:disabled))) {
  border-bottom-color: var(--ui-line-strong);
}

.ui-combobox-anchor:focus-within {
  border-bottom-color: var(--ui-accent);
}

.ui-combobox-input {
  flex: 1;
  width: 100%;
  min-width: 0;
  padding: 6px 0 3px;
  border: 0;
  outline: none;
  background: transparent;
  color: var(--ui-fg);
  font: inherit;
  font-family: var(--ui-font-text);
  font-size: 15px;
}

.ui-combobox-input::placeholder,
.ui-combobox-empty {
  color: var(--ui-muted);
}

.ui-combobox-button {
  display: grid;
  align-self: stretch;
  place-items: center;
  padding: 0 6px;
  border: 0;
  background: transparent;
  color: var(--ui-muted);
  font: inherit;
  cursor: pointer;
}

.ui-combobox-button:focus-visible {
  outline: 1px solid var(--ui-accent);
  outline-offset: 2px;
}

/* The clear button crosses two hairlines. The chevron is one stroked path, centered
   in its box, and opening turns that box 180°. */
.ui-combobox-chevron {
  position: relative;
  display: block;
  width: 11px;
  height: 7px;
  opacity: 0.6;
  transition: transform var(--ui-dur) var(--ui-ease);
}

.ui-combobox-chevron svg {
  display: block;
}

.ui-combobox-chevron path {
  fill: none;
  stroke: currentColor;
  stroke-width: 1px;
  stroke-linejoin: miter;
}

.ui-combobox-button[data-state='open'] .ui-combobox-chevron {
  transform: rotate(180deg);
}

.ui-combobox-clear {
  position: relative;
  width: 10px;
  height: 10px;
}

.ui-combobox-clear::before,
.ui-combobox-clear::after {
  position: absolute;
  top: calc(50% - 0.5px);
  inset-inline: 0;
  height: 1px;
  background: currentColor;
  content: '';
}

.ui-combobox-clear::before {
  transform: rotate(45deg);
}

.ui-combobox-clear::after {
  transform: rotate(-45deg);
}

/* A searchable field keeps 16px on touch, where the platform zooms the viewport below it. */
@media (hover: none) {
  .ui-combobox-input {
    font-size: 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ui-combobox-item,
  .ui-combobox-chevron {
    transition: none;
  }
}

.ui-combobox-button:disabled,
.ui-combobox-input:disabled {
  opacity: 0.5;
  cursor: not-allowed;
}

/*Row chrome matches Select/Menu.*/
.ui-combobox-empty {
  padding: 12px;
}

/*Rows keep the floating-list language: muted -> fg under the gaze, a faint wash,
   and the 3px accent capsule marking the checked value.*/
.ui-combobox-item {
  position: relative;
  display: flex;
  align-items: center;
  gap: 8px;
  margin: 0;
  padding-block: 0.5em;
  padding-inline: 0.75em;
  border-radius: 0;
  color: var(--ui-muted);
  outline: none;
  cursor: pointer;
  user-select: none;
  transition:
    color var(--ui-dur) var(--ui-ease),
    background-color var(--ui-dur) var(--ui-ease);
}

.ui-combobox-item[data-highlighted] {
  background: var(--ui-wash);
  color: var(--ui-fg);
}

.ui-combobox-item[data-state='checked'] {
  color: var(--ui-fg);
}

.ui-combobox-item[data-state='checked']::before {
  content: '';
  position: absolute;
  top: 50%;
  inset-inline-start: 0;
  width: 3px;
  height: 10px;
  border-radius: var(--ui-radius-sm);
  background: var(--ui-accent);
  transform: translate(-30%, -50%);
}

.ui-combobox-item[data-disabled] {
  opacity: 0.5;
  pointer-events: none;
}

/* The checked marker is the accent capsule above; the reka indicator element
   stays mounted for a11y but carries no chrome. */
.ui-combobox-indicator {
  display: none;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
</style>

<!-- The window teleports past the component scope, so its size override is global. -->
<style>
/* At least the field's width, wider only when a row needs it, and never wider than the
   viewport. The window class is in the selector so this outranks the window's own limits. */
.ui-window.is-list.ui-combobox-content {
  /* The fallback holds until reka measures the field and sets this inline. */
  --reka-combobox-trigger-width: 9.5rem;

  width: max-content;
  min-width: min(var(--reka-combobox-trigger-width), calc(100vw - 24px));
  max-width: calc(100vw - 24px);
  max-height: min(20rem, calc(100dvh - 24px));
}
</style>
