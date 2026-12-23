---
title: ProseUl
designStatus: reviewed
description: 按长文节奏排的无序列表。
props: []
slots:
  - name: default
    description: 列表项。
---

`ProseUl` 渲染 `<ul>`，使用正文的块外边距，并在行首方向缩进 1.25em。第一项去掉上边距，最后一项去掉下边距。标记是浏览器给的点，没有顺序的列表就不编号。里面放 `ProseLi`。
