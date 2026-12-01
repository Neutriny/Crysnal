<script setup lang="ts">
  defineOptions({ name: 'InstanceListView' })

  import { NAlert, NButton, NEmpty, NGrid, NGridItem, NSpin } from 'naive-ui'
  import { onMounted, ref } from 'vue'
  import { useRouter } from 'vue-router'
  import { listInstances } from '@/api/instance'
  import type { InstanceRecord } from '@/api/instance'
  import InstanceCard from '@/components/instance/list/InstanceCard.vue'

  const router = useRouter()

  const items = ref<InstanceRecord[]>([])
  const loading = ref(true)
  const error = ref('')

  // 实例列表没有单独的 store：进页面拉一次，创建/删除后回到这里会重新挂载再拉
  async function load() {
    loading.value = true
    error.value = ''
    try {
      items.value = await listInstances()
    } catch (err) {
      error.value = err instanceof Error ? err.message : '读取实例列表失败'
    } finally {
      loading.value = false
    }
  }

  onMounted(load)
</script>

<template>
  <div class="list">
    <header class="head">
      <div>
        <h2 class="title">实例列表</h2>
        <p class="subtitle">共 {{ items.length }} 个实例</p>
      </div>
      <n-button type="primary" @click="router.push('/instance/create')">新建实例</n-button>
    </header>

    <n-alert v-if="error" type="error" :title="error" closable @close="error = ''">
      <n-button size="small" @click="load">重试</n-button>
    </n-alert>

    <n-spin :show="loading">
      <n-empty
        v-if="!loading && !error && items.length === 0"
        class="empty"
        description="还没有实例"
      >
        <template #extra>
          <n-button type="primary" @click="router.push('/instance/create')">
            创建第一个实例
          </n-button>
        </template>
      </n-empty>

      <n-grid v-else cols="1 s:2 m:3 l:4" responsive="screen" :x-gap="16" :y-gap="16">
        <n-grid-item v-for="item in items" :key="item.id">
          <InstanceCard :instance="item" />
        </n-grid-item>
      </n-grid>
    </n-spin>
  </div>
</template>

<style scoped>
  .list {
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .head {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  .title {
    margin: 0;
    font-size: 20px;
    font-weight: 600;
    line-height: 28px;
  }

  .subtitle {
    margin: 4px 0 0;
    color: #8c8c8c;
    font-size: 13px;
  }

  .empty {
    padding: 48px 0;
  }
</style>
