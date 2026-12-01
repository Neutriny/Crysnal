<script setup lang="ts">
import { NAlert, NButton, NProgress } from 'naive-ui'
import { computed } from 'vue'

import type { DownloadProgress } from '@/api/instance'
import type { CreateInstanceForm } from './types'

defineModel<CreateInstanceForm>({ required: true })

const props = defineProps<{
  progress: DownloadProgress | null
  status: 'running' | 'success' | 'error'
  error: string | null
}>()

const emit = defineEmits<{ back: []; retry: [] }>()

const percentage = computed(() => {
  if (props.status === 'success') return 100
  return Math.min(100, Math.max(0, Math.round(props.progress?.percent ?? 0)))
})

// 下载太慢/卡住时黄色 warning，失败红色 error，完成绿色 success
const barStatus = computed<'default' | 'success' | 'error' | 'warning'>(() => {
  if (props.status === 'error') return 'error'
  if (props.status === 'success') return 'success'
  return props.progress?.slow ? 'warning' : 'default'
})

const processing = computed(() => props.status === 'running')

const title = computed(() => {
  if (props.status === 'success') return '实例创建完成'
  if (props.status === 'error') return '创建失败'
  return '正在下载并准备实例'
})

const phase = computed(() => {
  if (props.status === 'success') return '实例创建完成'
  if (props.status === 'error') return '创建失败'
  return props.progress?.phase || '准备实例'
})

function formatSpeed(bytes: number): string {
  const units = ['B', 'KB', 'MB', 'GB']
  let value = bytes
  let i = 0
  while (value >= 1024 && i < units.length - 1) {
    value /= 1024
    i++
  }
  return `${value.toFixed(i === 0 || value >= 10 ? 0 : 1)} ${units[i]}`
}

const detail = computed(() => {
  if (props.status === 'success') return '正在进入完成页…'
  if (props.status === 'error') return '请返回修改配置或直接重试。'
  const parts = [phase.value, `${percentage.value}%`]
  const speed = props.progress?.speed ?? 0
  if (speed > 0) parts.push(`${formatSpeed(speed)}/s`)
  if (props.progress?.slow) parts.push('速度较慢，请耐心等待')
  return parts.join(' · ')
})

const errorText = computed(
  () => props.error || props.progress?.error || '下载失败，请稍后重试。',
)
</script>

<template>
  <section class="creating">
    <n-progress
      type="line"
      :percentage="percentage"
      :status="barStatus"
      :processing="processing"
      :height="18"
      :border-radius="4"
      class="bar"
    />
    <h3 class="title">{{ title }}</h3>
    <p class="hint">{{ detail }}</p>

    <n-alert
      v-if="status === 'error'"
      class="alert"
      type="error"
      title="创建失败"
    >
      {{ errorText }}
    </n-alert>

    <ul v-if="status === 'running'" class="steps">
      <li>解析实例目录与配置</li>
      <li>下载服务端核心（在线核心时）</li>
      <li>下载并安装 Java（面板下载时）</li>
      <li>写入面板数据库（panel.sqlite）</li>
    </ul>

    <div v-if="status === 'error'" class="actions">
      <n-button @click="emit('back')">返回修改</n-button>
      <n-button type="primary" @click="emit('retry')">重试</n-button>
    </div>
  </section>
</template>

<style scoped>
.creating {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 12px;
  max-width: 560px;
  padding: 48px 0;
  margin: 0 auto;
  text-align: center;
}

.bar {
  width: 100%;
  margin-bottom: 4px;
}

.title {
  margin: 8px 0 0;
  font-size: 16px;
  font-weight: 600;
}

.hint {
  margin: 0;
  color: #6b7280;
  font-size: 13px;
  line-height: 1.7;
}

.alert {
  width: 100%;
  text-align: left;
}

.steps {
  margin: 8px 0 0;
  padding: 0;
  color: #9ca3af;
  font-size: 12px;
  line-height: 1.9;
  list-style: none;
}

.actions {
  display: flex;
  gap: 12px;
  margin-top: 8px;
}
</style>
