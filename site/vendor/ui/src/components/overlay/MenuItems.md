---
title: MenuItems
designStatus: reviewed
internal: true
usedBy:
  - Menu
  - ContextMenu
description: The row list inside a menu window.
props:
  - name: items
    type: MenuItem[]
    required: true
    description: Rows with a value, a label, and optional disabled, separatorBefore, and children.
  - name: kind
    type: "'dropdown' | 'context'"
    default: dropdown
    description: Which Reka item set to render. Menu passes dropdown, ContextMenu passes context.
  - name: portalTo
    type: string | HTMLElement
    description: Where nested submenu windows teleport. Submenus stay inline when it is omitted.
slots:
  - name: item
    description: Row content, receives { item }. The label stays the plain-text name used for typeahead.
---

MenuItems renders the rows of a menu: labels, separators, disabled rows, and nested submenus that open their own window. It renders Reka's item primitives, so it has to sit inside a menu root and a menu window. Menu and ContextMenu assemble exactly that, and the demo below opens a real menu around these rows.

## Presentation

Rows are `--ui-muted` until the gaze, take a 6% `--ui-fg` wash and `--ui-fg` text when highlighted, and mark the current row with the 3px `--ui-accent` capsule in the start gutter. Separators are a 1px `--ui-line` rule with 4px above and below. A row with children carries the 5px corner chevron, mirrored under RTL, and opens a nested window one layer higher.

All of it reads only the tokens, and the row fade and the chevron transition stop under `prefers-reduced-motion: reduce`.
