<script setup lang="ts">
import type { MenuItem } from '../../vue'
import {
  DropdownMenuContent,
  DropdownMenuPortal,
  DropdownMenuRoot,
  DropdownMenuTrigger,
} from 'reka-ui'
import { useTemplateRef } from 'vue'
import { usePortalTarget } from '../../vue'
import Button from '../button/Button.vue'
import FloatingWindow from './FloatingWindow.vue'
import MenuItems from './MenuItems.vue'

defineOptions({ inheritAttrs: false })
withDefaults(
  defineProps<{
    label: string
    items: MenuItem[]
    disabled?: boolean
    modal?: boolean
    dir?: 'ltr' | 'rtl'
    side?: 'top' | 'right' | 'bottom' | 'left'
    align?: 'start' | 'center' | 'end'
    sideOffset?: number
    portalTo?: string | HTMLElement
  }>(),
  { disabled: false, modal: true, side: 'bottom', align: 'start', sideOffset: 4 },
)
const emit = defineEmits<{ select: [item: MenuItem, event: Event] }>()
defineSlots<{
  trigger?: () => unknown
  item?: (scope: { item: MenuItem }) => unknown
}>()
const model = defineModel<boolean>({ default: false })
const scope = useTemplateRef<HTMLElement>('scope')
const target = usePortalTarget(scope)
</script>

<template>
  <div
    ref="scope"
    class="ui-overlay-scope"
  >
    <DropdownMenuRoot
      v-model:open="model"
      :modal="modal"
      :dir="dir"
    >
      <DropdownMenuTrigger
        as-child
        :disabled="disabled"
      >
        <slot name="trigger">
          <Button :disabled="disabled">{{ label }}</Button>
        </slot>
      </DropdownMenuTrigger>
      <DropdownMenuPortal
        :to="portalTo ?? target"
        :disabled="!portalTo && !target"
      >
        <DropdownMenuContent
          v-bind="$attrs"
          as-child
          :aria-label="label"
          :side="side"
          :align="align"
          :side-offset="sideOffset"
          :collision-padding="12"
        >
          <FloatingWindow
            kind="list"
            class="ui-menu-content"
          >
            <MenuItems
              :items="items"
              :portal-to="portalTo ?? target"
              @select="(item, event) => emit('select', item, event)"
            >
              <template #item="{ item }">
                <slot
                  name="item"
                  :item="item"
                >
                  {{ item.label }}
                </slot>
              </template>
            </MenuItems>
          </FloatingWindow>
        </DropdownMenuContent>
      </DropdownMenuPortal>
    </DropdownMenuRoot>
  </div>
</template>

<style scoped>
.ui-overlay-scope {
  display: contents;
}
</style>

<!-- The window teleports past the component scope, so anything that stacks above it is global. -->
<style>
/* A submenu opens above the window that spawned it. The window class is in the
   selector so this outranks the window's own z-index, whatever order the files load in. */
.ui-window.ui-menu-sub-content {
  z-index: 1002;
}
</style>
