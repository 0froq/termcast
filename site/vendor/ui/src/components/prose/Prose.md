---
title: Prose
designStatus: reviewed
description: Long-form reading context. It sets the reading scale, the ink, and the block rhythm for markdown content.
props: []
slots:
  - name: default
    description: The long-form content. The first and last blocks lose their outer margins.
---

Prose wraps long-form content. It sets the text face at 16px on a 1.7 line height in the foreground ink, and it owns the block rhythm, so the first block loses its top margin and the last one loses its bottom. Put the element components inside it, or map only the elements a page needs and leave the rest alone. The library adds no `ui` class here, so the consumer carries the token scope.

This section is a small part of the prose components. Headings, paragraphs, lists, quotes, code, tables, and a few inline marks are here. More will be added later.
