// 服务端核心选择库的静态元信息。
// 版本列表不在这里维护：打开选择库时由 /api/cores/versions 从官方源拉取。

export interface CoreOption {
  /** 与 CreateInstanceForm.core.coreType 对应，如 vanilla / paper */
  type: string
  name: string
  desc: string
}

export interface CoreCategory {
  key: string
  name: string
  desc: string
  /** 暂未接入的分类先置 false，界面上不展示 */
  visible: boolean
  cores: CoreOption[]
}

export const CORE_CATEGORIES: CoreCategory[] = [
  {
    key: 'plugin',
    name: '插件服务端',
    desc: '加载 Bukkit 系插件',
    visible: true,
    cores: [
      {
        type: 'paper',
        name: 'Paper',
        desc: '最流行的高性能插件端，兼容 Bukkit 生态',
      },
      {
        type: 'purpur',
        name: 'Purpur',
        desc: '基于 Paper，提供大量可配置玩法选项',
      },
      {
        type: 'spigot',
        name: 'Spigot',
        desc: '插件端的经典实现，服务端需自行构建',
      },
    ],
  },
  {
    key: 'hybrid-neoforge',
    name: 'Neoforge 系混合服务端',
    desc: '插件与 NeoForge 模组同时加载',
    visible: false,
    cores: [],
  },
  {
    key: 'hybrid-fabric',
    name: 'Fabric 混合服务端',
    desc: '插件与 Fabric 模组同时加载',
    visible: false,
    cores: [],
  },
  {
    key: 'modded-neoforge',
    name: 'Neoforge 模组服务端',
    desc: '只加载 NeoForge 模组',
    visible: false,
    cores: [
      {
        type: 'neoforge',
        name: 'NeoForge',
        desc: 'Forge 社区分叉，新版本模组的首选',
      },
    ],
  },
  {
    key: 'modded-fabric',
    name: 'Fabric 模组服务端',
    desc: '只加载 Fabric 模组',
    visible: false,
    cores: [
      {
        type: 'fabric',
        name: 'Fabric',
        desc: '轻量模组端，加载速度快、更新跟进及时',
      },
    ],
  },
  {
    key: 'vanilla',
    name: '原版服务端',
    desc: 'Minecraft 官方原版核心',
    visible: true,
    cores: [
      {
        type: 'vanilla',
        name: 'Vanilla',
        desc: 'Mojang 官方原版服务端',
      },
    ],
  },
]

/** 当前阶段只在界面上展示的分类 */
export const VISIBLE_CATEGORIES = CORE_CATEGORIES.filter((category) => category.visible)

/** 按 type 查核心名，找不到时回退到 type 本身 */
export function coreName(type: string): string {
  for (const category of CORE_CATEGORIES) {
    const core = category.cores.find((item) => item.type === type)
    if (core) return core.name
  }
  return type
}
