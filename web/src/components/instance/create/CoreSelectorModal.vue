<script setup lang="ts">
import { NAlert, NButton, NModal, NSpin, NTag } from 'naive-ui'
import { computed, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { fetchCoreVersions, type CoreVersionInfo } from '@/api/core'
import { VISIBLE_CATEGORIES, type CoreCategory, type CoreOption } from './coreCatalog'

const show = defineModel<boolean>('show', { required: true })

const props = withDefaults(
  defineProps<{
    /** 当前已选的核心类型与版本，用于回显 */
    coreType?: string
    mcVersion?: string
  }>(),
  { coreType: '', mcVersion: '' },
)

const emit = defineEmits<{ confirm: [payload: { coreType: string; mcVersion: string }] }>()

// 宽度跟随浏览器窗口（左右各留 EDGE_MARGIN），高度固定 800px
const EDGE_MARGIN = 100
const MIN_MODAL_WIDTH = 640
const MODAL_HEIGHT = 800

const viewportWidth = ref(window.innerWidth)

function syncViewport() {
  viewportWidth.value = window.innerWidth
}

onMounted(() => window.addEventListener('resize', syncViewport))
onBeforeUnmount(() => window.removeEventListener('resize', syncViewport))

const modalStyle = computed(() => ({
  width: `${Math.max(MIN_MODAL_WIDTH, viewportWidth.value - EDGE_MARGIN)}px`,
  height: `${MODAL_HEIGHT}px`,
}))

const activeCategoryKey = ref('')
const activeCoreType = ref('')
const activeVersion = ref('')

// 版本列表按核心类型缓存：同一核心来回切换不重复请求官方源。
const versionCache = ref<Record<string, CoreVersionInfo>>({})
const versionErrors = ref<Record<string, string>>({})
const loadingType = ref('')
// 回显时要选中的版本；版本列表异步到达后再据此落位
const preferredVersion = ref('')

const activeCategory = computed(() =>
  VISIBLE_CATEGORIES.find((category) => category.key === activeCategoryKey.value),
)
const cores = computed(() => activeCategory.value?.cores ?? [])
const activeCore = computed(() => cores.value.find((core) => core.type === activeCoreType.value))
const versionInfo = computed(() => versionCache.value[activeCoreType.value])
const versions = computed(() => versionInfo.value?.versions ?? [])
const downloadable = computed(() => versionInfo.value?.downloadable ?? true)
const versionsLoading = computed(() => loadingType.value === activeCoreType.value)
const versionError = computed(() => versionErrors.value[activeCoreType.value] ?? '')

const canConfirm = computed(
  () =>
    activeCoreType.value !== '' &&
    activeVersion.value !== '' &&
    downloadable.value &&
    !versionsLoading.value &&
    !versionError.value,
)

async function loadVersions(type: string) {
  if (!type || versionCache.value[type] || loadingType.value === type) return
  loadingType.value = type
  delete versionErrors.value[type]
  try {
    const info = await fetchCoreVersions(type)
    versionCache.value[type] = info
    if (activeCoreType.value !== type) return
    // 用户已选的版本仍可用就保留，否则回落到回显版本/第一个版本
    if (!info.versions.includes(activeVersion.value)) {
      activeVersion.value = info.versions.includes(preferredVersion.value)
        ? preferredVersion.value
        : (info.versions[0] ?? '')
    }
  } catch (err) {
    versionErrors.value[type] = err instanceof Error ? err.message : String(err)
  } finally {
    if (loadingType.value === type) loadingType.value = ''
  }
}

function retryVersions() {
  delete versionErrors.value[activeCoreType.value]
  void loadVersions(activeCoreType.value)
}

function selectCore(core: CoreOption | undefined, preferred = '') {
  activeCoreType.value = core?.type ?? ''
  preferredVersion.value = preferred
  const cached = core ? versionCache.value[core.type]?.versions : undefined
  activeVersion.value = cached?.includes(preferred) ? preferred : (cached?.[0] ?? '')
  void loadVersions(activeCoreType.value)
}

function selectVersion(version: string) {
  activeVersion.value = version
  preferredVersion.value = version
}

function selectCategory(category: CoreCategory) {
  activeCategoryKey.value = category.key
  selectCore(category.cores[0])
}

function confirm() {
  if (!canConfirm.value) return
  emit('confirm', { coreType: activeCoreType.value, mcVersion: activeVersion.value })
  show.value = false
}

watch(show, (visible) => {
  if (!visible) return
  const category =
    VISIBLE_CATEGORIES.find((item) => item.cores.some((core) => core.type === props.coreType)) ??
    VISIBLE_CATEGORIES[0]
  activeCategoryKey.value = category?.key ?? ''
  const core = category?.cores.find((item) => item.type === props.coreType) ?? category?.cores[0]
  selectCore(core, core?.type === props.coreType ? props.mcVersion : '')
})
</script>

<template>
  <n-modal
    v-model:show="show"
    preset="card"
    title="服务端核心选择库"
    class="core-selector"
    :bordered="false"
    :mask-closable="false"
    :style="modalStyle"
  >
    <div class="body">
      <div class="category-list">
        <button
          v-for="category in VISIBLE_CATEGORIES"
          :key="category.key"
          type="button"
          class="category-item"
          :class="{ active: category.key === activeCategoryKey }"
          @click="selectCategory(category)"
        >
          <div class="category-head">
            <span class="category-name">{{ category.name }}</span>
            <n-tag size="small" :bordered="false" round>{{ category.cores.length }}</n-tag>
          </div>
          <p class="category-desc">{{ category.desc }}</p>
        </button>
      </div>

      <div class="detail">
        <section class="panel">
          <div class="panel-title">
            选择服务端核心
            <span class="panel-sub">{{ activeCategory?.name ?? '—' }}</span>
          </div>
          <div class="core-list">
            <button
              v-for="core in cores"
              :key="core.type"
              type="button"
              class="core-item"
              :class="{ active: core.type === activeCoreType }"
              :title="core.desc"
              @click="selectCore(core)"
            >
              {{ core.name }}
            </button>
          </div>
        </section>

        <section class="panel versions">
          <div class="panel-title">
            可用版本
            <span class="panel-sub">{{ activeCore?.name ?? '—' }}</span>
          </div>

          <div v-if="versionsLoading" class="version-state">
            <n-spin size="small" />
            <span>正在从官方源获取版本列表…</span>
          </div>

          <n-alert v-else-if="versionError" type="error" :bordered="false">
            {{ versionError }}
            <n-button text type="primary" size="small" @click="retryVersions">重试</n-button>
          </n-alert>

          <template v-else>
            <n-alert v-if="!downloadable" type="warning" :bordered="false">
              Spigot 官网不提供成品服务端 jar，需要先用 BuildTools 构建；请构建后改用「选择本地文件」导入。
            </n-alert>
            <div v-if="versions.length" class="version-list">
              <n-button
                v-for="version in versions"
                :key="version"
                size="small"
                :type="version === activeVersion ? 'primary' : 'default'"
                :secondary="version !== activeVersion"
                :disabled="!downloadable"
                @click="selectVersion(version)"
              >
                {{ version }}
              </n-button>
            </div>
            <p v-else class="hint">该核心暂无可用版本。</p>
          </template>

          <p v-if="downloadable" class="hint">版本列表来自官方源，创建实例时由面板自动下载。</p>
        </section>
      </div>
    </div>

    <template #footer>
      <div class="footer">
        <span class="selection">
          {{ canConfirm ? `${activeCore?.name} ${activeVersion}` : '尚未选择核心' }}
        </span>
        <div class="actions">
          <n-button @click="show = false">取消</n-button>
          <n-button type="primary" :disabled="!canConfirm" @click="confirm">确定</n-button>
        </div>
      </div>
    </template>
  </n-modal>
</template>

<style scoped>
/* 高度固定 800：卡片撑满该高度，内容区自己滚动，不把弹窗撑开 */
.core-selector {
  display: flex;
  flex-direction: column;
}

.core-selector :deep(.n-card__content) {
  flex: 1 1 auto;
  min-height: 0;
  display: flex;
  flex-direction: column;
  overflow: hidden;
}

.body {
  flex: 1 1 auto;
  min-height: 0;
  display: grid;
  grid-template-columns: 260px minmax(0, 1fr);
  gap: 16px;
}

.category-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
  min-height: 0;
  overflow-y: auto;
}

.category-item {
  display: block;
  padding: 10px 12px;
  text-align: left;
  border: 1px solid #e5e7eb;
  border-radius: 8px;
  background: #fff;
  cursor: pointer;
  transition: border-color 0.15s, background-color 0.15s;
}

.category-item:hover {
  border-color: #93c5fd;
}

.category-item.active {
  border-color: #2563eb;
  background: #eff6ff;
}

.category-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.category-name {
  font-weight: 600;
}

.category-desc {
  margin: 4px 0 0;
  color: #6b7280;
  font-size: 12px;
  line-height: 1.5;
}

.detail {
  display: flex;
  flex-direction: column;
  gap: 12px;
  min-height: 0;
}

.panel {
  display: flex;
  flex-direction: column;
  gap: 10px;
  min-height: 0;
}

.panel + .panel {
  padding-top: 12px;
  border-top: 1px solid #f0f0f0;
}

.panel.versions {
  flex: 1 1 auto;
}

.panel-title {
  font-weight: 600;
}

.panel-sub {
  margin-left: 6px;
  color: #9ca3af;
  font-size: 12px;
  font-weight: 400;
}

.core-list {
  display: flex;
  flex-wrap: wrap;
  gap: 8px;
}

.core-item {
  padding: 6px 14px;
  color: #374151;
  border: 1px solid #e5e7eb;
  border-radius: 999px;
  background: #fff;
  cursor: pointer;
  transition: border-color 0.15s, color 0.15s, background-color 0.15s;
}

.core-item:hover {
  border-color: #93c5fd;
}

.core-item.active {
  color: #1d4ed8;
  border-color: #2563eb;
  background: #eff6ff;
}

.version-state {
  display: flex;
  align-items: center;
  gap: 8px;
  color: #6b7280;
  font-size: 13px;
}

.version-list {
  display: flex;
  flex: 1 1 auto;
  flex-wrap: wrap;
  align-content: flex-start;
  gap: 8px;
  min-height: 0;
  overflow-y: auto;
}

.hint {
  margin: 0;
  color: #9ca3af;
  font-size: 12px;
  line-height: 1.5;
}

.footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
}

.selection {
  color: #6b7280;
  font-size: 13px;
}

.actions {
  display: flex;
  gap: 8px;
}
</style>
