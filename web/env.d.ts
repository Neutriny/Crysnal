/// <reference types="vite/client" />

interface ImportMetaEnv {
  /** 站点图标版本：vue（默认）/ go / default，见 src/assets/logo.ts */
  readonly VITE_LOGO?: string
}

declare module '*.vue' {
  import type { DefineComponent } from 'vue'
  const component: DefineComponent<{}, {}, unknown>
  export default component
}
