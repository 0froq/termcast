---
title: ProsePre
designStatus: reviewed
description: 等宽字体的源码块，过长时横向滚动。
props:
  - name: code
    type: string
    description: 要着色的源码。不传时渲染插槽里的纯文本。
  - name: language
    type: string
    description: 源码的语法。认识 bash、css、html、javascript、json、markdown、python、typescript、vue、xml，以及它们常用的别名。不认识的语法保持原色。
slots:
  - name: default
    description: 源码，只在没有 `code` 时使用。纯文本即可。
---

`ProsePre` 用等宽字体渲染 `<pre>`，字号 13.5px，行高 1.6，外面一圈细线，底色是页面背景。过长的行横向滚动而不换行，缩进得以保留。传入 `code` 和 `language` 时，用 lig 的纸色色盘着色。不传 `code` 时，源码按纯文本放进插槽，`ProseCode` 自带边框，套进来会多一层。
