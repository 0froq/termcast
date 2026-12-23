---
title: ProseOl
designStatus: reviewed
description: 按长文节奏排的有序列表。
props: []
slots:
  - name: default
    description: 列表项。
---

`ProseOl` 渲染 `<ol>`，使用正文的块外边距，并在行首方向缩进 1.25em。第一项去掉上边距，最后一项去掉下边距。标记是浏览器给的数字，顺序来自列表本身。里面放 `ProseLi`。
