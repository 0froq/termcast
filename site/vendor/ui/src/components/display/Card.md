---
title: Card
designStatus: reviewed
description: A panel with a strong edge, a large radius, and optional header and footer regions.
slots:
  - name: header
    description: Optional header content.
  - name: default
    description: Main card content.
  - name: footer
    description: Optional footer content.
---

Card is a `<div>` panel with header, body, and footer slots. It has no props or model. The root is not an `<article>` and does not decide the meaning or layout of a business card; the consumer supplies headings, actions, and content. The panel sits on the page: `--ui-bg`, a `--ui-line-strong` edge, `--ui-radius-lg`, and a 2px lip under the bottom edge. On hover the whole panel, including the lip, lifts 2px. The lip stays 2px. Reduced motion skips the lift. Header, body, and footer are not divided by rules.

## Usage

```vue
<script setup lang="ts">
import { Badge, Button, Card } from '@froq/ui'
import '@froq/ui/tokens.css'
</script>

<template>
  <div class="ui">
    <Card>
      <template #header>
        <Badge>Field notes</Badge>
      </template>
      <h2>Observations</h2>
      <p>Small observations, collected over time.</p>
      <template #footer>
        <Button type="button"> Read notes </Button>
      </template>
    </Card>
  </div>
</template>
```
