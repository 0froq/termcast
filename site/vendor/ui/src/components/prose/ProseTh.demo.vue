<script setup lang="ts">
import ProseTable from './ProseTable.vue'
import ProseTbody from './ProseTbody.vue'
import ProseTd from './ProseTd.vue'
import ProseTh from './ProseTh.vue'
import ProseThead from './ProseThead.vue'
import ProseTr from './ProseTr.vue'
</script>

<template>
  <ProseTable>
    <ProseThead>
      <ProseTr>
        <ProseTh>Face</ProseTh>
        <ProseTh>Where</ProseTh>
      </ProseTr>
    </ProseThead>
    <ProseTbody>
      <ProseTr>
        <ProseTd>Display</ProseTd>
        <ProseTd>Titles</ProseTd>
      </ProseTr>
    </ProseTbody>
  </ProseTable>
</template>
