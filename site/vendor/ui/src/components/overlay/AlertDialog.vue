<script setup lang="ts">
import {
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogOverlay,
  AlertDialogPortal,
  AlertDialogRoot,
  AlertDialogTrigger,
} from 'reka-ui'
import { useSlots, useTemplateRef } from 'vue'
import { usePortalTarget } from '../../vue'
import Button from '../button/Button.vue'
import DialogFrame from './DialogFrame.vue'

defineOptions({ inheritAttrs: false })
const props = withDefaults(
  defineProps<{
    title: string
    description: string
    cancelLabel: string
    confirmLabel: string
    triggerLabel?: string
    disabled?: boolean
    pending?: boolean
    confirmDisabled?: boolean
    portalTo?: string | HTMLElement
    /** Backdrop material. `blur` frosts the page behind the scrim; `dim` leaves it sharp. */
    backdrop?: 'blur' | 'dim'
    /** The confirm button. `danger` colours it for a destructive action; `neutral` leaves the plain button. */
    tone?: 'neutral' | 'danger'
  }>(),
  { disabled: false, pending: false, confirmDisabled: false, backdrop: 'blur', tone: 'danger' },
)
const emit = defineEmits<{ confirm: [event: MouseEvent] }>()
defineSlots<{
  trigger?: () => unknown
  default?: () => unknown
}>()
const model = defineModel<boolean>({ default: false })
const slots = useSlots()
const scope = useTemplateRef<HTMLElement>('scope')
const target = usePortalTarget(scope)
function confirm(event: MouseEvent) {
  if (props.pending || props.confirmDisabled) return
  emit('confirm', event)
  if (!event.defaultPrevented) model.value = false
}
</script>

<template>
  <div
    ref="scope"
    class="ui-overlay-scope"
  >
    <AlertDialogRoot v-model:open="model">
      <AlertDialogTrigger
        :as-child="Boolean(slots.trigger)"
        :disabled="disabled"
        class="ui-overlay-trigger"
      >
        <slot name="trigger">
          {{ triggerLabel ?? title }}
        </slot>
      </AlertDialogTrigger>
      <AlertDialogPortal
        :to="portalTo ?? target"
        :disabled="!portalTo && !target"
      >
        <AlertDialogOverlay
          class="ui ui-dialog-overlay"
          :class="`is-${backdrop}`"
        />
        <AlertDialogContent
          v-bind="$attrs"
          as-child
          :aria-busy="pending || undefined"
        >
          <!-- The shell is the same one Dialog and Drawer render. The alert only drops
               the corner close and puts its two actions in the footer. -->
          <DialogFrame
            class="ui-alert-dialog-content"
            :title="title"
            :description="description"
            :render-close="false"
          >
            <template
              v-if="slots.default"
              #default
            >
              <slot />
            </template>
            <template #footer>
              <AlertDialogCancel as-child>
                <Button>{{ cancelLabel }}</Button>
              </AlertDialogCancel>
              <Button
                class="ui-alert-dialog-confirm"
                :class="{ 'is-neutral': tone === 'neutral' }"
                :disabled="pending || confirmDisabled"
                @click="confirm"
              >
                {{ confirmLabel }}
              </Button>
            </template>
          </DialogFrame>
        </AlertDialogContent>
      </AlertDialogPortal>
    </AlertDialogRoot>
  </div>
</template>

<style scoped>
.ui-overlay-scope {
  display: contents;
}

/* Destructive by default: the confirm takes --ui-danger and keeps it on hover and
   active. Keyboard focus falls back to the plain button's fg so the ring stays visible.
   `neutral` leaves the button untouched. */
.ui-alert-dialog-confirm.ui-button:not(.is-neutral):not(:disabled) {
  border-color: var(--ui-danger);
  color: var(--ui-danger);
}

.ui-alert-dialog-confirm.ui-button:not(.is-neutral):hover:not(:disabled):not(:focus-visible):not(
    .is-success
  ):not(.is-error):not(.is-pending) {
  border-color: var(--ui-danger);
  color: var(--ui-danger);
}

.ui-alert-dialog-confirm.ui-button:not(.is-neutral):focus-visible:not(:disabled) {
  border-color: var(--ui-fg);
  color: var(--ui-fg);
}
</style>
