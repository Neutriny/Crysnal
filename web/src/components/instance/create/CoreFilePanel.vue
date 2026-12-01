<script setup lang="ts">
import { Upload, CloudDownload } from '@vicons/tabler'
import {
  NButton,
  NCheckbox,
  NForm,
  NFormItem,
  NIcon,
  NTabs,
  NTabPane,
} from 'naive-ui'
import { ref, computed } from 'vue'
import FileBrowserModal from '@/components/FileBrowserModal.vue'
import mslLogo from '@/assets/msl-logo.png'
import CoreSelectorModal from './CoreSelectorModal.vue'
import { coreName } from './coreCatalog'
import type { CreateInstanceForm } from './types'

const formValue = defineModel<CreateInstanceForm>({ required: true })

// 父级在「下一步」时传下错误文案，面板只负责展示
const props = defineProps<{ error?: string | null }>()
// 用户操作过才提示错误，避免一进步骤就冒红字
const emit = defineEmits<{ touch: [] }>()

// 本地文件由面板内置的文件浏览器选择（浏览器拿不到真实路径，也不弹原生对话框）
const browserVisible = ref(false)
// 在线下载：服务端核心选择库
const coreSelectorVisible = ref(false)

const coreLabel = computed(() => {
  const { coreType, mcVersion } = formValue.value.core
  return coreType ? `${coreName(coreType)} ${mcVersion}`.trim() : ''
})

// 下载源：官方源 / MSL 镜像源，选择结果随表单一并提交
const useMsl = computed({
  get: () => formValue.value.core.mirror === 'msl',
  set: (checked: boolean) => {
    formValue.value.core.mirror = checked ? 'msl' : 'official'
  },
})

function browseLocalFile() {
  browserVisible.value = true
}

function onFilePicked(path: string) {
  formValue.value.core.localPath = path
  emit('touch')
}

function selectCore() {
  coreSelectorVisible.value = true
}

function onCorePicked(payload: { coreType: string; mcVersion: string }) {
  formValue.value.core.coreType = payload.coreType
  formValue.value.core.mcVersion = payload.mcVersion
  emit('touch')
}
</script>

<template>
  <n-form :model="formValue" label-placement="top">
    <n-tabs v-model:value="formValue.core.source" type="segment" animated class="core-tabs">
      <n-tab-pane name="online" tab="在线下载">
        <n-form-item
          label="选择服务端核心"
          path="core.coreType"
          :validation-status="props.error ? 'error' : undefined"
          :feedback="props.error ?? undefined"
        >
          <div class="core-online">
            <n-button @click="selectCore">
              {{ coreLabel || '点击打开服务端核心选择库' }}
              <template #icon>
                <n-icon>
                  <CloudDownload/>
                </n-icon>
              </template>
            </n-button>

            <n-checkbox v-model:checked="useMsl" size="small">
              切换至 MSL 镜像源
            </n-checkbox>

            <!-- MSL 文档要求：在使用其服务的页面注明并提供 Logo 与官网地址 -->
            <p class="core-msl-credit">
              <a
                href="https://www.mslmc.cn/docs/msl/msl-mirrors/"
                target="_blank"
                rel="noopener noreferrer"
                class="core-msl-logo-link"
              >
                <img :src="mslLogo" alt="MSL 开服器" class="core-msl-logo" />
              </a>
              <span>
                本服务由<a
                  href="https://www.mslmc.cn/"
                  target="_blank"
                  rel="noopener noreferrer"
                > MSLTeam </a>提供
              </span>
            </p>
          </div>
        </n-form-item>
      </n-tab-pane>
      <n-tab-pane name="local" tab="选择本地文件">
        <n-form-item
          label="上传核心文件"
          path="core.localPath"
          :validation-status="props.error ? 'error' : undefined"
          :feedback="props.error ?? undefined"
        >
          <n-button @click="browseLocalFile">
            点击选择文件并上传（.jar）
            <template #icon>
              <n-icon>
                <Upload/>
              </n-icon>
            </template>
          </n-button>
        </n-form-item>
      </n-tab-pane>
    </n-tabs>
  </n-form>

  <FileBrowserModal
    v-model:show="browserVisible"
    title="选择服务端核心文件"
    :extensions="['jar']"
    @confirm="onFilePicked"
  />

  <CoreSelectorModal
    v-model:show="coreSelectorVisible"
    :core-type="formValue.core.coreType"
    :mc-version="formValue.core.mcVersion"
    @confirm="onCorePicked"
  />
</template>

<style scoped>
/* segment 模式默认撑满整行，这里限制轨道宽度让标签紧凑；pane 不受影响 */
.core-tabs :deep(.n-tabs-rail) {
  max-width: 320px;
}

/* 标签过长时省略，避免撑破轨道 */
.core-tabs :deep(.n-tabs-tab__label) {
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 核心选择按钮、MSL 开关与注明事项纵向排列 */
.core-online {
  display: flex;
  flex-direction: column;
  align-items: flex-start;
  gap: 10px;
}

.core-msl-credit {
  display: flex;
  align-items: center;
  gap: 6px;
  margin: 0;
  font-size: 12px;
  line-height: 1.4;
  opacity: 0.72;
}

.core-msl-logo-link {
  display: inline-flex;
}

.core-msl-logo {
  display: block;
  width: 18px;
  height: 18px;
  border-radius: 4px;
}

.core-msl-credit a {
  color: inherit;
  text-decoration: underline;
  text-underline-offset: 2px;
}
</style>
