---
title: Button
designStatus: stable
description: A native button with a small, consistent surface style.
props:
  - name: type
    type: "'button' | 'submit' | 'reset'"
    default: button
    description: The native button type. Defaults to `button`, so a click never submits a surrounding form by accident.
  - name: action
    type: '() => unknown | Promise<unknown>'
    description: Action to run on click. Resolve flashes success, reject flashes failure.
slots:
  - name: default
    description: Button content.
---

Button renders a native `<button>`. Use its default slot for the button label or content. It does not declare a `disabled` prop, but Vue automatically applies undeclared attributes such as `disabled`, `name`, `aria-label`, `class`, and `style` to the root button. Every rule in the component is a plain scoped class, so a `style` you pass wins over it without `!important`.

Sizing follows the font. Padding is `0.25em 0.75em` and the corner mark is `0.25em`, so a button set in display type keeps its proportions. Both sit on a 0.25em grid. The frame uses `--ui-line` at rest, `--ui-muted` on hover, `--ui-fg` on focus, and `--ui-radius` for corners. Hover also lays a `--ui-wash` under the button.

## Usage

```vue
<script setup lang="ts">
import { Button } from '@froq/ui'
</script>

<template>
  <div class="ui">
    <Button type="button"> Save </Button>
  </div>
</template>
```
