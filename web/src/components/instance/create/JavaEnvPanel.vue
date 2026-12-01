<script setup lang="ts">
import {
  NAlert,
  NButton,
  NForm,
  NFormItem,
  NInput,
  NSelect,
  NTabPane,
  NTabs,
  NText,
} from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { computed, ref, watch, watchEffect } from 'vue'
import type { CreateInstanceForm } from './types'
import { JAVA_DOWNLOAD_VERSIONS, validateJava } from './validation'

const formValue = defineModel<CreateInstanceForm>({ required: true })

// 父级在「下一步」时传下错误文案，面板只负责展示
const props = defineProps<{ error?: string | null }>()
// error = 当前校验结果（内部规则 + 后端检测），父级据此拦截并决定何时展示
const emit = defineEmits<{ error: [error: string | null] }>()

// 与后端 internal/java.Info 对应
interface JavaInfo {
  version: string
  vendor: string
  path: string
}

const versionOptions: SelectOption[] = JAVA_DOWNLOAD_VERSIONS.map((version) => ({
  label: `Java ${version}`,
  value: version,
}))

// —— 选择电脑上的 Java：扫描 JAVA_HOME 与 PATH ——
const detected = ref<JavaInfo[]>([])
const detecting = ref(false)
const detectError = ref('')

const detectedOptions = computed<SelectOption[]>(() =>
  detected.value.map((info) => ({
    label: `Java ${info.version} (${info.vendor} | ${info.path})`,
    value: info.path,
  })),
)

async function loadDetected() {
  detecting.value = true
  detectError.value = ''
  try {
    const res = await fetch('/api/java/list')
    const data = (await res.json().catch(() => null)) as { items?: JavaInfo[]; error?: string } | null
    if (!res.ok || !data) {
      detectError.value = data?.error ?? `扫描失败（HTTP ${res.status}）`
      return
    }
    detected.value = data.items ?? []
    // 已选路径不在新结果里时清空，避免留下不可用的值
    if (
      formValue.value.java.detectedPath &&
      !detected.value.some((info) => info.path === formValue.value.java.detectedPath)
    ) {
      formValue.value.java.detectedPath = ''
    }
  } catch {
    detectError.value = '无法连接面板后端'
  } finally {
    detecting.value = false
  }
}

// 只有切到该页签时才扫描，避免每次进入步骤都跑一遍 java -version
watch(
  () => formValue.value.java.source,
  (source) => {
    if (source === 'detected' && detected.value.length === 0 && !detecting.value) void loadDetected()
  },
)

// —— 自定义路径：交给后端确认文件存在且是 java 可执行文件 ——
interface CustomCheck {
  path: string
  error: string
  info?: JavaInfo
}

const customCheck = ref<CustomCheck | null>(null)
const customChecking = ref(false)

async function checkCustomPath() {
  const path = formValue.value.java.customPath.trim()
  if (!path) {
    customCheck.value = null
    return
  }

  customChecking.value = true
  try {
    const res = await fetch('/api/java/validate', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ path }),
    })
    const data = (await res.json().catch(() => null)) as (JavaInfo & { error?: string }) | null
    if (!res.ok || !data) {
      customCheck.value = { path, error: data?.error ?? `检测失败（HTTP ${res.status}）` }
      return
    }
    customCheck.value = { path, error: '', info: data }
  } catch {
    customCheck.value = { path, error: '无法连接面板后端' }
  } finally {
    customChecking.value = false
  }
}

const customResult = computed(() => {
  const check = customCheck.value
  if (!check || check.path !== formValue.value.java.customPath.trim()) return null
  return check
})

// 必选校验：本地规则 + 自定义路径的后端检测结果
const validationError = computed(
  () =>
    validateJava(formValue.value.java) ??
    (formValue.value.java.source === 'custom' ? customResult.value?.error || null : null),
)

watchEffect(() => emit('error', validationError.value))
</script>

<template>
  <n-form :model="formValue" label-placement="top">
    <n-form-item
      label="Java 来源"
      required
      :validation-status="props.error ? 'error' : undefined"
      :feedback="props.error ?? undefined"
    >
      <n-tabs v-model:value="formValue.java.source" type="segment" animated class="java-tabs">
        <n-tab-pane name="download" tab="在线下载">
          <n-select
            v-model:value="formValue.java.version"
            :options="versionOptions"
            placeholder="选择要下载的 Java 版本"
          />
          <p class="hint">
            依次尝试兰州大学、清华 TUNA 镜像下载 Eclipse Temurin®，解压到
            CrysnalData\JDK\&lt版本&gt\bin\java.exe，多个实例共用同一份。首次下载约 200 MB。
          </p>
        </n-tab-pane>

        <n-tab-pane name="detected" tab="选择电脑上的 Java">
          <div class="row">
            <n-select
              v-model:value="formValue.java.detectedPath"
              class="grow"
              :options="detectedOptions"
              :loading="detecting"
              filterable
              placeholder="从 JAVA_HOME / PATH 扫描到的 Java"
            />
            <n-button :loading="detecting" @click="loadDetected">重新扫描</n-button>
          </div>
          <n-alert v-if="detectError" type="error" :bordered="false" class="row">
            {{ detectError }}
          </n-alert>
          <p v-else-if="!detecting && detected.length === 0" class="hint">
            未在 JAVA_HOME / PATH 中找到 Java，可改用「自定义路径」。
          </p>
        </n-tab-pane>

        <n-tab-pane name="custom" tab="自定义路径">
          <div class="row">
            <n-input
              v-model:value="formValue.java.customPath"
              class="grow"
              clearable
              placeholder="例如 C:\Program Files\Java\jdk-21\bin\java.exe"
              @blur="checkCustomPath"
              @keyup.enter="checkCustomPath"
            />
            <n-button :loading="customChecking" @click="checkCustomPath">检测</n-button>
          </div>
          <p v-if="customResult?.info" class="hint">
            <n-text type="success">
              检测通过：Java {{ customResult.info.version }}（{{ customResult.info.vendor }}）
            </n-text>
          </p>
          <p v-else class="hint">需指向存在的 java.exe，保存前会再次校验。</p>
        </n-tab-pane>
      </n-tabs>
    </n-form-item>
  </n-form>
</template>

<style scoped>
.java-tabs :deep(.n-tabs-rail) {
  max-width: 420px;
}

.row {
  display: flex;
  align-items: center;
  gap: 8px;
  margin-top: 8px;
}

.grow {
  flex: 1;
  min-width: 0;
}

.hint {
  margin: 8px 0 0;
  color: #9ca3af;
  font-size: 12px;
  line-height: 1.5;
}
</style>
