---
title: ProseH3
designStatus: reviewed
description: 用标题衬线字排的小节标题。
props:
  - name: mark
    type: boolean
    default: 'false'
    description: 把 `#3` 挂在栏的起始侧外面，标题仍和正文对齐。标注是 11px 的等宽字，弱化色，不进无障碍名称。
slots:
  - name: default
    description: 标题文字。
---

`ProseH3` 用标题衬线字渲染小节标题，字号 28px，字重 400。这套字只有这一档字重。六级标题都用它，阶梯只改字号，不改字体。它的上边距比章节标题小。`mark` 把 `#3` 挂在栏的起始侧外面，标题仍和正文对齐。
