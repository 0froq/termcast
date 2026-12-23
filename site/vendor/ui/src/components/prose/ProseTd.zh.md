---
title: ProseTd
designStatus: reviewed
description: 长文表格里的数据单元格。
props: []
slots:
  - name: default
    description: 单元格内容。
---

`ProseTd` 渲染 `<td>`，下方一条细线，顶端对齐。表头上方没有线，最后一行把表格收住。内边距只留在行尾方向，行首为零，所以各列与表格上方的文字左边缘对齐。放在 `ProseTr` 里用。
