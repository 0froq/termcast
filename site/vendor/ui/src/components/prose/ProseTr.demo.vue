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
        <ProseTh>Level</ProseTh>
        <ProseTh>Size</ProseTh>
      </ProseTr>
    </ProseThead>
    <ProseTbody>
      <ProseTr>
        <ProseTd>H2</ProseTd>
        <ProseTd>24 to 32px</ProseTd>
      </ProseTr>
      <ProseTr>
        <ProseTd>H3</ProseTd>
        <ProseTd>18px</ProseTd>
      </ProseTr>
    </ProseTbody>
  </ProseTable>
</template>
