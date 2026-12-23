---
title: ProseTr
designStatus: reviewed
description: 长文表格里的一行。
props: []
slots:
  - name: default
    description: 这一行的单元格。
---

`ProseTr` 渲染 `<tr>`，自己不画任何东西，细线和内边距由单元格负责。在 `ProseThead` 里它放 `ProseTh`，在 `ProseTbody` 里它放 `ProseTd`。它不再加别的。
