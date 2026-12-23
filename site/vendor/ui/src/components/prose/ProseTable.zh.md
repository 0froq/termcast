---
title: ProseTable
designStatus: reviewed
description: 按控件字号排的长文表格。
props: []
slots:
  - name: default
    description: 表格的行组和行。
---

`ProseTable` 渲染填满所在栏的表格，用正文字体，字号 14px，行高 1.5。线由单元格画出，表格没有外框，读起来是一行行字。里面放 `ProseThead`、`ProseTbody`、`ProseTr` 和单元格。
