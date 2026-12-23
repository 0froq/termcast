---
title: ProseTh
designStatus: reviewed
description: 等宽大写字母的列标题。
props: []
slots:
  - name: default
    description: 列标题文字。
---

`ProseTh` 在等宽字体上渲染表头单元格，字号 11px，转成大写并加宽字距，颜色弱化。它与 `ProseTd` 共用内边距和细线，所以表头行和下面的行在同一个网格上。放在 `ProseThead` 里的 `ProseTr` 中。
