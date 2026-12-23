---
title: ProseH5
designStatus: reviewed
description: 用标题衬线字排的小标题。
props:
  - name: mark
    type: boolean
    default: 'false'
    description: 把 `#5` 挂在栏的起始侧外面，标题仍和正文对齐。标注是 11px 的等宽字，弱化色，不进无障碍名称。
slots:
  - name: default
    description: 标题文字。
---

`ProseH5` 用标题衬线字渲染标题，字号 20px，字重 400，颜色和其余标题一致，行高 1.4。`ProseH6` 小一级，颜色相同。两级都比 16px 的正文大。`mark` 把 `#5` 挂在栏的起始侧外面，标题仍和正文对齐。
