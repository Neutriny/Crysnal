<script setup lang="ts">
import { NButton, NDescriptions, NDescriptionsItem, NResult } from 'naive-ui'
import { computed } from 'vue'
import { useRouter } from 'vue-router'
import { coreName } from './coreCatalog'
import type { InstanceRecord } from '@/api/instance'

const props = defineProps<{ instance?: InstanceRecord | null }>()
const emit = defineEmits<{ restart: [] }>()

const router = useRouter()

// 核心标签：已知类型时显示「Paper 1.21.4」，否则退回 jar 文件名
const coreLabel = computed(() => {
  const inst = props.instance
  if (!inst) return ''
  if (inst.core_type) return `${coreName(inst.core_type)} ${inst.version}`.trim()
  return inst.jar_path.split(/[\\/]/).pop() || inst.jar_path
})

const memoryLabel = computed(() => {
  const inst = props.instance
  if (!inst) return ''
  const gb = (mb: number) => (mb % 1024 === 0 ? `${mb / 1024} GB` : `${mb} MB`)
  return `${gb(inst.memory_min_mb)} → ${gb(inst.memory_max_mb)}`
})
</script>

<template>
  <div v-if="props.instance" class="done">
    <n-result status="success" title="实例创建完成" :description="props.instance.name">
      <template #footer>
        <div class="actions">
          <n-button @click="emit('restart')">再创建一个</n-button>
          <n-button type="primary" @click="router.push('/instance')">返回实例列表</n-button>
        </div>
      </template>
    </n-result>

    <n-descriptions :column="1" bordered label-placement="left" size="small" class="details">
      <n-descriptions-item label="实例名称">{{ props.instance.name }}</n-descriptions-item>
      <n-descriptions-item label="安装目录">{{ props.instance.instance_dir }}</n-descriptions-item>
      <n-descriptions-item label="服务端核心">{{ coreLabel }}</n-descriptions-item>
      <n-descriptions-item label="核心 Jar（相对实例目录）">{{ props.instance.jar_path }}</n-descriptions-item>
      <n-descriptions-item label="Java 运行时">{{ props.instance.java_bin }}</n-descriptions-item>
      <n-descriptions-item label="内存（Xms → Xmx）">{{ memoryLabel }}</n-descriptions-item>
    </n-descriptions>
  </div>
  <div v-else class="done">
    <n-result status="info" title="尚未创建实例" description="请回到上一步提交创建。" />
  </div>
</template>

<style scoped>
.done {
  display: flex;
  flex-direction: column;
  gap: 16px;
  max-width: 760px;
}

.details :deep(.n-descriptions-table) {
  width: 100%;
  table-layout: fixed;
}

.details :deep(.n-descriptions-table-content) {
  word-break: break-all;
}
</style>
