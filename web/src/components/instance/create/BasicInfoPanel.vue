<script setup lang="ts">
import { NForm, NFormItem, NInput } from 'naive-ui'
import type { CreateInstanceForm } from './types'

const formValue = defineModel<CreateInstanceForm>({ required: true })

/** 名称错误提示，由父级统一校验后传入；null 表示尚未校验或已合法 */
const props = defineProps<{ nameError?: string | null }>()

/** 名称输入框被编辑或失焦，通知父级开始展示校验提示 */
const emit = defineEmits<{ touch: [] }>()
</script>

<template>
  <n-form :model="formValue" label-placement="top">
    <n-form-item
      label="实例名称"
      path="name"
      required
      :validation-status="props.nameError ? 'error' : undefined"
      :feedback="props.nameError ?? undefined"
    >
      <n-input
        v-model:value="formValue.name"
        placeholder="例如：我的生存服（可以填中文）"
        @input="emit('touch')"
        @blur="emit('touch')"
      />
    </n-form-item>
    <n-form-item label="实例路径" path="path">
      <n-input v-model:value="formValue.path" placeholder="留空使用默认路径" />
      <template #feedback>默认：CrysnalData\instances\&lt实例名&gt</template>
    </n-form-item>
  </n-form>
</template>
