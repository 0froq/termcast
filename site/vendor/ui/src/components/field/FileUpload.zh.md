---
title: FileUpload
designStatus: reviewed
description: 带标签的文件字段，一个框：空时是虚线目标，有文件后收成实线并列出结果。
props:
  - name: label
    type: string
    required: true
    description: 字段的可见文本标签。
  - name: chooseText
    type: string
    required: true
    description: 空框里显示的动作，例如「选择文件」。
  - name: hint
    type: string
    description: 空框里动作下方显示的说明，写这个字段接受什么。
  - name: clearLabel
    type: string
    required: true
    description: 移除已选文件的按钮的无障碍名称。
  - name: multiple
    type: boolean
    description: 允许选择多个文件，转发给原生 input。
  - name: resetKey
    type: string | number
    description: 清空键。值变化时清空原生输入，并触发包含空文件列表的 change。
events:
  - name: change
    payload: File[]
    description: 原生输入发生变化时触发，载荷是已选文件；清空操作触发空数组。
  - name: cancel
    payload: Event
    description: 转发到文件输入的原生 cancel 事件，不会被当作空文件列表的 change。
---

FileUpload 渲染一个带可见 `label` 的框。空时是虚线目标，里面是 `chooseText` 和可选的 `hint`；选了文件之后框收成实线，每项列出扩展名徽章、文件名和大小。两种状态之间是过渡的：退场的那一段收到零高度，进场的那一段展开，框不会直接跳变。徽章由扩展名决定（`PDF`、`IMG`、`SHEET`、`CODE` 等），短的不认识的扩展名直接显示，更长的读作 `FILE`。

它没有 `v-model`；监听组件的 `change` 事件即可获取 `File[]`。组件实例暴露 `clear()` 方法。修改 `resetKey` 或调用 `clear()` 会清空原生输入，并以 `[]` 触发 `change`。原生 input 以零不透明度覆盖整个框，所以点任意位置、拖放和键盘都作用在真正的控件上。

`accept`、`capture`、`name`、`required` 和 `disabled` 等原生文件输入属性会转发给 input；多选请用 `multiple` 属性。`class` 和 `style` 会应用到外层 label。输入类型固定为 `file`，不要传入 `value`。浏览器不允许 JavaScript 预填文件输入。`accept` 只是文件选择器的提示，不是文件校验。FileUpload 不会上传文件，也不会在应用状态中保存它们。调用方应自行保存已选文件，并在清空或重置表单时同步这些状态。原生 `cancel` 事件会透传，且与空数组的 `change` 事件不同。

组件没有插槽。样式只使用 UI 库 token，不依赖字体、路由或业务状态。在调用方引入 `tokens.css`，并将组件放在带有 `class="ui"` 的元素内。

## 用法

```vue
<script setup lang="ts">
import { FileUpload } from '@froq/ui'
import { ref } from 'vue'
import '@froq/ui/tokens.css'

const resetKey = ref(0)
const files = ref<File[]>([])

function handleCancel() {
  console.info('已取消文件选择')
}
</script>

<template>
  <div class="ui">
    <FileUpload
      label="附件"
      choose-text="选择文件，或拖进来"
      hint="图片、PDF、表格、ZIP，单个不超过 10 MB"
      clear-label="移除全部文件"
      accept="image/*"
      multiple
      :reset-key="resetKey"
      @change="files = $event"
      @cancel="handleCancel"
    />
    <button
      type="button"
      @click="resetKey++"
    >
      清空所选文件
    </button>
    <p>已选 {{ files.length }} 个文件</p>
  </div>
</template>
```
