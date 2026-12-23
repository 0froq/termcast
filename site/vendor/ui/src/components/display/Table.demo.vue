<script setup lang="ts">
import type { TableColumn } from '../../vue'
import Badge from './Badge.vue'
import Table from './Table.vue'

interface DocumentRow {
  id: string
  title: string
  status: string
}
const rows: DocumentRow[] = [
  { id: 'one', title: 'Tokens and typography', status: 'Published' },
  { id: 'two', title: 'Composition notes', status: 'Draft' },
]
const columns: TableColumn<DocumentRow>[] = [
  { key: 'title', label: 'Document' },
  { key: 'status', label: 'Status' },
]

interface FileRow {
  id: string
  name: string
  kind: string
  size: string
  updated: string
}

const files: FileRow[] = [
  { id: 'tokens', name: 'tokens.css', kind: 'CSS', size: '4 KB', updated: '12 Mar' },
  { id: 'table', name: 'Table.vue', kind: 'Vue', size: '3 KB', updated: '12 Mar' },
  { id: 'badge', name: 'Badge.vue', kind: 'Vue', size: '1 KB', updated: '11 Mar' },
  { id: 'card', name: 'Card.vue', kind: 'Vue', size: '2 KB', updated: '11 Mar' },
  { id: 'avatar', name: 'Avatar.vue', kind: 'Vue', size: '2 KB', updated: '10 Mar' },
  { id: 'paper', name: 'Paper.vue', kind: 'Vue', size: '5 KB', updated: '09 Mar' },
  { id: 'index', name: 'index.ts', kind: 'TS', size: '6 KB', updated: '09 Mar' },
  { id: 'readme', name: 'README.md', kind: 'MD', size: '8 KB', updated: '08 Mar' },
]

const fileColumns: TableColumn<FileRow>[] = [
  { key: 'name', label: 'Name' },
  { key: 'kind', label: 'Kind' },
  { key: 'size', label: 'Size', align: 'end' },
  { key: 'updated', label: 'Updated', align: 'end' },
]

interface BuildRow {
  id: string
  path: string
  kind: string
  bytes: string
  lines: string
  updated: string
  hash: string
  state: string
}

const builds: BuildRow[] = [
  {
    id: 'tokens',
    path: 'src/tokens.css',
    kind: 'CSS',
    bytes: '2840',
    lines: '96',
    updated: '2026-03-12 14:08',
    hash: 'a3f1c90e',
    state: 'tracked',
  },
  {
    id: 'table',
    path: 'src/components/navigation/Pagination.vue',
    kind: 'Vue',
    bytes: '3120',
    lines: '118',
    updated: '2026-03-12 14:08',
    hash: 'b81e44d2',
    state: 'tracked',
  },
  {
    id: 'badge',
    path: 'src/components/display/Badge.vue',
    kind: 'Vue',
    bytes: '980',
    lines: '32',
    updated: '2026-03-11 09:41',
    hash: 'c0aa17f3',
    state: 'tracked',
  },
  {
    id: 'card',
    path: 'src/components/display/Card.vue',
    kind: 'Vue',
    bytes: '1640',
    lines: '72',
    updated: '2026-03-11 09:41',
    hash: 'd55e02ab',
    state: 'tracked',
  },
  {
    id: 'avatar',
    path: 'src/components/display/Avatar.vue',
    kind: 'Vue',
    bytes: '2210',
    lines: '104',
    updated: '2026-03-10 18:22',
    hash: 'e19c77b0',
    state: 'tracked',
  },
  {
    id: 'paper',
    path: 'src/components/paper/Paper.vue',
    kind: 'Vue',
    bytes: '4680',
    lines: '156',
    updated: '2026-03-09 11:05',
    hash: 'f4b8d631',
    state: 'tracked',
  },
  {
    id: 'index',
    path: 'src/index.ts',
    kind: 'TS',
    bytes: '6120',
    lines: '188',
    updated: '2026-03-09 11:05',
    hash: '0c2a9e14',
    state: 'tracked',
  },
  {
    id: 'readme',
    path: 'README.md',
    kind: 'MD',
    bytes: '8040',
    lines: '210',
    updated: '2026-03-08 16:30',
    hash: '17de60c8',
    state: 'tracked',
  },
  {
    id: 'slide',
    path: 'src/core/slide.ts',
    kind: 'TS',
    bytes: '1460',
    lines: '54',
    updated: '2026-03-08 16:30',
    hash: '29ab3f07',
    state: 'tracked',
  },
  {
    id: 'rule',
    path: 'src/vue/useRuleMark.ts',
    kind: 'TS',
    bytes: '1880',
    lines: '67',
    updated: '2026-03-07 10:12',
    hash: '3e70c1d9',
    state: 'tracked',
  },
  {
    id: 'pagination',
    path: 'src/core/pagination.ts',
    kind: 'TS',
    bytes: '2540',
    lines: '89',
    updated: '2026-03-07 10:12',
    hash: '4f18aa62',
    state: 'tracked',
  },
  {
    id: 'highlight',
    path: 'src/vendor/highlight/core.js',
    kind: 'JS',
    bytes: '41200',
    lines: '1284',
    updated: '2026-03-06 08:55',
    hash: '5a91bd30',
    state: 'vendored',
  },
]

const buildColumns: TableColumn<BuildRow>[] = [
  { key: 'path', label: 'Path' },
  { key: 'kind', label: 'Kind' },
  { key: 'bytes', label: 'Bytes', align: 'end' },
  { key: 'lines', label: 'Lines', align: 'end' },
  { key: 'updated', label: 'Updated' },
  { key: 'hash', label: 'Hash' },
  { key: 'state', label: 'State' },
]
</script>

<template>
  <div class="demo-stack">
    <Table
      caption="Recent documents"
      :rows="rows"
      :columns="columns"
      :row-key="row => row.id"
    >
      <template #cell="{ column, value }">
        <Badge v-if="column.key === 'status'">
          {{ value }}
        </Badge>
        <template v-else>
          {{ value }}
        </template>
      </template>
      <template #empty> No documents yet. </template>
    </Table>
    <Table
      caption="Source files"
      :rows="files"
      :columns="fileColumns"
      :row-key="row => row.id"
    />
    <Table
      caption="Build index"
      :rows="builds"
      :columns="buildColumns"
      :row-key="row => row.id"
    >
      <template #cell="{ value }">
        <span class="demo-nowrap">{{ value }}</span>
      </template>
    </Table>
  </div>
</template>

<style scoped>
.demo-stack {
  display: flex;
  flex-direction: column;
  gap: 2em;
}

.demo-nowrap {
  white-space: nowrap;
}
</style>
