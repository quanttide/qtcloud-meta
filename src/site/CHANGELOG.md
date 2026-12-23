# CHANGELOG

## [Unreleased]

## [0.1.0-alpha.2] - 2026-12-24

### 变更

- 端位表里 lite 的提法改到现状：从「微信小程序 · Taro 4」改为「网页版只读展示 · Vite + React + TS」，
  数据从 provider 的 `/categories` 接口读、外链直指 https://lite.meta.cloud.quanttide.com

## [0.1.0-alpha.1] - 2026-12-23

### Added

- 初始化 `src/site` 产品站（`qtcloud-meta-site`）：Vite + React + TypeScript + vitest + eslint，骨架照 qtconsult 的 `src/site`
- 首页内容全部取自本仓文档：首屏定位「记忆会断，标准不会」、四个痛点场景、五张能力卡（范式内 / 范式间 / 属性校准 / 规则写死 / 三层架构）、三层极简架构（L1 主数据 / L2 本体 / L3 范式）、现状（本体写入与主数据写入照实标「尚未实现 / 暂缓」）、三端（cli / lite / studio）与安装用法块（命令逐字取自 CLI 文档）
- 页面不请求后端、不做构建期注入，纯静态
- 域名 `meta.cloud.quanttide.com`；发布链路为 `site/*` tag → `.github/workflows/deploy-site.yml`
