<script setup lang="ts">
import type { ChoiceOption } from '../../vue'
import {
  SelectContent,
  SelectItem,
  SelectItemIndicator,
  SelectItemText,
  SelectPortal,
  SelectRoot,
  SelectTrigger,
  SelectValue,
  SelectViewport,
} from 'reka-ui'
import { useId, useTemplateRef } from 'vue'
import { useControlAttrs } from '../../vue'
import FloatingWindow from '../overlay/FloatingWindow.vue'

defineOptions({ inheritAttrs: false })

withDefaults(
  defineProps<{
    label: string
    options: ChoiceOption[]
    framed?: boolean
    native?: boolean
    hideLabel?: boolean
    accent?: string
    disabled?: boolean
    required?: boolean
    name?: string
    align?: 'start' | 'center' | 'end'
  }>(),
  { native: false, align: 'start' },
)
defineSlots<{ option?: (scope: { option: ChoiceOption }) => unknown }>()

const model = defineModel<string>({ required: true })
const { wrapperAttrs, controlAttrs } = useControlAttrs()
const portal = useTemplateRef<HTMLElement>('portal')
const id = useId()

function preventRepeatedSelection(event: MouseEvent): void {
  if (event.detail > 1) event.preventDefault()
}
</script>

<template>
  <div
    v-bind="wrapperAttrs()"
    class="ui-field"
    :style="accent ? { '--ui-accent': accent } : undefined"
  >
    <label
      v-if="!hideLabel"
      :for="String(controlAttrs().id ?? id)"
      class="ui-field-label"
      >{{ label }}</label
    >
    <!-- One surface for both presentations: the select and the custom trigger wear
         the same class, so `native` changes behavior only, never the look. -->
    <span class="ui-select-control">
      <select
        v-if="native"
        v-bind="controlAttrs()"
        :id="String(controlAttrs().id ?? id)"
        v-model="model"
        class="ui-select-input"
        :class="{ 'is-framed': framed }"
        :aria-label="hideLabel ? label : undefined"
        :disabled="disabled"
        :required="required"
        :name="name"
      >
        <option
          v-for="option in options"
          :key="option.value"
          :value="option.value"
          :disabled="option.disabled"
        >
          {{ option.label }}
        </option>
      </select>
      <SelectRoot
        v-else
        v-model="model"
        :disabled="disabled"
        :required="required"
        :name="name"
      >
        <div
          ref="portal"
          class="ui-select-portal"
        />
        <SelectTrigger
          v-bind="controlAttrs()"
          :id="String(controlAttrs().id ?? id)"
          class="ui-select-input"
          :class="{ 'is-framed': framed }"
          :aria-label="label"
          @mousedown.capture="preventRepeatedSelection"
          @selectstart.prevent
          @dblclick.prevent.stop
        >
          <SelectValue class="ui-select-value">
            {{ options.find(option => option.value === model)?.label }}
          </SelectValue>
        </SelectTrigger>
        <SelectPortal
          :to="portal ?? undefined"
          :disabled="!portal"
        >
          <SelectContent
            as-child
            position="popper"
            :align="align"
            :side-offset="4"
            :collision-padding="12"
            :body-lock="false"
            @mousedown.capture="preventRepeatedSelection"
            @selectstart.prevent
            @dblclick.prevent.stop
          >
            <!-- The portal lands outside the element that carries the accent, so the
                 list has to be told again or its checked bar falls back to the theme. -->
            <FloatingWindow
              kind="list"
              class="ui-select-content"
              :style="accent ? { '--ui-accent': accent } : undefined"
            >
              <SelectViewport>
                <SelectItem
                  v-for="option in options"
                  :key="option.value"
                  :value="option.value"
                  :disabled="option.disabled"
                  :text-value="option.label"
                  class="ui-select-item"
                >
                  <SelectItemText>
                    <slot
                      name="option"
                      :option="option"
                    >
                      {{ option.label }}
                    </slot>
                  </SelectItemText>
                  <SelectItemIndicator
                    class="ui-select-indicator"
                    aria-hidden="true"
                  />
                </SelectItem>
              </SelectViewport>
            </FloatingWindow>
          </SelectContent>
        </SelectPortal>
      </SelectRoot>
      <span
        class="ui-select-chevron"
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
    </span>
  </div>
</template>

<style scoped>
.ui-select-control {
  position: relative;
  display: block;
  min-width: 0;
}

/* Both presentations paint one surface in the field type scale: the hairline value
   line, or a framed field on the control radius. The trailing padding holds the
   shared chevron. */
.ui-select-input {
  box-sizing: border-box;
  width: 100%;
  min-width: 0;
  padding-block: 6px 3px;
  padding-inline: 0 31px;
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
  text-align: start;
  text-overflow: ellipsis;
  white-space: nowrap;
  user-select: none;
  cursor: pointer;
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-select-input.is-framed {
  padding-block: 8px;
  padding-inline: 12px 31px;
  border: 1px solid var(--ui-line);
  border-radius: var(--ui-radius);
}

/* Idle hairline, then the 45% ink the quiet underline uses under the gaze, then the
   accent on focus or while the list is open. `:where` keeps hover below focus, so a
   pointer resting on a focused control never pulls the accent off the rule. */
.ui-select-input:where(:hover:not(:disabled)) {
  border-color: var(--ui-line-strong);
}

.ui-select-input:focus-visible,
.ui-select-input[data-state='open'] {
  border-bottom-color: var(--ui-accent);
  outline: none;
}

.ui-select-input.is-framed:focus-visible,
.ui-select-input.is-framed[data-state='open'] {
  border-color: var(--ui-accent);
}

.ui-select-input:disabled {
  color: var(--ui-muted);
  cursor: not-allowed;
  opacity: 0.55;
}

.ui-select-input[aria-invalid='true'] {
  border-bottom-color: var(--ui-accent);
  color: var(--ui-danger);
}

.ui-select-input.is-framed[aria-invalid='true'] {
  border-color: var(--ui-accent);
}

/* The value sits in its own span, so it takes the trigger's line box and clips long labels. */
.ui-select-value {
  display: block;
  overflow: hidden;
  text-overflow: ellipsis;
}

/* The same stroked chevron DatePicker and Combobox use. The ink sits in the middle
   of the box, and the transform only rotates it. */
.ui-select-chevron {
  position: absolute;
  inset-inline-end: 12px;
  top: 50%;
  display: block;
  width: 11px;
  height: 7px;
  margin-top: -3.5px;
  color: var(--ui-muted);
  opacity: 0.6;
  pointer-events: none;
  transition:
    color var(--ui-dur) var(--ui-ease),
    transform var(--ui-dur) var(--ui-ease);
}

.ui-select-chevron svg {
  display: block;
}

.ui-select-chevron path {
  fill: none;
  stroke: currentColor;
  stroke-width: 1px;
  stroke-linejoin: miter;
}

.ui-select-control:has(.ui-select-input:hover:not(:disabled)) .ui-select-chevron,
.ui-select-control:has(.ui-select-input:focus-visible) .ui-select-chevron {
  color: var(--ui-fg);
}

.ui-select-control:has(.ui-select-input[data-state='open']) .ui-select-chevron {
  transform: rotate(180deg);
}

.ui-select-portal {
  position: absolute;
  inset-block-start: 0;
  inset-inline-start: 0;
  width: 0;
  height: 0;
}

/*Rows keep the floating-list language: muted -> fg under the gaze, a faint wash,
   and the 3px accent capsule marking the checked value.*/
.ui-select-item {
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

.ui-select-item[data-highlighted] {
  background: var(--ui-wash);
  color: var(--ui-fg);
}

.ui-select-item[data-state='checked'] {
  color: var(--ui-fg);
}

.ui-select-item[data-state='checked']::before {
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

.ui-select-item[data-disabled] {
  opacity: 0.5;
  pointer-events: none;
}

@media (prefers-reduced-motion: reduce) {
  .ui-select-input,
  .ui-select-chevron,
  .ui-select-item {
    transition: none;
  }
}

/* A select keeps 16px on touch, where the platform zooms the viewport below it. */
@media (hover: none) {
  .ui-select-input {
    font-size: 16px;
  }
}

/* The checked marker is the accent capsule above; the reka indicator element
   stays mounted for a11y but carries no chrome. */
.ui-select-indicator {
  display: none;
}

.ui-field {
  display: grid;
  gap: 8px;
  max-width: 16rem;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
</style>

<!-- The list teleports past this scope, and it has to beat the window's own width,
     so the override is global and names the window class. At least the trigger's width,
     wider only when a row needs it, and never wider than the viewport. -->
<style>
.ui-window.is-list.ui-select-content {
  /* The fallback holds until reka measures the trigger and sets this inline. */
  --reka-select-trigger-width: 9.5rem;

  width: max-content;
  min-width: min(var(--reka-select-trigger-width), calc(100vw - 24px));
  max-width: calc(100vw - 24px);
}
</style>
