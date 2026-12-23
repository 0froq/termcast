---
title: ProseA
designStatus: reviewed
description: 下划线弱化、悬停时变深的行内链接。
props: []
slots:
  - name: default
    description: 链接文字。
---

`ProseA` 渲染 `<a>`，颜色继承正文，下划线画在弱化的线上，所以链接用页面的语气说话，不另起一种颜色。下划线离文字 3px，字形的下伸部不会被压到。`href`、`target`、`rel` 原样传到元素上。
