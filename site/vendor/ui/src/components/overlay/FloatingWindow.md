---
title: FloatingWindow
designStatus: reviewed
internal: true
usedBy:
  - Menu
  - ContextMenu
  - Select
  - Combobox
  - Tooltip
  - HoverCard
  - Popover
  - DatePicker
description: The window every layer opens from its control.
props:
  - name: kind
    type: "'list' | 'panel'"
    required: true
    description: '`list` is the control-tier list: radius 0, meta type, its own scrolling viewport. `panel` is every other floating surface: control radius, body type, 0.5em block padding, 1em inline padding.'
slots:
  - name: default
    description: The window's contents, usually a list viewport or a panel body.
---

FloatingWindow is the surface a layer opens from its control. It owns the hairline ring, the background, the layer order, and the type. It owns nothing about placement: the popper that renders it supplies position, side, and open state as attributes.

## Usage

Pass it as the child of a popper content set to `as-child`, so the popper element itself becomes the window. Add a class for size and scrolling. Panel padding is the window's own `0.5em` block and `1em` inline. A panel that has to clear corner chrome sets `--ui-panel-inline-end`.

```vue
<script setup lang="ts">
import { FloatingWindow } from '@froq/ui'
</script>

<template>
  <div class="ui">
    <FloatingWindow kind="panel">
      A surface for content that belongs to the control that opened it.
    </FloatingWindow>
  </div>
</template>
```

## Presentation

`list` is the control-tier list. Radius 0, a 1px `--ui-line` ring and no shadow, a 4px block padding, `12px/1.4` `--ui-font-meta`, a minimum width of 9.5rem, and its own scrolling viewport capped to the viewport height. Menu, ContextMenu, Select, and Combobox draw their lists with it.

`panel` is every other floating surface. It keeps `--ui-radius`, `14px/1.5` `--ui-font-text`, `0.5em` block padding and `1em` inline padding. Width and scrolling stay with the component. Tooltip, HoverCard, and Popover wear that padding. Popover raises `--ui-panel-inline-end` to clear its close cross. The DatePicker panel keeps the shell and sets its own `0.75em` inset, because its content is a calendar grid.

Both tiers read only the tokens. The window carries the `ui` class itself, because a portaled window has to bring its own token scope.
