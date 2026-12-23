import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// 构建期注入基址：变量不带 VITE_ 前缀（仓库约定），由 workflow 注入，
// 这里映射进 import.meta.env；本地未设时回落到线上网关。
const DEFAULT_PROVIDER_URL = 'https://api.quanttide.com/qtcloud-meta'

function injectEnv() {
  return {
    name: 'inject-env',
    config() {
      const providerUrl =
        process.env.QTCLOUD_META_PROVIDER_URL?.trim() || DEFAULT_PROVIDER_URL
      return {
        define: {
          'import.meta.env.QTCLOUD_META_PROVIDER_URL': JSON.stringify(providerUrl),
        },
      }
    },
  }
}

// https://vite.dev/config/
export default defineConfig({
  plugins: [react(), injectEnv()],
})
