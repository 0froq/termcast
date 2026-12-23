---
title: ProseBlockquote
designStatus: reviewed
description: 用一条细线和弱化颜色分出的引用段落。
props: []
slots:
  - name: default
    description: 被引用的内容。
---

`ProseBlockquote` 用标题衬线字渲染 `<blockquote>`，在行首方向画一条细线，文字用弱化颜色，所以引用读成另一段话，又不用加一个框。外边距与周围正文的块节奏一致。里面第一个块和最后一个块去掉外侧边距，引用里的段落不会在线下面再空一截。没有 props。
