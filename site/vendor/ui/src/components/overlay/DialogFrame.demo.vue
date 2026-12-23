<script setup lang="ts">
import { DialogRoot } from 'reka-ui'
import Button from '../button/Button.vue'
import DialogFrame from './DialogFrame.vue'
</script>

<template>
  <!-- The frame is the shell a modal renders into. The demo pins it into the page: in use it
       is fixed to the viewport, centred, and above everything else. -->
  <DialogRoot>
    <DialogFrame
      title="Document details"
      description="The shell Dialog and Drawer render into."
      close-label="Close"
      :style="{
        position: 'static',
        transform: 'none',
        width: '100%',
        maxHeight: 'none',
        zIndex: '0',
      }"
    >
      <p>Body content stays with the caller.</p>
      <template #footer>
        <Button>Done</Button>
      </template>
    </DialogFrame>
  </DialogRoot>
</template>
