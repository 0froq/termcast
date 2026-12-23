---
title: ProseH1
designStatus: reviewed
description: 用标题衬线字排的页面主标题。
props:
  - name: mark
    type: boolean
    default: 'false'
    description: 把 `#1` 挂在栏的起始侧外面，标题仍和正文对齐。标注是 11px 的等宽字，弱化色，不进无障碍名称。
slots:
  - name: default
    description: 标题文字。
---

`ProseH1` 用标题衬线字渲染长文的主标题，字号 40px，字重 400。字号写死，窄栏不会因着窗口变宽而变大。字距收紧到 -0.02em，行高 1.1，两行的标题仍然读成一个整块。它没有上边距，因为标题就是页面的开头。`mark` 把 `#1` 挂在栏的起始侧外面，标题仍和正文对齐。
