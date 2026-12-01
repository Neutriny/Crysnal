// 实例相关 API。创建向导提交时调用 createInstance，后端写入
// ./CrysnalData/Configs/panel.sqlite 的 servers 表。

import type { CreateInstanceForm } from '@/components/instance/create/types'

/** 实例状态，与 servers.status 的 CHECK 约束一致 */
export type InstanceStatus =
  | 'installing'
  | 'stopped'
  | 'starting'
  | 'running'
  | 'stopping'
  | 'crashed'
  | 'deleting'

/** 后端返回的实例记录，扁平字段与 servers 表列名一一对应 */
export interface InstanceRecord {
  /** 自增内部编号，从 1 开始 */
  id: number
  /** 对外公开的随机标识，默认目录名 */
  public_id: string
  name: string
  status: InstanceStatus
  /** 目前固定为 'java'；null 表示尚未确定 */
  edition: 'java' | null
  /** Minecraft 版本，例如 26.2 */
  version: string
  /** 相对实例目录的 jar 路径 */
  jar_path: string
  /** java 可执行文件绝对路径 */
  java_bin: string
  /** 额外 JVM 参数 */
  java_args: string
  game_port: number
  /** RCON 控制台端口；0 表示未启用（数据库里存 NULL），后续在实例设置里按需开启 */
  rcon_port: number
  /** 实例目录绝对路径 */
  instance_dir: string
  /** 0/1 在数据库里，API 用布尔值 */
  auto_start: boolean
  created_at: string
  updated_at: string
  deleted_at: string | null
  /** 核心类型（paper / vanilla…），本地核心可能为空 */
  core_type: string
  memory_min_mb: number
  memory_max_mb: number
}

/** 提交创建请求：name 必填，dir 留空时由后端用默认目录 */
export interface CreateInstancePayload {
  name: string
  dir: string
  core: CreateInstanceForm['core']
  java: CreateInstanceForm['java']
  memory: CreateInstanceForm['memory']
  jvm: CreateInstanceForm['jvm']
}

/** 后端错误统一返回 { error: string } */
async function readError(res: Response): Promise<string> {
  try {
    const data = (await res.json()) as { error?: string }
    if (data?.error) return data.error
  } catch {
    // 响应不是 JSON，落到下面的通用文案
  }
  return `请求失败 (${res.status})`
}

/** 创建期间的下载进度，后端按 X-Download-Id 记录 */
export interface DownloadProgress {
  /** 后端是否已登记该请求；刚发出请求时可能为 false */
  found: boolean
  /** 当前阶段，如「下载服务端核心」 */
  phase: string
  /** 0-100 */
  percent: number
  bytesDone: number
  bytesTotal: number
  /** 字节/秒 */
  speed: number
  /** 速度过慢或长时间无进展 */
  slow: boolean
  finished: boolean
  /** 失败原因（成功后为空） */
  error?: string
}

export async function createInstance(
  payload: CreateInstancePayload,
  downloadId?: string,
): Promise<InstanceRecord> {
  const headers: Record<string, string> = { 'Content-Type': 'application/json' }
  if (downloadId) headers['X-Download-Id'] = downloadId
  const res = await fetch('/api/instances', {
    method: 'POST',
    headers,
    body: JSON.stringify(payload),
  })
  if (!res.ok) throw new Error(await readError(res))
  return (await res.json()) as InstanceRecord
}

export async function fetchDownloadProgress(id: string): Promise<DownloadProgress> {
  const res = await fetch(`/api/downloads/progress?id=${encodeURIComponent(id)}`)
  if (!res.ok) throw new Error(await readError(res))
  return (await res.json()) as DownloadProgress
}

export async function listInstances(): Promise<InstanceRecord[]> {
  const res = await fetch('/api/instances')
  if (!res.ok) throw new Error(await readError(res))
  return (await res.json()) as InstanceRecord[]
}
