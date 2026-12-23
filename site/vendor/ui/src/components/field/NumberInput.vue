<script setup lang="ts">
import { computed } from 'vue'
import { useControlAttrs } from '../../vue'

defineOptions({ inheritAttrs: false })
const props = defineProps<{
  label: string
  min?: number
  max?: number
  step?: number | 'any'
  disabled?: boolean
}>()
const model = defineModel<number | undefined>()
const value = computed(() =>
  model.value !== undefined && Number.isFinite(model.value) ? model.value : '',
)
const { wrapperAttrs, controlAttrs } = useControlAttrs()
function update(event: Event): void {
  const next = (event.currentTarget as HTMLInputElement).valueAsNumber
  model.value = Number.isFinite(next) ? next : undefined
}

const size = computed(() => (typeof props.step === 'number' ? props.step : 1))
const atMin = computed(() => props.min !== undefined && (model.value ?? 0) <= props.min)
const atMax = computed(() => props.max !== undefined && (model.value ?? 0) >= props.max)

/** One step from here, clamped to the range. An empty field starts from zero. */
function bump(direction: 1 | -1): void {
  if (props.disabled) return
  let next = (model.value ?? 0) + direction * size.value
  if (props.min !== undefined) next = Math.max(props.min, next)
  if (props.max !== undefined) next = Math.min(props.max, next)
  model.value = next
}
</script>

<template>
  <label
    v-bind="wrapperAttrs()"
    class="ui-field"
  >
    <span class="ui-field-label">{{ label }}</span>
    <span class="ui-number">
      <input
        v-bind="controlAttrs()"
        class="ui-field-control"
        type="number"
        inputmode="decimal"
        :value="value"
        :min="min"
        :max="max"
        :step="step"
        :disabled="disabled"
        @input="update"
      />
      <!-- Two hairline corners instead of the native spinner: the same mark the
           buttons use for "there is more behind this", standing still so the field
           still reads as a number when nothing is hovered. -->
      <span
        class="ui-number-steps"
        aria-hidden="true"
      >
        <button
          type="button"
          class="ui-number-step"
          tabindex="-1"
          :disabled="disabled || atMax"
          @click="bump(1)"
        >
          <span class="ui-number-chevron is-up" />
        </button>
        <button
          type="button"
          class="ui-number-step"
          tabindex="-1"
          :disabled="disabled || atMin"
          @click="bump(-1)"
        >
          <span class="ui-number-chevron is-down" />
        </button>
      </span>
    </span>
  </label>
</template>

<style scoped>
.ui-field-control[aria-invalid='true'] {
  border-bottom-color: var(--ui-accent);
  color: var(--ui-danger);
}

/* A number is short. The field stops well before the text fields do, so it does
   not leave a metre of empty line for three digits. */
.ui-field {
  display: grid;
  gap: 8px;
  width: 100%;
  max-width: 8rem;
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}

.ui-number {
  position: relative;
  display: block;
}

.ui-field-control {
  width: 100%;
  padding: 6px 1.9em 3px 0;
  border: 0;
  border-bottom: 1px solid var(--ui-line);
  border-radius: 0;
  appearance: none;
  background: none;
  color: var(--ui-fg);
  font: inherit;
  font-family: var(--ui-font-text);
  font-size: 15px;
  transition: border-color var(--ui-dur) var(--ui-ease);
}

/* Idle hairline, 45% ink under the gaze, accent on focus: the ladder Select's value
   line uses, so one field surface behaves the same everywhere. */
.ui-field-control:where(:hover:not(:disabled)) {
  border-color: var(--ui-line-strong);
}

.ui-field-control:focus {
  border-bottom-color: var(--ui-accent);
  outline: none;
}

.ui-field-control:disabled {
  color: var(--ui-muted);
  cursor: not-allowed;
  opacity: 0.55;
}

/* The native spinner is never shown; the corners below do the same job in our hand. */
.ui-field-control::-webkit-outer-spin-button,
.ui-field-control::-webkit-inner-spin-button {
  margin: 0;
  appearance: none;
}

.ui-field-control {
  -moz-appearance: textfield;
}

.ui-number-steps {
  position: absolute;
  inset-block: 0;
  inset-inline-end: 0;
  display: grid;
  align-content: center;
  gap: 2px;
}

.ui-number-step {
  display: grid;
  width: 1.4em;
  height: 0.7em;
  padding: 0;
  place-items: center;
  border: 0;
  background: none;
  cursor: pointer;
}

.ui-number-chevron {
  width: 0.32em;
  height: 0.32em;
  border-block-start: 1px solid var(--ui-line-strong);
  border-inline-start: 1px solid var(--ui-line-strong);
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-number-chevron.is-up {
  transform: translateY(0.08em) rotate(45deg);
}

.ui-number-chevron.is-down {
  transform: translateY(-0.08em) rotate(225deg);
}

.ui-number:hover .ui-number-chevron {
  border-color: var(--ui-muted);
}

.ui-number-step:hover:not(:disabled) .ui-number-chevron {
  border-color: var(--ui-fg);
}

.ui-number-step:disabled {
  cursor: default;
}

.ui-number-step:disabled .ui-number-chevron {
  border-color: var(--ui-line);
}

.ui-field-control:focus ~ .ui-number-steps .ui-number-chevron {
  border-color: var(--ui-fg);
}

@media (prefers-reduced-motion: reduce) {
  .ui-number-chevron {
    transition: none;
  }
}

/* A typed field keeps 16px on touch, where the platform zooms the viewport below it. */
@media (hover: none) {
  .ui-field-control {
    font-size: 16px;
  }
}

@media (prefers-reduced-motion: reduce) {
  .ui-field-control {
    transition: none;
  }
}
</style>
