// 创建实例向导的共享表单数据，各步骤面板通过 defineModel 读写
export interface CreateInstanceForm {
  name: string
  path: string
  core: CoreFile
  java: JavaSelection
  memory: MemoryConfig
  jvm: JvmConfig
}

// 核心文件：在线下载或本地已有
export interface CoreFile {
  /** online = 在线下载，local = 浏览本地文件 */
  source: 'online' | 'local'
  /** 在线下载：核心类型，如 vanilla / paper / fabric，v0.2 接下载 API */
  coreType: string
  /** 在线下载：MC 版本，如 1.21.1 */
  mcVersion: string
  /** 在线下载：下载源，official = 官方源，msl = MSL 镜像源 */
  mirror: 'official' | 'msl'
  /** 本地文件：服务端 jar 的完整路径 */
  localPath: string
}

// Java 运行时来源：在线下载 / 扫描环境变量 / 手动指定路径
export interface JavaSelection {
  source: 'download' | 'detected' | 'custom'
  /** 在线下载：主版本号，如 25 / 21 / 17 / 11 / 8 */
  version: string
  /** 扫描结果：java.exe 的绝对路径 */
  detectedPath: string
  /** 自定义路径：用户输入的 java.exe 路径 */
  customPath: string
}

// 堆内存配置，单位 MB（唯一真源，界面单位只做展示换算）
export interface MemoryConfig {
  /** 初始堆 -Xms */
  minMb: number
  /** 最大堆 -Xmx */
  maxMb: number
}

/** JVM 参数预设：默认不加参数、Aikar's flags（G1）、ZGC */
export type JvmPreset = 'default' | 'aikar' | 'zgc'

export interface JvmConfig {
  preset: JvmPreset
  /** 额外 JVM 参数，按空白拆成多个参数逐个传给 java */
  extraArgs: string
}
