---
title: ContextMenuState
designStatus: reviewed
internal: true
usedBy:
  - ContextMenu
description: The gesture guard behind ContextMenu.
props:
  - name: disabled
    type: boolean
    required: true
    description: Refuse an opening request, and close a menu that is already open.
slots:
  - name: default
    description: Receives { prepare }, to run on the trigger's contextmenu and touch pointerdown.
---

ContextMenuState is the guard behind ContextMenu. It renders nothing of its own: the default slot receives `prepare`, and the trigger runs it on `contextmenu` and on `pointerdown` from touch or pen. A gesture that starts while the control is disabled, or one that a descendant cancels, never opens the menu, and a request left over from an earlier gesture cannot revive it. Turning `disabled` on closes an open menu.

It exposes `close()`, which bumps a revision before closing, so a queued opening from the same gesture cannot reopen the menu.

## Usage

Render it under a context menu root, with the trigger inside its default slot.

```vue
<ContextMenuState v-slot="{ prepare }" :disabled="false">
  <ContextMenuTrigger
    @contextmenu.capture="prepare"
    @pointerdown.capture="prepare"
  >
    <slot />
  </ContextMenuTrigger>
</ContextMenuState>
```

ContextMenu already does this. Reach for the state guard directly only when you assemble a context menu from Reka primitives yourself.
