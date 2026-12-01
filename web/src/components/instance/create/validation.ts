// 创建实例向导的校验逻辑，父级步骤与各面板共用同一份规则

import type { CoreFile, JavaSelection, JvmConfig, MemoryConfig } from './types'

/** 校验服务端核心选择：合法返回 null，不合法返回提示文案 */
export function validateCore(core: CoreFile): string | null {
  if (core.source === 'local') return core.localPath.trim() ? null : '请选择本地核心文件（.jar）'
  return core.coreType ? null : '请从服务端核心选择库中选择核心'
}

/** 堆内存最小可用值（MB） */
export const MIN_HEAP_MB = 512

/** 校验堆内存：合法返回 null，不合法返回提示文案 */
export function validateMemory(memory: MemoryConfig): string | null {
  if (!memory.minMb || memory.minMb < MIN_HEAP_MB)
    return `初始内存（Xms）不能小于 ${MIN_HEAP_MB} MB`
  if (!memory.maxMb || memory.maxMb < MIN_HEAP_MB)
    return `最大内存（Xmx）不能小于 ${MIN_HEAP_MB} MB`
  if (memory.minMb > memory.maxMb) return '初始内存（Xms）不能大于最大内存（Xmx）'
  return null
}

/** 与预设互斥的 GC 开关 */
const GC_FLAG = /^-XX:[+-](UseG1GC|UseZGC|UseSerialGC|UseParallelGC)$/

/** 校验额外 JVM 参数：error 阻止下一步，warning 仅提示 */
export function validateJvmArgs(jvm: JvmConfig): { error: string | null; warning: string | null } {
  const tokens = jvm.extraArgs.split(/\s+/).filter(Boolean)
  if (tokens.some((token) => /^-Xm[sn]/.test(token))) {
    return { error: '额外参数里不要再写 -Xms / -Xmx，堆大小由上方输入框生成', warning: null }
  }

  const gcFlags = tokens.filter((token) => GC_FLAG.test(token))
  if (jvm.preset === 'aikar' && gcFlags.some((flag) => !flag.includes('G1GC'))) {
    return { error: null, warning: '已选 Aikar 预设（G1），额外参数中的 GC 选择可能覆盖预设' }
  }
  if (jvm.preset === 'zgc' && gcFlags.some((flag) => !flag.includes('ZGC'))) {
    return { error: null, warning: '已选 ZGC 预设，额外参数中的 G1 参数可能覆盖预设' }
  }
  return { error: null, warning: null }
}

/** 在线下载可选择的主版本号 */
export const JAVA_DOWNLOAD_VERSIONS = ['25', '21', '17', '11', '8'] as const

/** 校验 Java 来源选择：合法返回 null，不合法返回提示文案 */
export function validateJava(java: JavaSelection): string | null {
  if (java.source === 'download') return java.version ? null : '请选择要下载的 Java 版本'
  if (java.source === 'detected') return java.detectedPath ? null : '请选择电脑上已安装的 Java'
  return java.customPath.trim() ? null : '请输入 java.exe 的完整路径'
}

/** 实例名称会作为默认实例目录名，因此按 Windows 目录命名规则限制 */
const INVALID_CHARS = /[\\/:*?"<>|\u0000-\u001f]/ // oxlint-disable-line no-control-regex

/** Windows 设备保留名，不能用作目录名 */
const RESERVED_NAMES = /^(con|prn|aux|nul|com[1-9]|lpt[1-9])$/i

/** 实例名称最大长度 */
export const INSTANCE_NAME_MAX_LENGTH = 64

/** 校验实例名称：合法返回 null，不合法返回提示文案 */
export function validateInstanceName(name: string): string | null {
  const trimmed = name.trim()
  if (!trimmed) return '请输入实例名称'

  const invalidChars = [...trimmed].filter((ch) => INVALID_CHARS.test(ch))
  if (invalidChars.length > 0) {
    const readable = invalidChars.map((ch) => (ch.charCodeAt(0) < 0x20 ? '控制字符' : ch)).join(' ')
    return `实例名称不能包含以下字符：${readable}（禁用 \\ / : * ? " < > |）`
  }

  if (/[. ]$/.test(trimmed)) return '实例名称不能以空格或点结尾'
  if (RESERVED_NAMES.test(trimmed)) return '实例名称不能使用系统保留名称（如 CON、NUL、COM1）'
  if (trimmed.length > INSTANCE_NAME_MAX_LENGTH)
    return `实例名称不能超过 ${INSTANCE_NAME_MAX_LENGTH} 个字符`

  return null
}
