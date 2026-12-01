<script setup lang="ts">
import {
  NCard,
  NTag
} from 'naive-ui'
  import { computed } from 'vue'
  import { RouterLink } from 'vue-router'
  import { coreName } from '@/components/instance/create/coreCatalog'
  import { instanceStatusMeta } from '@/components/instance/instanceStatus'
  import type { InstanceRecord } from '@/api/instance'

  defineOptions({ name: 'InstanceCard' })

  const props = defineProps<{ instance: InstanceRecord }>()

  const meta = computed(() => instanceStatusMeta(props.instance.status))

  // 核心名；本地核心没有 core_type 时退回 jar 文件名
  const coreLabel = computed(() => {
    const inst = props.instance
    if (inst.core_type) return coreName(inst.core_type)
    return inst.jar_path.split(/[\\/]/).pop() || '本地核心'
  })

  // version 是 Minecraft 版本，本地核心可能为空
  const versionLabel = computed(() =>
    props.instance.version ? `Minecraft ${props.instance.version}` : 'Minecraft 版本未知',
  )

  // 点击整张卡片进入控制台；RouterLink 自带键盘与中键打开等浏览器行为
  const consoleRoute = computed(() => ({
    name: 'instance-console',
    params: { publicId: props.instance.public_id },
  }))
</script>

<template>
  <RouterLink class="card-link" :to="consoleRoute" :title="`打开 ${instance.name} 的控制台`">
    <n-card class="card" size="small" hoverable>
      <div class="head">
        <span class="name">{{ instance.name }}</span>
        <n-tag size="small" round :bordered="false" :type="meta.type">
          <span class="dot" :style="{ background: meta.color }" />
          {{ meta.label }}
        </n-tag>
      </div>
      <div class="core">{{ coreLabel }}</div>
      <div class="version">{{ versionLabel }}</div>
    </n-card>
  </RouterLink>
</template>

<style scoped>
  .card-link {
    display: block;
    color: inherit;
    text-decoration: none;
    border-radius: 4px;
  }

  .card-link:focus-visible {
    outline: 2px solid #2080f0;
    outline-offset: 2px;
  }

  .card {
    cursor: pointer;
    transition: transform 0.15s ease;
  }

  /* 悬停时轻微上浮，提示整张卡片可点击 */
  .card-link:hover .card {
    transform: translateY(-2px);
  }

  .head {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }

  .name {
    overflow: hidden;
    font-size: 16px;
    font-weight: 600;
    line-height: 22px;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .dot {
    display: inline-block;
    width: 6px;
    height: 6px;
    margin-right: 4px;
    border-radius: 50%;
    vertical-align: middle;
  }

  .core {
    margin-top: 8px;
    overflow: hidden;
    color: #333;
    font-size: 14px;
    white-space: nowrap;
    text-overflow: ellipsis;
  }

  .version {
    margin-top: 2px;
    color: #8c8c8c;
    font-size: 13px;
  }
</style>
