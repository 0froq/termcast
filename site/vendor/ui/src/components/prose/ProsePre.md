---
title: ProsePre
designStatus: reviewed
description: A source block on the mono face that scrolls sideways.
props:
  - name: code
    type: string
    description: Source to color. Without it, the slot renders as plain text.
  - name: language
    type: string
    description: Grammar for the source. Known grammars are bash, css, html, javascript, json, markdown, python, typescript, vue and xml, plus their usual aliases. An unknown grammar stays uncolored.
slots:
  - name: default
    description: The source, used only when `code` is absent. Plain text is enough.
---

ProsePre renders a preformatted block in the meta face at 13.5px on a 1.6 line height, inside a hairline frame on the page background. Long lines scroll sideways instead of wrapping, which keeps indentation intact. Pass `code` and `language` to color it with lig's paper palette. Without `code`, put the source in the slot as plain text, since ProseCode carries a frame of its own.
