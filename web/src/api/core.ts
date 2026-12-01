// 服务端核心相关 API：版本清单来自后端 internal/core，后端会缓存 10 分钟。

export interface CoreVersionInfo {
  /** 核心类型，如 paper / vanilla */
  type: string
  /** 可选 Minecraft 版本，新 → 旧 */
  versions: string[]
  /** 是否支持面板直接下载（Spigot 为 false，需 BuildTools 构建） */
  downloadable: boolean
}

async function readError(res: Response): Promise<string> {
  try {
    const data = (await res.json()) as { error?: string }
    if (data?.error) return data.error
  } catch {
    // 响应不是 JSON，落到下面的通用文案
  }
  return `请求失败 (${res.status})`
}

export async function fetchCoreVersions(type: string): Promise<CoreVersionInfo> {
  const res = await fetch(`/api/cores/versions?type=${encodeURIComponent(type)}`)
  if (!res.ok) throw new Error(await readError(res))
  return (await res.json()) as CoreVersionInfo
}
