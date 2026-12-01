<script setup lang="ts">
  import { NButton, NDescriptions, NDescriptionsItem, NText } from 'naive-ui'
  import { computed } from 'vue'
  import { coreName } from './coreCatalog'
  import type { CreateInstanceForm, JvmPreset } from './types'
  
  const formValue = defineModel<CreateInstanceForm>({ required: true })
  
  // 每节的「修改」按钮回到对应步骤，由父级切换 n-steps
  const emit = defineEmits<{ edit: [step: number] }>()
  
  const PRESET_LABELS: Record<JvmPreset, string> = {
    default: '默认（不追加参数）',
    aikar: "Aikar's flags（G1）",
    zgc: 'ZGC（≥ 12 GB 堆）',
  }
  
  /** 789 → "789 MB"，4096 → "4 GB"，1536 → "1.5 GB" */
  function formatMb(mb: number) {
    if (!mb) return '未设置'
    if (mb % 1024 === 0) return `${mb / 1024} GB`
    return mb < 1024 ? `${mb} MB` : `${(mb / 1024).toFixed(1)} GB`
  }
  
  const installPath = computed(
    () => formValue.value.path || `默认路径（%USERPROFILE%\\MC_Server\\${formValue.value.name}）`,
  )
  
  const coreLabel = computed(() => {
    const { core } = formValue.value
    if (core.source === 'local') return core.localPath || '未选择本地文件'
    if (!core.coreType) return '未选择'
    return `${coreName(core.coreType)} ${core.mcVersion}`.trim()
  })
  
  const coreSource = computed(() =>
    formValue.value.core.source === 'local'
      ? '本地文件（选择已有的服务端 jar）'
      : '在线下载（官方源）',
  )
  
  const javaLabel = computed(() => {
    const { java } = formValue.value
    // 在线下载的运行时固定来自 Eclipse Temurin 的国内镜像
    if (java.source === 'download')
      return `在线下载 Java ${java.version || '（未选择版本）'}（Temurin 国内镜像源）`
    if (java.source === 'detected') return java.detectedPath || '未选择已安装的 Java'
    return java.customPath || '未填写自定义路径'
  })
  
  const memoryLabel = computed(() => {
    const { minMb, maxMb } = formValue.value.memory
    return `${formatMb(minMb)} → ${formatMb(maxMb)}`
  })
  
  const presetLabel = computed(() => PRESET_LABELS[formValue.value.jvm.preset])
  
  const extraArgs = computed(() => formValue.value.jvm.extraArgs.trim())
  
  // 四张表统一：标签列固定宽度，其余内容列等宽铺满容器
  const tableLabelStyle = { width: '170px' }
  const tableContentStyle = { width: 'auto' }
</script>

<template>
  <div class="confirm">
    <section class="confirm-section">
      <header class="section-header">
        <h3 class="section-title">基本信息</h3>
        <n-button text type="primary" size="small" @click="emit('edit', 1)">修改</n-button>
      </header>
      <n-descriptions
        :column="1"
        bordered
        label-placement="left"
        size="small"
        :label-style="tableLabelStyle"
        :content-style="tableContentStyle"
      >
        <n-descriptions-item label="实例名称">{{ formValue.name }}</n-descriptions-item>
        <n-descriptions-item label="安装路径">{{ installPath }}</n-descriptions-item>
      </n-descriptions>
    </section>

    <section class="confirm-section">
      <header class="section-header">
        <h3 class="section-title">核心文件</h3>
        <n-button text type="primary" size="small" @click="emit('edit', 2)">修改</n-button>
      </header>
      <n-descriptions
        :column="1"
        bordered
        label-placement="left"
        size="small"
        :label-style="tableLabelStyle"
        :content-style="tableContentStyle"
      >
        <n-descriptions-item label="服务端核心">{{ coreLabel }}</n-descriptions-item>
        <n-descriptions-item label="核心来源">{{ coreSource }}</n-descriptions-item>
      </n-descriptions>
    </section>

    <section class="confirm-section">
      <header class="section-header">
        <h3 class="section-title">Java 环境</h3>
        <n-button text type="primary" size="small" @click="emit('edit', 3)">修改</n-button>
      </header>
      <n-descriptions
        :column="1"
        bordered
        label-placement="left"
        size="small"
        :label-style="tableLabelStyle"
        :content-style="tableContentStyle"
      >
        <n-descriptions-item label="Java 运行时">{{ javaLabel }}</n-descriptions-item>
      </n-descriptions>
    </section>

    <section class="confirm-section">
      <header class="section-header">
        <h3 class="section-title">资源配置</h3>
        <n-button text type="primary" size="small" @click="emit('edit', 4)">修改</n-button>
      </header>
      <n-descriptions
        :column="1"
        bordered
        label-placement="left"
        size="small"
        :label-style="tableLabelStyle"
        :content-style="tableContentStyle"
      >
        <n-descriptions-item label="内存（Xms → Xmx）">{{ memoryLabel }}</n-descriptions-item>
        <n-descriptions-item label="JVM 预设">{{ presetLabel }}</n-descriptions-item>
        <n-descriptions-item label="额外参数">
          <span v-if="extraArgs" class="args">{{ extraArgs }}</span>
          <n-text v-else depth="3">无</n-text>
        </n-descriptions-item>
      </n-descriptions>
    </section>

    <p class="hint">确认无误后点击「下一步」开始创建实例；任何一步都可以点「修改」返回调整。</p>
  </div>
</template>

<style scoped>
.confirm {
  display: flex;
  flex-direction: column;
  gap: 20px;
  width: 100%;
  max-width: 760px;
}

/* 四张表宽度一致：铺满容器，标签列定宽，内容列分摊剩余宽度 */
.confirm :deep(.n-descriptions-table) {
  width: 100%;
  table-layout: fixed;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 8px;
}

.section-title {
  margin: 0;
  font-size: 14px;
  font-weight: 600;
}

.args {
  font-family: ui-monospace, SFMono-Regular, Menlo, monospace;
  font-size: 12px;
  word-break: break-all;
  white-space: pre-wrap;
}

.hint {
  margin: 0;
  color: #9ca3af;
  font-size: 12px;
  line-height: 1.5;
}
</style>
