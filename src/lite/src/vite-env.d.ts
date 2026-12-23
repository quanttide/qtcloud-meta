/// <reference types="vite/client" />

// 构建期注入的环境变量：不带 VITE_ 前缀（仓库约定），由 vite.config.ts 的 injectEnv 映射。
interface ImportMetaEnv {
  readonly QTCLOUD_META_PROVIDER_URL: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
