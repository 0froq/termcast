---
title: ProseH3
designStatus: reviewed
description: A subsection heading in the display face.
props:
  - name: mark
    type: boolean
    default: 'false'
    description: Hangs `#3` outside the column, on the start side. The heading stays aligned with the text. The mark is 11px in the meta face, muted, and not part of the accessible name.
slots:
  - name: default
    description: The heading text.
---

ProseH3 renders a subsection heading in the display face at 28px and 400 weight, the only weight that face has. Every heading uses it, so the ladder changes size and not family. Its top margin is smaller than the section heading's. `mark` hangs `#3` outside the column, on the start side, so the heading stays aligned with the text.
