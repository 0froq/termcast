<script setup lang="ts">
import type { MenuItem } from '../../vue'
import { ContextMenuContent, ContextMenuPortal, ContextMenuRoot, ContextMenuTrigger } from 'reka-ui'
import { ref, useTemplateRef } from 'vue'
import Button from '../button/Button.vue'
import Checkbox from '../checkbox/Checkbox.vue'
import ContextMenuState from './ContextMenuState.vue'
import FloatingWindow from './FloatingWindow.vue'
import MenuItems from './MenuItems.vue'

const disabled = ref(false)
const state = useTemplateRef<{ close: () => void }>('state')
const items: MenuItem[] = [
  { value: 'rename', label: 'Rename' },
  { value: 'export', label: 'Export', children: [{ value: 'markdown', label: 'Markdown' }] },
  { value: 'archive', label: 'Archive', separatorBefore: true },
]
</script>

<template>
  <!-- The guard only works under a context menu root, so the demo shows the smallest assembly
       around it. Right-click the area, or long-press it on touch. -->
  <div class="demo-stack">
    <Checkbox
      v-model="disabled"
      label="Disable the menu"
    />
    <Button @click="state?.close()"> Close the menu </Button>
    <ContextMenuRoot>
      <ContextMenuState
        ref="state"
        v-slot="{ prepare }"
        :disabled="disabled"
      >
        <ContextMenuTrigger
          as="div"
          class="demo-target"
          @contextmenu.capture="prepare"
          @pointerdown.capture="prepare"
        >
          Right-click this area, or long-press it on touch.
        </ContextMenuTrigger>
        <ContextMenuPortal to="body">
          <ContextMenuContent
            as-child
            :collision-padding="12"
          >
            <FloatingWindow kind="list">
              <MenuItems
                kind="context"
                :items="items"
              />
            </FloatingWindow>
          </ContextMenuContent>
        </ContextMenuPortal>
      </ContextMenuState>
    </ContextMenuRoot>
  </div>
</template>

<style scoped>
.demo-stack {
  display: grid;
  justify-items: start;
  gap: 16px;
}

.demo-target {
  padding: 16px;
  border: 1px solid var(--ui-line);
  border-radius: var(--ui-radius);
  color: var(--ui-fg);
}
</style>
