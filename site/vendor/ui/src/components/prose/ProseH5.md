---
title: ProseH5
designStatus: reviewed
description: A small heading in the display face.
props:
  - name: mark
    type: boolean
    default: 'false'
    description: Hangs `#5` outside the column, on the start side. The heading stays aligned with the text. The mark is 11px in the meta face, muted, and not part of the accessible name.
slots:
  - name: default
    description: The heading text.
---

ProseH5 renders a heading in the display face at 20px and 400 weight, in the same ink as the other headings, on a 1.4 line height. ProseH6 is one step smaller and the same color. Both stay above the 16px body. `mark` hangs `#5` outside the column, on the start side, so the heading stays aligned with the text.
