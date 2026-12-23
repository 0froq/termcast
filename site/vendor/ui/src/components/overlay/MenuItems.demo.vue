<script setup lang="ts">
import type { MenuItem } from '../../vue'
import { DropdownMenuContent, DropdownMenuRoot, DropdownMenuTrigger } from 'reka-ui'
import { ref } from 'vue'
import Button from '../button/Button.vue'
import FloatingWindow from './FloatingWindow.vue'
import MenuItems from './MenuItems.vue'

const open = ref(false)
const items: MenuItem[] = [
  { value: 'rename', label: 'Rename' },
  { value: 'export', label: 'Export', children: [{ value: 'markdown', label: 'Markdown' }] },
  { value: 'archive', label: 'Archive', separatorBefore: true },
  { value: 'delete', label: 'Delete', disabled: true },
]
</script>

<template>
  <!-- The rows are Reka menu items, so the demo gives them the menu root and the window that
       Menu assembles. Click the button to see them. -->
  <DropdownMenuRoot v-model:open="open">
    <DropdownMenuTrigger as-child>
      <Button>Open the menu</Button>
    </DropdownMenuTrigger>
    <DropdownMenuContent
      as-child
      :side-offset="4"
      :collision-padding="12"
    >
      <FloatingWindow kind="list">
        <MenuItems :items="items" />
      </FloatingWindow>
    </DropdownMenuContent>
  </DropdownMenuRoot>
</template>
