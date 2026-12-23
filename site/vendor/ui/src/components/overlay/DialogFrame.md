---
title: DialogFrame
designStatus: reviewed
internal: true
usedBy:
  - Dialog
  - Drawer
description: The shell a modal renders into.
props:
  - name: title
    type: string
    description: Heading at the top of the shell, set in the display face.
  - name: description
    type: string
    description: Muted line under the title. Omitted when empty.
  - name: closeLabel
    type: string
    description: Accessible name for the close button. Required whenever the close is rendered.
  - name: renderClose
    type: boolean
    default: 'true'
    description: Draw the quiet close button in the top corner. Drawer turns it off where it carries its own handle.
slots:
  - name: default
    description: Body content, between the header and the footer.
  - name: footer
    description: Actions below a hairline rule. The footer is left out when the slot is empty.
---

DialogFrame is the shell a modal renders into: a 1px `--ui-line-strong` panel on the 2px control radius, a 28px `--ui-font-display` title, a muted description, a quiet close button in the top corner, a body, and a footer above a hairline rule. It is fixed to the viewport and centred, and it scrolls inside its own maximum height.

## Usage

You normally get the frame by using Dialog, which supplies the modal root, the backdrop, focus handling, and dismissal.

```vue
<script setup lang="ts">
import { Dialog } from '@froq/ui'
import { ref } from 'vue'

const open = ref(false)
</script>

<template>
  <div class="ui">
    <Dialog
      v-model="open"
      title="Document details"
      close-label="Close"
    >
      <p>Body content stays with the caller.</p>
    </Dialog>
  </div>
</template>
```

Render the frame directly only when you bring your own dialog root. Its title, description, and close button are Reka's dialog primitives, so they need that root above them.

## Presentation

The panel, title, description, body spacing, footer rule, and close button read only the tokens. The close button is the 14px hairline cross the rest of the library draws, sized to a 28px target in the top corner, 14px from each edge.
