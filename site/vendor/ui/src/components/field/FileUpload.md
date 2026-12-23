---
title: FileUpload
designStatus: reviewed
description: A labeled file field with one box: a dashed target while empty, a solid list of what arrived once filled.
props:
  - name: label
    type: string
    required: true
    description: Visible text label for the field.
  - name: chooseText
    type: string
    required: true
    description: The action printed in the empty box, for example "Choose a file".
  - name: hint
    type: string
    description: What the field accepts, printed under the action in the empty box.
  - name: clearLabel
    type: string
    required: true
    description: Accessible name of the button that removes the chosen files.
  - name: multiple
    type: boolean
    description: Allows more than one file; forwarded to the native input.
  - name: resetKey
    type: string | number
    description: Clearing key. Changing its value clears the native input and emits change with an empty file list.
events:
  - name: change
    payload: File[]
    description: Emitted when the native input changes, with its selected files; clear operations emit an empty array.
  - name: cancel
    payload: Event
    description: Native cancel event forwarded to the file input. It is not treated as a change with an empty file list.
---

FileUpload renders one box with a visible `label`. Empty, the box is a dashed target holding `chooseText` and an optional `hint`; once files are chosen it closes to a solid line and lists each file as a kind badge, the name, and the size. The swap is animated: the state that goes away collapses to zero height while the one that arrives grows, so the box does not jump. The badge comes from the extension (`PDF`, `IMG`, `SHEET`, `CODE`, …); a short unknown extension is shown as-is and anything longer reads `FILE`.

It has no `v-model`; listen for the component `change` event to receive a `File[]`. The `clear()` method is exposed on the component instance. Changing `resetKey` or calling `clear()` empties the native input and emits `change` with `[]`. The native input covers the whole box at zero opacity, so a click anywhere, a drop, and the keyboard all reach the real control.

Native file input attributes such as `accept`, `capture`, `name`, `required`, and `disabled` are forwarded to the input; use the `multiple` prop for multi-select. `class` and `style` apply to the outer label. The input type is fixed to `file`; do not pass `value`. Browsers do not allow JavaScript to prefill a file input. `accept` is a picker hint, not file validation. FileUpload does not upload files or retain them in application state. Keep selected files in the consumer and synchronize that state when clearing or resetting the form. A native `cancel` event is forwarded and is distinct from an empty `change` event.

The component has no slots. Its styles use the UI library tokens and do not depend on fonts, routes, or business state. Import `tokens.css` in the caller and place the component inside an element with `class="ui"`.

## Usage

```vue
<script setup lang="ts">
import { FileUpload } from '@froq/ui'
import { ref } from 'vue'
import '@froq/ui/tokens.css'

const resetKey = ref(0)
const files = ref<File[]>([])

function handleCancel() {
  console.info('File picker canceled')
}
</script>

<template>
  <div class="ui">
    <FileUpload
      label="Attachments"
      choose-text="Choose files, or drop them here"
      hint="Images, PDF, spreadsheets, ZIP up to 10 MB each"
      clear-label="Remove every file"
      multiple
      :reset-key="resetKey"
      @change="files = $event"
      @cancel="handleCancel"
    />
    <button
      type="button"
      @click="resetKey++"
    >
      Clear selection
    </button>
    <p>{{ files.length }} files selected</p>
  </div>
</template>
```
