---
title: Choice
designStatus: reviewed
description: One choice out of a row of words, marked by a sliding line or a drawn ring.
model:
  type: T
  required: true
  description: The value of the chosen option.
props:
  - name: options
    type: 'ChoiceOption<T>[]'
    required: true
    description: The words. Each option has a value and a label, and may be disabled.
  - name: label
    type: string
    description: Visible label that names the group.
  - name: flavor
    type: "'rule' | 'circle'"
    default: rule
    description: The mark. `rule` slides a line along the word, `circle` draws a ring around it.
  - name: orientation
    type: "'horizontal' | 'vertical'"
    default: horizontal
    description: Lay the words in a row or a column. In a column the line moves to the leading edge of the word.
  - name: color
    type: string
    description: Colour of the line and the ring. Any CSS colour. Defaults to the accent.
  - name: name
    type: string
    description: Submits the chosen value through a hidden input. This is not a native radio and does not provide native required validation.
  - name: disabled
    type: boolean
    default: 'false'
    description: Disable the entire group.
---

Choice is one selection among words, not a stack of boxes. `flavor` changes only the mark, and both marks take the same colour: the accent, unless `color` says otherwise. `rule` keeps the chosen word in the foreground with a line that slides to the next word, stretching across the gap and settling against it. In a row the line sits under the word. In a column it moves to the word's leading edge. `circle` draws a loose ring around the word and draws it again on each change while the previous ring retracts along its stroke. Reduced motion skips the slide and the drawing.

The custom button radio group is a single tab stop. Arrow keys, Home, and End move the selection; disabled options are skipped. Modified keys are not consumed. If the current value is missing or disabled, the first enabled option becomes the Tab entry point without changing the model. When every option is disabled, none is tabbable. The `disabled` prop disables the whole group.

`name` renders a hidden input that submits the chosen value. It is not a native radio group, so it does not provide native required validation. Use `RadioGroup` when the form needs real radio inputs.

## Usage

```vue
<script setup lang="ts">
import { Choice } from '@froq/ui'
import { ref } from 'vue'

const tone = ref('plain')
const options = [
  { value: 'quiet', label: 'quiet' },
  { value: 'plain', label: 'plain' },
  { value: 'loud', label: 'loud' },
]
</script>

<template>
  <div class="ui">
    <Choice
      v-model="tone"
      label="Tone"
      :options="options"
    />
  </div>
</template>
```
