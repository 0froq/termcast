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
        <ProseTh>Scale</ProseTh>
        <ProseTh>Line height</ProseTh>
      </ProseTr>
    </ProseThead>
    <ProseTbody>
      <ProseTr>
        <ProseTd>Body</ProseTd>
        <ProseTd>1.7</ProseTd>
      </ProseTr>
      <ProseTr>
        <ProseTd>Table</ProseTd>
        <ProseTd>1.5</ProseTd>
      </ProseTr>
    </ProseTbody>
  </ProseTable>
</template>
