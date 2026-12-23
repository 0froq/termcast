---
title: ToggleIconButton
designStatus: stable
description: An icon-only button that holds a pressed on/off state and swaps its glyph.
props:
  - name: label
    type: string
    required: true
    description: Accessible name, required since the content is only an icon.
  - name: type
    type: "'button' | 'submit' | 'reset'"
    default: button
    description: Native button type.
  - name: flavor
    type: "'framed' | 'bare'"
    default: framed
    description: `framed` draws the hairline box, `bare` lets the icon carry the affordance alone.
  - name: disabled
    type: boolean
    default: 'false'
    description: Disabled state.
model:
  name: default
  type: boolean
  default: 'false'
  description: Whether the button is pressed. Toggles on activation and sets `aria-pressed`.
slots:
  - name: icon
    description: Icon for the off state, usually the outline or linear variant.
  - name: iconOn
    description: Icon for the on state, usually the filled variant. Falls back to `icon`.
---

ToggleIconButton is the icon-only counterpart of `ToggleButton`: a held state, not a one-shot action. `label` is required for the accessible name. `flavor` picks the surface: `framed` wears the same hairline box as `Button`, `bare` drops it for an icon that reads as clickable on its own. Hovering the unpressed button fills it with `--ui-wash` (a framed one also lifts its hairline to `--ui-muted`); pressing keeps the tone wash. Pressed, the glyph takes the `tone` colour; a framed button also fills with a 10% wash of it, a bare one only shows the glyph.

Sizing is em all the way down: the box is `2.5em` and the glyph is `1.25em`, so a `font-size` on the button scales both together. To move only the glyph, set `--ui-toggle-icon-button-glyph-size`.

Pass the same glyph in different weights — an outline `icon` and a filled `iconOn` — so the state reads as the icon filling in rather than a layout jump. For a text version use `ToggleButton`; for a one-shot icon action use `IconButton`.

## Usage

```vue
<script setup lang="ts">
import { ToggleIconButton } from '@froq/ui'
import { ref } from 'vue'

const starred = ref(false)
</script>

<template>
  <div class="ui">
    <ToggleIconButton
      v-model="starred"
      label="Star"
    >
      <template #icon>
        <svg
          viewBox="0 0 24 24"
          fill="none"
          stroke="currentColor"
        >
          <path d="m12 3 2.7 5.6 6.1.8-4.5 4.2 1.1 6-5.4-2.9-5.4 2.9 1.1-6L3.2 9.4l6.1-.8L12 3Z" />
        </svg>
      </template>
      <template #iconOn>
        <svg
          viewBox="0 0 24 24"
          fill="currentColor"
        >
          <path d="m12 3 2.7 5.6 6.1.8-4.5 4.2 1.1 6-5.4-2.9-5.4 2.9 1.1-6L3.2 9.4l6.1-.8L12 3Z" />
        </svg>
      </template>
    </ToggleIconButton>
  </div>
</template>
```
