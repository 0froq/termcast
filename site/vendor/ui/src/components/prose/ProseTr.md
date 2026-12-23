---
title: ProseTr
designStatus: reviewed
description: One row of a prose table.
props: []
slots:
  - name: default
    description: The cells of the row.
---

ProseTr renders a table row with no chrome of its own, because the cells carry the rules and the padding. In a ProseThead it holds ProseTh cells, and in a ProseTbody it holds ProseTd cells. It adds nothing else.
