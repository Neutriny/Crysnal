// 实例状态的展示元信息，供列表卡片与控制台页共用。
import type { InstanceStatus } from '@/api/instance'

export type InstanceStatusTagType = 'default' | 'success' | 'warning' | 'error' | 'info'

export interface InstanceStatusMeta {
  /** 状态文案 */
  label: string
  /** naive-ui 标签类型 */
  type: InstanceStatusTagType
  /** 状态点颜色 */
  color: string
}

/** 与 servers.status 的 CHECK 约束一一对应 */
export const INSTANCE_STATUS_META = {
  installing: { label: '安装中', type: 'info', color: '#2080f0' },
  stopped: { label: '已停止', type: 'default', color: '#8c8c8c' },
  starting: { label: '启动中', type: 'warning', color: '#f0a020' },
  running: { label: '运行中', type: 'success', color: '#18a058' },
  stopping: { label: '停止中', type: 'warning', color: '#f0a020' },
  crashed: { label: '已崩溃', type: 'error', color: '#d03050' },
  deleting: { label: '删除中', type: 'error', color: '#d03050' },
} satisfies Record<InstanceStatus, InstanceStatusMeta>

/** 取状态元信息，未知取值退回「已停止」，避免界面空白 */
export function instanceStatusMeta(status: InstanceStatus): InstanceStatusMeta {
  return INSTANCE_STATUS_META[status] ?? INSTANCE_STATUS_META.stopped
}
