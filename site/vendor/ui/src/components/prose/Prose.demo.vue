<script setup lang="ts">
import Prose from './Prose.vue'
import ProseH2 from './ProseH2.vue'
import ProseP from './ProseP.vue'
</script>

<template>
  <Prose style="max-width: 34rem">
    <ProseH2>The measure</ProseH2>
    <ProseP
      >Prose sets the reading scale. The blocks inside keep their own type and lose the outer
      margins.</ProseP
    >
  </Prose>
</template>
