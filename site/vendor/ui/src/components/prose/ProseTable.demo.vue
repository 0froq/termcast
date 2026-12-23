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
        <ProseTh>Token</ProseTh>
        <ProseTh>Use</ProseTh>
      </ProseTr>
    </ProseThead>
    <ProseTbody>
      <ProseTr>
        <ProseTd>--ui-fg</ProseTd>
        <ProseTd>Body ink</ProseTd>
      </ProseTr>
      <ProseTr>
        <ProseTd>--ui-line</ProseTd>
        <ProseTd>Rules</ProseTd>
      </ProseTr>
    </ProseTbody>
  </ProseTable>
</template>
