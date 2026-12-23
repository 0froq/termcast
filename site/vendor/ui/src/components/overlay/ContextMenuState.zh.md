---
title: ContextMenuState
designStatus: reviewed
internal: true
usedBy:
  - ContextMenu
description: ContextMenu 背后的手势守卫。
props:
  - name: disabled
    type: boolean
    required: true
    description: 拒绝打开请求，并关掉已经打开的菜单。
slots:
  - name: default
    description: 参数为 { prepare }，在触发器的 contextmenu 和触屏 pointerdown 上调用。
---

ContextMenuState 是 ContextMenu 背后的守卫，自己不渲染任何东西。默认插槽拿到 `prepare`，触发器在 `contextmenu` 以及触屏或手写的 `pointerdown` 上调用它。控件禁用期间开始的手势、被后代取消的手势都不会打开菜单，前一次手势留下的请求也复活不了。把 `disabled` 打开会关掉已开的菜单。

它暴露 `close()`，先推进一次 revision 再关闭，所以同一次手势里排队的打开请求没法把菜单重新打开。

## 用法

放在 context menu 根下面，把触发器放进默认插槽。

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

ContextMenu 已经这么做了。只有你自己用 Reka 原语拼右键菜单时，才需要直接用这个守卫。
