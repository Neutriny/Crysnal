<script setup lang="ts">
import { NAlert, NButton, NCard, NDescriptions, NDescriptionsItem, NSpin, NTag } from 'naive-ui'
import { computed, onMounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { listInstances } from '@/api/instance'
import type { InstanceRecord } from '@/api/instance'
import { coreName } from '@/components/instance/create/coreCatalog'
import { instanceStatusMeta } from '@/components/instance/instanceStatus'

const route = useRoute()
const router = useRouter()

// 路由参数来自实例卡片的跳转：/instance/console/<public_id>
const publicId = computed(() => String(route.params.publicId ?? ''))

// 目前没有 GET /api/instances/{id}，先从列表里找出当前实例
const instance = ref<InstanceRecord | null>(null)
const loading = ref(true)
const error = ref('')

async function load() {
  loading.value = true
  error.value = ''
  try {
    const items = await listInstances()
    instance.value = items.find((item) => item.public_id === publicId.value) ?? null
  } catch (err) {
    instance.value = null
    error.value = err instanceof Error ? err.message : '读取实例信息失败'
  } finally {
    loading.value = false
  }
}

onMounted(load)
// 同一路由不同实例之间跳转时重新拉取
watch(publicId, load)

const meta = computed(() => (instance.value ? instanceStatusMeta(instance.value.status) : null))

// 核心名；本地核心没有 core_type 时退回 jar 文件名
const coreLabel = computed(() => {
  const inst = instance.value
  if (!inst) return '—'
  if (inst.core_type) return coreName(inst.core_type)
  return inst.jar_path.split(/[\\/]/).pop() || '本地核心'
})

const versionLabel = computed(() => instance.value?.version || '未知')
const rconLabel = computed(() =>
  instance.value?.rcon_port ? String(instance.value.rcon_port) : '未启用',
)
const autoStartLabel = computed(() => (instance.value?.auto_start ? '是' : '否'))

const memoryLabel = computed(() => {
  const inst = instance.value
  if (!inst) return '—'
  const gb = (mb: number) => (mb % 1024 === 0 ? `${mb / 1024} GB` : `${mb} MB`)
  return `${gb(inst.memory_min_mb)} → ${gb(inst.memory_max_mb)}`
})

const updatedLabel = computed(() => {
  const value = instance.value?.updated_at
  if (!value) return '—'
  const date = new Date(value)
  return Number.isNaN(date.getTime()) ? value : date.toLocaleString('zh-CN', { hour12: false })
})
</script>

<template>
  <div class="console-page">
    <header class="head">
      <div class="head-main">
        <h2 class="title">{{ instance?.name ?? publicId }}</h2>
        <n-tag v-if="meta" size="small" round :bordered="false" :type="meta.type">
          <span class="dot" :style="{ background: meta.color }" />
          {{ meta.label }}
        </n-tag>
      </div>
    </header>

    <n-alert v-if="error" type="error" :title="error" closable @close="error = ''">
      <n-button size="small" @click="load">重试</n-button>
    </n-alert>

    <div class="body">
      <!-- 中间：控制台。目前只有占位，后续接 stdin 管道 -->
      <section class="console-panel">
        <div class="console-bar">
          <span class="bar-dots">
            <i />
            <i />
            <i />
          </span>
          <span class="bar-title">控制台</span>
          <span class="bar-hint">stdin 管道</span>
        </div>
        <div class="console-screen">
          <p class="line">$ 控制台尚未接入</p>
          <p class="line muted">后续通过 stdin 管道发送指令，并在这里回显服务端实时日志。</p>
          <p class="line muted">实例标识：{{ publicId }}</p>
        </div>
      </section>

      <!-- 右侧：竖排信息卡 -->
      <aside class="side">
        <n-card size="small" title="实例信息">
          <n-spin :show="loading">
            <n-descriptions :column="1" size="small" label-placement="left" :bordered="false">
              <n-descriptions-item label="核心">{{ coreLabel }}</n-descriptions-item>
              <n-descriptions-item label="Minecraft">{{ versionLabel }}</n-descriptions-item>
              <n-descriptions-item label="游戏端口">
                {{ instance?.game_port ?? '—' }}
              </n-descriptions-item>
              <n-descriptions-item label="RCON">{{ rconLabel }}</n-descriptions-item>
              <n-descriptions-item label="内存">{{ memoryLabel }}</n-descriptions-item>
            </n-descriptions>
          </n-spin>
        </n-card>

        <n-card size="small" title="运行状态">
          <n-spin :show="loading">
            <n-descriptions :column="1" size="small" label-placement="left" :bordered="false">
              <n-descriptions-item label="状态">
                <n-tag v-if="meta" size="small" round :bordered="false" :type="meta.type">
                  {{ meta.label }}
                </n-tag>
                <span v-else>—</span>
              </n-descriptions-item>
              <n-descriptions-item label="自动启动">{{ autoStartLabel }}</n-descriptions-item>
              <n-descriptions-item label="最近更新">{{ updatedLabel }}</n-descriptions-item>
              <n-descriptions-item label="实例目录">
                <span class="path">{{ instance?.instance_dir ?? '—' }}</span>
              </n-descriptions-item>
            </n-descriptions>
          </n-spin>
        </n-card>

        <n-card size="small" title="快捷操作">
          <div class="actions">
            <n-button size="small" disabled>启动</n-button>
            <n-button size="small" disabled>停止</n-button>
            <n-button size="small" disabled>重启</n-button>
          </div>
          <p class="actions-hint">实例启停接口尚未接入，按钮先占位。</p>
        </n-card>
      </aside>
    </div>
  </div>
</template>

<style scoped>
.console-page {
  display: flex;
  flex-direction: column;
  gap: 16px;
}

.head-main {
  display: flex;
  align-items: center;
  gap: 12px;
}

.title {
  margin: 0;
  font-size: 20px;
  font-weight: 600;
  line-height: 28px;
}

.dot {
  display: inline-block;
  width: 6px;
  height: 6px;
  margin-right: 4px;
  border-radius: 50%;
  vertical-align: middle;
}

.body {
  display: flex;
  align-items: stretch;
  gap: 16px;
  min-height: 0;
}

.console-panel {
  display: flex;
  flex: 1;
  flex-direction: column;
  min-width: 0;
  min-height: 480px;
  overflow: hidden;
  border-radius: 4px;
  background: #1e1e1e;
}

.console-bar {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  background: #2b2b2b;
  color: #bbb;
  font-size: 12px;
}

.bar-dots {
  display: inline-flex;
  gap: 6px;
}

.bar-dots i {
  width: 10px;
  height: 10px;
  border-radius: 50%;
  background: #555;
}

.bar-title {
  color: #ddd;
}

.bar-hint {
  margin-left: auto;
  color: #777;
}

.console-screen {
  flex: 1;
  overflow: auto;
  padding: 16px;
  color: #d4d4d4;
  font-family: 'Crysnal Mono', ui-monospace, SFMono-Regular, Consolas, 'Liberation Mono', monospace;
  font-size: 13px;
  line-height: 20px;
}

.line {
  margin: 0;
}

.muted {
  color: #8a8a8a;
}

.side {
  display: flex;
  flex: 0 0 300px;
  flex-direction: column;
  gap: 16px;
}

.path {
  word-break: break-all;
}

.actions {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.actions-hint {
  margin: 8px 0 0;
  color: #8c8c8c;
  font-size: 12px;
}

/* 窄屏时右侧卡片移到控制台下方 */
@media (max-width: 1100px) {
  .body {
    flex-direction: column;
  }

  .side {
    flex: none;
  }
}
</style>
