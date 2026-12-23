<script setup lang="ts" generic="T extends string">
import type { ChoiceOption } from '../../vue'
import { useId } from 'vue'

withDefaults(
  defineProps<{
    label: string
    options: ChoiceOption<T>[]
    name?: string
    disabled?: boolean
    required?: boolean
    form?: string
  }>(),
  { disabled: false, required: false },
)
const model = defineModel<T>()
const id = useId()
</script>

<template>
  <fieldset
    class="ui-radio-group"
    :disabled="disabled"
  >
    <legend class="ui-field-label">
      {{ label }}
    </legend>
    <label
      v-for="option in options"
      :key="option.value"
      class="ui-radio-option"
    >
      <input
        v-model="model"
        type="radio"
        :name="name || id"
        :form="form"
        :value="option.value"
        :required="required"
        :disabled="option.disabled"
      />
      <span
        class="ui-radio-mark"
        aria-hidden="true"
      />
      <span>{{ option.label }}</span>
    </label>
  </fieldset>
</template>

<style scoped>
.ui-radio-group {
  display: grid;
  gap: 10px;
  min-width: 0;
  margin: 0;
  padding: 0;
  border: 0;
  color: var(--ui-fg);
  font-family: var(--ui-font-text);
  font-size: 14px;
  line-height: 1.5;
}

.ui-radio-group :deep(legend) {
  margin-block-end: 12px;
  padding: 0;
}

.ui-radio-option {
  display: flex;
  align-items: center;
  gap: 10px;
  cursor: pointer;
}

/* The input stays in the accessibility tree as the control the label points at. */
.ui-radio-option :deep(input) {
  position: absolute;
  width: 1px;
  height: 1px;
  margin: -1px;
  overflow: hidden;
  clip: rect(0 0 0 0);
}

/* The same mark Checkbox draws, round instead of square: a 14px hairline frame that
   takes --ui-fg while hovered or chosen, and an 8px copy of itself inside when chosen. */
.ui-radio-mark {
  display: grid;
  flex: none;
  width: 14px;
  height: 14px;
  place-items: center;
  border: 1px solid var(--ui-line);
  border-radius: 50%;
  transition: border-color var(--ui-dur) var(--ui-ease);
}

.ui-radio-mark::after {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  background: var(--ui-accent);
  content: '';
  opacity: 0;
  transition: opacity var(--ui-dur) var(--ui-ease);
}

.ui-radio-option:hover:has(input:not(:disabled)) .ui-radio-mark,
.ui-radio-option :deep(input:checked) + .ui-radio-mark {
  border-color: var(--ui-fg);
}

.ui-radio-option :deep(input:checked) + .ui-radio-mark::after {
  opacity: 1;
}

.ui-radio-option :deep(input:focus-visible) + .ui-radio-mark {
  outline: 1px solid var(--ui-accent);
  outline-offset: 3px;
}

.ui-radio-option:has(input:disabled) {
  color: var(--ui-muted);
  cursor: not-allowed;
}

.ui-radio-option:has(input:disabled) .ui-radio-mark {
  border-color: var(--ui-muted);
}

@media (prefers-reduced-motion: reduce) {
  .ui-radio-mark,
  .ui-radio-mark::after {
    transition: none;
  }
}

.ui-field-label {
  color: var(--ui-muted);
  font-family: var(--ui-font-meta);
  font-size: 11px;
  letter-spacing: 0.08em;
  text-transform: uppercase;
}
</style>
