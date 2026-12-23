---
title: ProseH4
designStatus: reviewed
description: A minor heading in the display face.
props:
  - name: mark
    type: boolean
    default: 'false'
    description: Hangs `#4` outside the column, on the start side. The heading stays aligned with the text. The mark is 11px in the meta face, muted, and not part of the accessible name.
slots:
  - name: default
    description: The heading text.
---

ProseH4 renders a minor heading in the display face at 24px and 400 weight, well above the body. It labels a part of a section without opening a new one. Its top margin is smaller than ProseH3's. `mark` hangs `#4` outside the column, on the start side, so the heading stays aligned with the text.
