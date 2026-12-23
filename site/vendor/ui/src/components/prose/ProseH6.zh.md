---
title: ProseH6
designStatus: reviewed
description: 用标题衬线字排的最后一级标题。
props:
  - name: mark
    type: boolean
    default: 'false'
    description: 把 `#6` 挂在栏的起始侧外面，标题仍和正文对齐。标注是 11px 的等宽字，弱化色，不进无障碍名称。
slots:
  - name: default
    description: 标题文字。
---

`ProseH6` 是最后一级标题，标题衬线字，字号 18px，字重 400，颜色和其余标题一致，行高 1.4。它比 16px 的正文大。`mark` 把 `#6` 挂在栏的起始侧外面，标题仍和正文对齐。
