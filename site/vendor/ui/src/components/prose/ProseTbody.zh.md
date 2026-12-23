---
title: ProseTbody
designStatus: reviewed
description: 长文表格的数据行组。
props: []
slots:
  - name: default
    description: 数据行。
---

`ProseTbody` 渲染 `<tbody>`，自己不画任何东西，线和间距由单元格负责。它把数据行归在 `ProseThead` 之下。`ProseTr` 行放在里面。
