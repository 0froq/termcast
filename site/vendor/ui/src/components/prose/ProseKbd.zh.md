---
title: ProseKbd
designStatus: reviewed
description: 等宽字体上的按键。
props: []
slots:
  - name: default
    description: 按键名字。
---

`ProseKbd` 渲染一颗键帽：弱化底色，`--ui-line-strong` 的边，底边再多 1px，所以键有一个正面。标签是等宽字，字号是周围文字的 0.75em。它表示读者要按的键，不是代码片段。一个键用一个组件，组合键用普通的加号连接。
