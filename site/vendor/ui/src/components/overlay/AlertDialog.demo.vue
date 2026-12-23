<script setup lang="ts">
import { ref } from 'vue'
import AlertDialog from './AlertDialog.vue'

const message = ref('No action taken')
const published = ref('Not published')
</script>

<template>
  <div>
    <AlertDialog
      title="Archive this draft?"
      description="The draft will be moved out of the active list."
      trigger-label="Archive draft"
      cancel-label="Keep draft"
      confirm-label="Archive"
      @confirm="message = 'Archive confirmed in this demo'"
    />
    <p aria-live="polite">
      {{ message }}
    </p>
    <AlertDialog
      title="Publish this draft?"
      description="This is not destructive, so the confirm stays plain."
      trigger-label="Publish draft"
      cancel-label="Not yet"
      confirm-label="Publish"
      tone="neutral"
      @confirm="published = 'Published in this demo'"
    />
    <p aria-live="polite">
      {{ published }}
    </p>
  </div>
</template>
