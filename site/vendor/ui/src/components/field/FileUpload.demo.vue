<script setup lang="ts">
import { ref, shallowRef } from 'vue'
import Button from '../button/Button.vue'
import FileUpload from './FileUpload.vue'

const files = shallowRef<File[]>([])
const resetKey = ref(0)
</script>

<template>
  <FileUpload
    label="Attachments"
    name="attachments"
    multiple
    choose-text="Choose files, or drop them here"
    hint="PDF, images, spreadsheets, ZIP up to 10 MB"
    clear-label="Remove every file"
    :reset-key="resetKey"
    @change="files = $event"
  />
  <p class="demo-readout">
    {{ files.length ? files.map(file => file.name).join(', ') : 'No files selected' }}
  </p>
  <Button @click="resetKey++"> Clear selection </Button>
</template>
