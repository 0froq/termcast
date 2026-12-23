---
title: ProseKbd
designStatus: reviewed
description: A keyboard key on the mono face.
props: []
slots:
  - name: default
    description: The key label.
---

ProseKbd renders a key cap: the faint face, a `--ui-line-strong` edge, and one more pixel of that edge under the bottom, so the cap has a front. The label is the meta face at 0.75em of the surrounding text. It names a key the reader presses, not a fragment of code. Use one component per key and join a chord with a plain plus sign.
