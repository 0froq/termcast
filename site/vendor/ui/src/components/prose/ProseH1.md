---
title: ProseH1
designStatus: reviewed
description: The title of a long-form page in the display face.
props:
  - name: mark
    type: boolean
    default: 'false'
    description: Hangs `#1` outside the column, on the start side. The heading stays aligned with the text. The mark is 11px in the meta face, muted, and not part of the accessible name.
slots:
  - name: default
    description: The title text.
---

ProseH1 renders the title of a long-form page in the display face at 40px and 400 weight. The size is fixed, so a narrow column does not grow a larger title when the window does. Tracking is tight at -0.02em on a 1.1 line height, so a two-line title still reads as one block. It carries no top margin, because the title opens the page. `mark` hangs `#1` outside the column, on the start side, so the heading stays aligned with the text.
