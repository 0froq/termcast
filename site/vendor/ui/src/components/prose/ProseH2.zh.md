---
title: ProseH2
designStatus: reviewed
description: 用标题衬线字排的章节标题。
props:
  - name: mark
    type: boolean
    default: 'false'
    description: 把 `#2` 挂在栏的起始侧外面，标题仍和正文对齐。标注是 11px 的等宽字，弱化色，不进无障碍名称。
slots:
  - name: default
    description: 标题文字。
---

`ProseH2` 用标题衬线字渲染章节标题，字号 32px，字重 400。较大的上边距让新章节与上文断开。主章节用它，下一层用 `ProseH3`。`mark` 把 `#2` 挂在栏的起始侧外面，标题仍和正文对齐。
