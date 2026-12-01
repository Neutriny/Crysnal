<script setup lang="ts">
import {
  NForm,
  NFormItem,
  NInput,
  NInputNumber,
  NRadio,
  NRadioGroup,
  NSelect,
  NText,
} from 'naive-ui'
import type { SelectOption } from 'naive-ui'
import { computed, onMounted, ref } from 'vue'
import type { CreateInstanceForm, JvmPreset } from './types'

const formValue = defineModel<CreateInstanceForm>({ required: true })

// 两条错误文案由父级在「下一步」时传下来，面板只负责展示
const props = defineProps<{
  memoryError?: string | null
  argsError?: string | null
  warning?: string | null
}>()
const emit = defineEmits<{ touch: [] }>()

const unitOptions: SelectOption[] = [
  { label: 'GB', value: 'GB' },
  { label: 'MB', value: 'MB' },
]

// 输入框只做展示换算，内存始终以 MB 整数保存在 memory 里
const minUnit = ref<'GB' | 'MB'>('GB')
const maxUnit = ref<'GB' | 'MB'>('GB')

function toDisplay(mb: number, unit: 'GB' | 'MB') {
  return unit === 'GB' ? Math.round((mb / 1024) * 10) / 10 : mb
}

function toMb(value: number | null, unit: 'GB' | 'MB') {
  return Math.round((value ?? 0) * (unit === 'GB' ? 1024 : 1))
}

const maxValue = computed<number | null>({
  get: () => toDisplay(formValue.value.memory.maxMb, maxUnit.value),
  set: (value) => {
    formValue.value.memory.maxMb = toMb(value, maxUnit.value)
    emit('touch')
  },
})

const minValue = maxValue

// —— 按宿主机内存给建议值 ——
const totalMemMb = ref(0)

onMounted(async () => {
  try {
    const res = await fetch('/api/system/info')
    if (!res.ok) return
    const data = (await res.json()) as { totalMemMb?: number }
    totalMemMb.value = data.totalMemMb ?? 0
  } catch {
    // 拿不到宿主信息时只是不显示建议，不影响填写
  }
})

/** 建议 Xmx：不超过一半物理内存，收敛到 2–12 GB 并按 GB 对齐 */
const recommendedMb = computed(() => {
  if (!totalMemMb.value) return 0
  const half = totalMemMb.value / 2
  const clamped = Math.min(Math.max(half, 2048), 12288)
  return Math.round(clamped / 1024) * 1024
})

const memoryHint = computed(() => {
  if (!recommendedMb.value) return ''
  const totalGb = Math.round(totalMemMb.value / 1024)
})

const overHalf = computed(
  () => totalMemMb.value > 0 && formValue.value.memory.maxMb > totalMemMb.value / 2,
)

// —— JVM 预设 ——
const presetOptions: { label: string; value: JvmPreset }[] = [
  { label: '默认', value: 'default' },
  { label: "Aikar's flags（G1）", value: 'aikar' },
  { label: 'ZGC（≥ 12 GB 堆）', value: 'zgc' },
]

const presetHint = computed(() => {
  if (formValue.value.jvm.preset === 'aikar')
    return '社区调优参数组合，适合 12 GB 以内的堆；会追加 -XX:+UseG1GC 与一组 G1 参数。'
  if (formValue.value.jvm.preset === 'zgc')
    return '低停顿收集器，适合 12 GB 以上的大堆（需要 Java 17+）。'
  return '不追加额外参数，仅由面板生成 -Xms / -Xmx。'
})

// 堆够大但仍是默认/Aikar 时提醒一下，不阻止
const gcHint = computed(() =>
  formValue.value.memory.maxMb >= 12288 && formValue.value.jvm.preset !== 'zgc'
    ? '堆已达到 12 GB 以上，可考虑切换到 ZGC 以减少停顿。'
    : '',
)
</script>

<template>
  <n-form :model="formValue" label-placement="top">
    <n-form-item
      label="内存分配"
      required
      :validation-status="props.memoryError ? 'error' : undefined"
      :feedback="props.memoryError ?? undefined"
    >
      <div class="memory-row">
        <n-input-number
          v-model:value="minValue"
          :min="minUnit === 'GB' ? 0.5 : 256"
          :step="minUnit === 'GB' ? 0.5 : 512"
          :decimal-places="minUnit === 'GB' ? 1 : 0"
          placeholder="Xms"
          class="memory-input"
        />
        <n-select v-model:value="minUnit" :options="unitOptions" class="unit-select" />
        <span class="arrow">→</span>
        <n-input-number
          v-model:value="maxValue"
          :min="maxUnit === 'GB' ? 0.5 : 256"
          :step="maxUnit === 'GB' ? 0.5 : 512"
          :decimal-places="maxUnit === 'GB' ? 1 : 0"
          placeholder="Xmx"
          class="memory-input"
        />
        <n-select v-model:value="maxUnit" :options="unitOptions" class="unit-select" />
      </div>
      <div v-if="memoryHint" class="hint">
        {{ memoryHint }}
      </div>
      <p v-if="overHalf" class="hint hint-warn">
        最大内存已超过宿主机内存的一半，可能拖慢系统或触发 OOM killer。
      </p>
      <p v-if="gcHint" class="hint hint-warn">{{ gcHint }}</p>
    </n-form-item>

    <n-form-item label="JVM 参数预设">
      <div class="preset-block">
        <n-radio-group
          v-model:value="formValue.jvm.preset"
          @update:value="emit('touch')"
        >
          <n-radio v-for="option in presetOptions" :key="option.value" :value="option.value">
            {{ option.label }}
          </n-radio>
        </n-radio-group>
        <p class="hint">{{ presetHint }}</p>
      </div>
    </n-form-item>

    <n-form-item
      label="额外 JVM 参数（可选）"
      :validation-status="props.argsError ? 'error' : undefined"
      :feedback="props.argsError ?? undefined"
    >
      <div class="args-block">
        <n-input
          v-model:value="formValue.jvm.extraArgs"
          type="textarea"
          :autosize="{ minRows: 3, maxRows: 6 }"
          placeholder="例如：-XX:+ParallelRefProcEnabled -XX:MaxGCPauseMillis=200"
          class="args-input"
          @update:value="emit('touch')"
        />
        <p class="hint">
          参数说明与调优参考：
          <a
            href="https://www.mcmod.cn/post/6806.html"
            target="_blank"
            rel="noopener noreferrer"
          >
            https://www.mcmod.cn/post/6806.html
          </a>
        </p>
        <p v-if="props.warning" class="hint hint-warn">{{ props.warning }}</p>
        <p class="hint">
          <n-text depth="3">
            按空格分隔逐个传给 java；不要在这里写 -Xms / -Xmx，堆大小由上方输入框生成。
          </n-text>
        </p>
      </div>
    </n-form-item>
  </n-form>
</template>

<style scoped>
.memory-row {
  display: flex;
  align-items: center;
  gap: 8px;
  flex-wrap: wrap;
}

.memory-input {
  width: 130px;
}

.unit-select {
  width: 76px;
}

.arrow {
  color: #9ca3af;
}

.preset-block,
.args-block {
  display: flex;
  flex-direction: column;
  gap: 4px;
}

.args-input {
  width: 100%;
  max-width: 760px;
}

.hint {
  margin: 4px 0 0;
  color: #9ca3af;
  font-size: 12px;
  line-height: 1.5;
}

.hint-warn {
  color: #d97706;
}

a {
  color: #4f7cff;
  text-decoration: none;
}

a:hover {
  text-decoration: underline;
}
</style>
