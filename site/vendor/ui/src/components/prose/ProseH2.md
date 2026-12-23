---
title: ProseH2
designStatus: reviewed
description: A section heading in the display face.
props:
  - name: mark
    type: boolean
    default: 'false'
    description: Hangs `#2` outside the column, on the start side. The heading stays aligned with the text. The mark is 11px in the meta face, muted, and not part of the accessible name.
slots:
  - name: default
    description: The heading text.
---

ProseH2 renders a section heading in the display face at 32px and 400 weight. The wide top margin opens the section as a break from the paragraph above. Main sections use it, and the level below uses ProseH3. `mark` hangs `#2` outside the column, on the start side, so the heading stays aligned with the text.
