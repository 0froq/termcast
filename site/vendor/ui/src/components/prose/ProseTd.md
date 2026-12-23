---
title: ProseTd
designStatus: reviewed
description: A data cell in a prose table.
props: []
slots:
  - name: default
    description: The cell content.
---

ProseTd renders a data cell with a hairline under it, aligned to the top. The header has no rule above it, and the last row closes the table. The padding opens the cell toward the end of the line and stays at zero on the start, so every column lines up with the text edge above the table. Use it inside ProseTr.
