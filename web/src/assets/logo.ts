// 站点图标（浏览器标签页 + 顶栏品牌标志）随构建目标切换：
//   vue     —— 默认。开发期 `pnpm dev` / 单独构建前端 `pnpm build`，水晶 + Vue 标志
//   go      —— Taskfile 完整构建（`task` / `task dev`），水晶 + Go 吉祥物
//   default —— 正式发布（GitHub Actions 设置 VITE_LOGO=default），纯水晶母版
import logoDefault from './logo.svg'
import logoGo from './logo-go.png'
import logoVue from './logo-vue.png'

const LOGOS = {
  vue: logoVue,
  go: logoGo,
  default: logoDefault,
}

export type LogoVariant = keyof typeof LOGOS

/** 未设置或拼错时回退到开发期的 Vue 版图标 */
export function resolveLogoVariant(raw: string | undefined): LogoVariant {
  return raw === 'go' || raw === 'default' ? raw : 'vue'
}

export const LOGO_VARIANT = resolveLogoVariant(import.meta.env.VITE_LOGO)
export const LOGO_URL = LOGOS[LOGO_VARIANT]

/** 替换 index.html 的静态图标（默认版直接用 index.html 里已有的，无需处理） */
export function applyFavicon() {
  if (LOGO_VARIANT === 'default') return

  const href = new URL(LOGO_URL, location.href).href
  document.querySelectorAll("link[rel~='icon']").forEach(link => link.remove())

  const link = document.createElement('link')
  link.rel = 'icon'
  link.type = 'image/png'
  link.href = href
  document.head.append(link)
}
