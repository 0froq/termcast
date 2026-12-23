---
title: Select
designStatus: reviewed
description: A single-value select with native and custom presentations.
model:
  type: string
  required: true
  description: The value of the selected option.
props:
  - name: native
    type: boolean
    default: 'false'
    description: Use the platform select instead of the custom listbox; the surface is the same either way.
  - name: hideLabel
    type: boolean
    default: 'false'
    description: Hide the visible label while retaining an accessible name.
  - name: accent
    type: string
    description: Optional CSS color overriding --ui-accent within this control.
  - name: align
    type: start | center | end
    default: start
    description: Alignment of the custom dropdown relative to its trigger.
  - name: disabled
    type: boolean
    description: Disable the control in either mode.
  - name: required
    type: boolean
    description: Require a value when used in a form.
  - name: name
    type: string
    description: Form field name in either mode.
  - name: framed
    type: boolean
    default: 'false'
    description: Full outline instead of the underline.
  - name: label
    type: string
    required: true
    description: Visible text label for the select.
  - name: options
    type: ChoiceOption[]
    required: true
    description: Options with a string value, display label, and optional disabled state.
---

Select renders a custom accessible combobox/listbox by default. Set `native` to swap in the platform `<select>` without changing how the control looks. Pass options as `{ value, label, disabled? }` and bind a string with `v-model`. `disabled`, `required`, and `name` work in both modes. Other attributes and event listeners go to the native select or custom trigger; `class` and `style` go to the outer container. This is single-value only; use `v-model`, not `value` or `multiple`.

## Usage

```vue
<script setup lang="ts">
import { Select } from '@froq/ui'
import { ref } from 'vue'

const options = [
  { value: 'quiet', label: 'Quiet' },
  { value: 'plain', label: 'Plain' },
]
const tone = ref('plain')
</script>

<template>
  <div class="ui">
    <Select
      v-model="tone"
      label="Tone"
      :options="options"
    />
  </div>
</template>
```

## Presentation

Both presentations paint one surface in the quiet-control type scale: `--ui-font-text` at 14px, the size Pick's words use. The default is the hairline value line; `framed` swaps it for a full `--ui-line` outline on the 2px control radius Combobox wears. The chevron is the mark Button puts on an overlay trigger, 12px from the inline end, and 31px of trailing padding keeps the value clear of it; the chevron ignores pointer events, so native mouse, keyboard, touch and assistive-technology behavior stays on the select. Hover lifts the rule to 45% ink, focus and the open custom list move it to `--ui-accent`, and a disabled control takes `--ui-muted`. Nothing on the surface reads a color outside the token contract. The field fills its container up to 16rem. The list is at least that wide, grows to fit its longest row, and stops at the viewport.

The custom list matches Menu: a `--ui-line` hairline, radius 0, no shadow, and 12px `--ui-font-meta`. A highlighted row takes `--ui-fg` text over a 6% `--ui-fg` wash. The checked row keeps `--ui-fg` text and a 3px `--ui-accent` capsule in the start gutter. Selection is independent of disabled state. Arrow keys, typeahead, Enter/Space, Escape, and outside dismissal are handled by Reka UI. The dropdown stays inside the control's token scope, including when portaled. Reduced-motion preferences disable the custom list's transitions. See [Language](/docs/language).

```vue
<Select v-model="tone" :options="options" label="Tone" hide-label accent="oklch(65% 0.16 145)" />
```

`accent` is assigned directly to `--ui-accent`: HEX (including alpha), named colors, `rgb()`, `hsl()`, `oklch()`, `color(display-p3 ...)`, and `var(--brand-color)` work when supported by the browser. There is no HEX-only parsing or JavaScript conversion. Omit it to inherit the consumer's accent. Choose an accent with sufficient contrast against `--ui-bg`; this API does not automatically adjust contrast or opacity.

The `option` slot receives `{ option }` to decorate option text (for example its `lang` attribute). The native mode renders plain options and ignores the slot. Keep `option.label` as the plain-text name used for keyboard search and the selected value. No trigger slot is needed for the standard presentation.
