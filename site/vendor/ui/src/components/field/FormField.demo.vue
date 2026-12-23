<script setup lang="ts">
import { computed, reactive, ref } from 'vue'
import Checkbox from '../checkbox/Checkbox.vue'
import FormField from './FormField.vue'

const channels = reactive({ email: true, sms: false, push: false })
const touched = ref(false)
const error = computed(() =>
  touched.value && !Object.values(channels).some(Boolean)
    ? 'Pick at least one channel.'
    : undefined,
)
function markTouched(): void {
  touched.value = true
}
</script>

<template>
  <!-- FormField is a place for the label, the description and the error. The control
       inside owns its own look, which is why this demo wraps a group of checkboxes
       rather than another text field. -->
  <FormField
    label="Notify me about"
    description="One message per release, no more."
    :error="error"
  >
    <div
      class="demo-channels"
      @change="markTouched"
    >
      <Checkbox
        v-model="channels.email"
        label="Email"
      />
      <Checkbox
        v-model="channels.sms"
        label="SMS"
      />
      <Checkbox
        v-model="channels.push"
        label="Push"
      />
    </div>
  </FormField>
</template>

<style scoped>
.demo-channels {
  display: flex;
  flex-wrap: wrap;
  gap: 16px;
}
</style>
