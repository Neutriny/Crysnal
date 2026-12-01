<script setup lang="ts">
  defineOptions({ name: 'InstanceCreateView' })
  import {
    NAlert,
    NButton,
    NCard,
    NLayout,
    NLayoutContent,
    NLayoutSider,
    NStep,
    NSteps,
  } from 'naive-ui'
  import { computed, onBeforeUnmount, ref } from 'vue'
  import { createInstance, fetchDownloadProgress } from '@/api/instance'
  import type { DownloadProgress, InstanceRecord } from '@/api/instance'
  import BasicInfoPanel from '@/components/instance/create/BasicInfoPanel.vue'
  import CoreFilePanel from '@/components/instance/create/CoreFilePanel.vue'
  import JavaEnvPanel from '@/components/instance/create/JavaEnvPanel.vue'
  import ResourcePanel from '@/components/instance/create/ResourcePanel.vue'
  import ConfirmPanel from '@/components/instance/create/ConfirmPanel.vue'
  import CreatingPanel from '@/components/instance/create/CreatingPanel.vue'
  import DonePanel from '@/components/instance/create/DonePanel.vue'
  import type { CreateInstanceForm } from '@/components/instance/create/types'
  import {
    validateCore,
    validateInstanceName,
    validateJvmArgs,
    validateMemory,
  } from '@/components/instance/create/validation'
  
  // 各步骤面板，与下方 n-step 一一对应
  // 第一步 BasicInfoPanel 带名称校验交互，在模板中单独渲染
  const panels = [
    BasicInfoPanel,
    CoreFilePanel,
    JavaEnvPanel,
    ResourcePanel,
    ConfirmPanel,
    CreatingPanel,
    DonePanel,
  ]
  const stepCount = panels.length
  
  const currentRef = ref<number | null>(1)
  const current = currentRef
  
  // 空表单，用于初始化与「再创建一个」重置
  function emptyForm(): CreateInstanceForm {
    return {
      name: '',
      path: '',
      core: {
        source: 'online',
        coreType: '',
        mcVersion: '',
        mirror: 'official',
        localPath: '',
      },
      java: {
        source: 'download',
        version: '',
        detectedPath: '',
        customPath: '',
      },
      memory: {
        minMb: 1024,
        maxMb: 4096,
      },
      jvm: {
        preset: 'default',
        extraArgs: '',
      },
    }
  }
  
  const formValue = ref<CreateInstanceForm>(emptyForm())
  // 名称校验与展示状态：首次输入、失焦或尝试下一步后才提示错误
  const nameError = computed(() => validateInstanceName(formValue.value.name))
  const nameTouched = ref(false)
  const shownNameError = computed(() => (nameTouched.value ? nameError.value : null))
  // 名称非法时，第一步圆圈改为 ERROR 的 ×
  const nameStepStatus = computed<'error' | undefined>(() =>
    nameTouched.value && nameError.value ? 'error' : undefined,
  )
  
  // Java 步骤由面板回传错误文案，用户操作或尝试下一步后才展示/标记 ×
  const javaError = ref<string | null>(null)
  const javaTouched = ref(false)
  const shownJavaError = computed(() => (javaTouched.value ? javaError.value : null))
  const javaStepStatus = computed<'error' | undefined>(() =>
    javaTouched.value && javaError.value ? 'error' : undefined,
  )
  
  // 核心文件：同样的策略，未选择核心时不允许下一步
  const coreError = computed(() => validateCore(formValue.value.core))
  const coreTouched = ref(false)
  const shownCoreError = computed(() => (coreTouched.value ? coreError.value : null))
  const coreStepStatus = computed<'error' | undefined>(() =>
    coreTouched.value && coreError.value ? 'error' : undefined,
  )
  
  // 资源配置：堆内存与额外 JVM 参数的校验，仅在用户操作过或尝试下一步后展示
  const memoryError = computed(() => validateMemory(formValue.value.memory))
  const jvmCheck = computed(() => validateJvmArgs(formValue.value.jvm))
  const resourceError = computed(() => memoryError.value ?? jvmCheck.value.error)
  const resourceTouched = ref(false)
  const shownMemoryError = computed(() => (resourceTouched.value ? memoryError.value : null))
  const shownArgsError = computed(() => (resourceTouched.value ? jvmCheck.value.error : null))
  const resourceWarning = computed(() => jvmCheck.value.warning)
  const resourceStepStatus = computed<'error' | undefined>(() =>
    resourceTouched.value && resourceError.value ? 'error' : undefined,
  )
  
  function next() {
    // 创建请求未结束前不允许翻页，避免跳过 6/7 步或重复提交
    if (submitting.value) return
    if (currentRef.value === null) {
      currentRef.value = 1
      return
    }
    if (currentRef.value >= stepCount) {
      currentRef.value = null
      return
    }
    if (currentRef.value === 1) {
      nameTouched.value = true
      // 名称为空或含非法字符时禁止进入下一步
      if (nameError.value) return
    }
    if (currentRef.value === 2) {
      // 未选择服务端核心时用 × 标记并不允许继续
      coreTouched.value = true
      if (coreError.value) return
    }
    if (currentRef.value === 3) {
      // Java 未选择合法来源时，同样用 × 标记并不允许继续
      javaTouched.value = true
      if (javaError.value) return
    }
    if (currentRef.value === 4) {
      // 内存配置不合法（或额外参数重复指定堆大小）时不进入下一步
      resourceTouched.value = true
      if (resourceError.value) return
    }
    if (currentRef.value === 5) {
      // 第五步即提交：写入后端数据库（panel.sqlite）
      if (resourceError.value) return
      void submit()
      return
    }
    if (currentRef.value === 6) return
    currentRef.value++
  }
  
  // 提交创建：POST /api/instances，成功后进入「完成」步骤
  const submitting = ref(false)
  const submitError = ref<string | null>(null)
  const createdInstance = ref<InstanceRecord | null>(null)
  
  // 下载进度：客户端生成 ID 随 POST 一起发出，后端按 ID 记录，前端轮询展示
  const progressId = ref('')
  const progress = ref<DownloadProgress | null>(null)
  const submitStatus = ref<'running' | 'success' | 'error'>('running')
  let pollTimer: ReturnType<typeof setInterval> | undefined
  
  function newProgressId(): string {
    if (typeof crypto !== 'undefined' && typeof crypto.randomUUID === 'function')
      return crypto.randomUUID()
    return `${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
  }
  
  function stopPolling() {
    if (pollTimer !== undefined) {
      clearInterval(pollTimer)
      pollTimer = undefined
    }
  }
  
  async function pollProgress() {
    const id = progressId.value
    if (!id) return
    try {
      const snapshot = await fetchDownloadProgress(id)
      // 期间可能已经重试并换了 ID，旧响应直接丢弃
      if (id === progressId.value && snapshot.found) progress.value = snapshot
    } catch {
      // 进度查询失败不打断创建本身，下一次轮询会再试
    }
  }
  
  function startPolling() {
    stopPolling()
    void pollProgress()
    pollTimer = setInterval(() => void pollProgress(), 400)
  }
  
  function delay(ms: number) {
    return new Promise((resolve) => setTimeout(resolve, ms))
  }
  
  function errorProgress(message: string, previous: DownloadProgress | null): DownloadProgress {
    return {
      found: true,
      phase: '创建失败',
      percent: previous?.percent ?? 0,
      bytesDone: previous?.bytesDone ?? 0,
      bytesTotal: previous?.bytesTotal ?? 0,
      speed: 0,
      slow: false,
      finished: true,
      error: message,
    }
  }
  
  async function submit() {
    if (submitting.value) return
    submitting.value = true
    submitError.value = null
    // 先切到「创建实例」步骤，再发请求：下载核心/Java 期间用户看到进度条
    currentRef.value = 6
    submitStatus.value = 'running'
    progress.value = null
    progressId.value = newProgressId()
    startPolling()
    try {
      createdInstance.value = await createInstance(
        {
          name: formValue.value.name.trim(),
          dir: formValue.value.path.trim(),
          core: { ...formValue.value.core },
          java: { ...formValue.value.java },
          memory: { ...formValue.value.memory },
          jvm: { ...formValue.value.jvm },
        },
        progressId.value,
      )
      stopPolling()
      await pollProgress()
      submitStatus.value = 'success'
      // 让用户看到 success 状态后再进入完成页
      await delay(900)
      currentRef.value = 7
    } catch (err) {
      stopPolling()
      submitError.value = err instanceof Error ? err.message : String(err)
      submitStatus.value = 'error'
      progress.value = errorProgress(submitError.value, progress.value)
      // 留在第 6 步展示 error 进度条，面板内可返回修改或重试
    } finally {
      submitting.value = false
    }
  }
  
  function backToConfirm() {
    stopPolling()
    currentRef.value = 5
  }
  
  function retryCreate() {
    void submit()
  }
  
  onBeforeUnmount(stopPolling)
  
  // 完成页「再创建一个」：清空表单回到第一步
  function restart() {
    formValue.value = emptyForm()
    nameTouched.value = false
    coreTouched.value = false
    javaTouched.value = false
    javaError.value = null
    resourceTouched.value = false
    submitError.value = null
    createdInstance.value = null
    stopPolling()
    progress.value = null
    progressId.value = ''
    submitStatus.value = 'running'
    currentRef.value = 1
  }
  
  // 第一步（及未开始时的提示页）没有上一步；提交后进入完成页也不再允许回退
  const canPrev = computed(
    () => current.value !== null && current.value > 1 && current.value !== 6 && current.value !== 7,
  )
  
  // 第五步「确认信息」是提交前的最后一屏，按钮文案改为「提交创建」
  const isSubmitStep = computed(() => current.value === 5)
  const isDoneStep = computed(() => current.value === 7)
  const nextLabel = computed(() => {
    if (submitting.value) return '创建中…'
    return isSubmitStep.value ? '提交创建' : '下一步'
  })
  
  function prev() {
    if (!canPrev.value || currentRef.value === null) return
    currentRef.value--
  }
</script>

<template>
  <n-card>
    <n-layout has-sider style="height: 100%">
      <n-layout-sider width="270" content-style="padding: 16px;">
        <n-steps vertical :current="current as number">
          <n-step title="基本信息" description="填写实例名称和路径" :status="nameStepStatus" />
          <n-step title="核心文件" description="指定核心文件及下载" :status="coreStepStatus" />
          <n-step title="Java 环境" description="配置 Java 运行时" :status="javaStepStatus" />
          <n-step title="资源配置" description="设置内存与 JVM 参数" :status="resourceStepStatus" />
          <n-step title="确认信息" description="核对并提交" />
          <n-step title="创建实例" description="提交并等待创建" />
          <n-step title="完成" description="查看创建结果" />
        </n-steps>
      </n-layout-sider>
      <n-layout-content content-style="padding: 24px; display: flex; flex-direction: column;">
        
        <div class="step-body">
          <!-- 每一步对应一个独立组件，current 为 null（未开始）时显示提示 -->
          <BasicInfoPanel
            v-if="current === 1"
            v-model="formValue"
            :name-error="shownNameError"
            @touch="nameTouched = true"
          />
          <CoreFilePanel
            v-else-if="current === 2"
            v-model="formValue"
            :error="shownCoreError"
            @touch="coreTouched = true"
          />
          <JavaEnvPanel
            v-else-if="current === 3"
            v-model="formValue"
            :error="shownJavaError"
            @error="javaError = $event"
          />
          <ResourcePanel
            v-else-if="current === 4"
            v-model="formValue"
            :memory-error="shownMemoryError"
            :args-error="shownArgsError"
            :warning="resourceWarning"
            @touch="resourceTouched = true"
          />
          <ConfirmPanel
            v-else-if="current === 5"
            v-model="formValue"
            @edit="currentRef = $event"
          />
          <CreatingPanel
            v-else-if="current === 6"
            v-model="formValue"
            :progress="progress"
            :status="submitStatus"
            :error="submitError"
            @back="backToConfirm"
            @retry="retryCreate"
          />
          <DonePanel
            v-else-if="current === 7"
            :instance="createdInstance"
            @restart="restart"
          />
          <n-alert
            v-if="submitError && current === 5"
            class="submit-error"
            type="error"
            title="创建失败"
            closable
            @close="submitError = null"
          >
            {{ submitError }}
          </n-alert>
        </div>
        <div class="step-actions">
          <n-button v-if="canPrev" class="btn-prev" @click="prev">上一步</n-button>
          <n-button
            v-if="!isDoneStep && current !== 6"
            type="primary"
            class="btn-next"
            :loading="submitting"
            :disabled="submitting"
            @click="next"
          >
            {{ nextLabel }}
          </n-button>
        </div>
      </n-layout-content>
    </n-layout>
  </n-card>

</template>

<style scoped>
.step-body {
  flex: 1;
  min-height: 0;
}

.step-actions {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
  padding-top: 16px;
}

/* 第一步没有“上一步”，让“下一步”靠右 */
.btn-next {
  margin-left: auto;
}

.submit-error {
  margin-top: 16px;
}
</style>
