# Changelog

本子包（`src/lite`）的版本变更；仓库级大变更才进根 CHANGELOG。发布打 tag `lite/vX.Y.Z`。

## [Unreleased]

## [lite/v0.1.1] - 2026-12-24

### 变更

- 正式版：领域隔离线 `0.1.1-rc.1` → `0.1.1`；本版无代码改动（读面 `/categories*` 不变）
- `package.json` / `package-lock.json` 版本 → `0.1.1`，与其余四端位同号
- 文档状态标注同步到 `0.1.1`

## [lite/v0.1.1-rc.1] - 2026-12-24

### 变更

- 领域隔离线 rc 段：域路径、字段、错误码冻结；本版无代码改动（读面 `/categories*` 不变）
- `package.json` / `package-lock.json` 版本 `0.1.1-beta.1` → `0.1.1-rc.1`，与其余四端位同号
- 文档状态标注同步到 `0.1.1-rc.1`

## [lite/v0.1.1-beta.1] - 2026-12-24

### 变更

- 领域隔离同步：读面仍走 `/categories` 与 `/categories/{name}`（元云元数据、不属任何域），路径不动；README 与两份文档补一句域说明
- 本版无代码改动；`package.json` 版本 `0.1.0` → `0.1.1-beta.1`

## [lite/v0.1.0] - 2026-12-24

### 变更

- 正式版：网页版只读站（`lite.meta.cloud.quanttide.com`）接入标准 API 网关，页面从 `GET /qtcloud-meta/categories` 读标准范畴（两个九宫格 18 格 + Context、Archive），带加载态、错误态（可重试）与空数据态；数据面的本体与黄金记录读面（`/ontology`、`/golden/{slug}`）已随接口冻结就绪，站点侧当前只消费范畴
- 接口形状自此冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动
- `package.json` 版本 `0.1.0-rc.1` → `0.1.0`

## [lite/v0.1.0-rc.1] - 2026-12-24

### 变更

- 随整仓进入 rc 阶段，接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）
- 本应用不新增功能，只跟冻结后的接口对齐与缺陷修复；现行 `/categories` 读面与页面不变，本版无代码改动；版本线与其余四个端位同号

## [0.1.0-beta.1] - 2026-12-24

### 变更

- 首屏副标题与 `<title>`/description 对齐现行主题：形式化智能的事实基础（不再写「系统的元认知工具」）
- 随整仓进入 beta 阶段，版本线由 alpha 提到 `0.1.0-beta.1`

## [0.1.0-alpha.2] - 2026-12-24

### Changed

- lite 从 Taro 微信小程序重建为 Vite + React + TypeScript 网页版只读展示站（`qtcloud-meta-lite`）：不再做微信小程序
- 数据改为请求标准 API 网关 `GET /qtcloud-meta/categories`；页面按接口响应渲染，不再硬编码 18 格名称与中文名
- 新增加载态、错误态（含 404/500，可重试）与空数据态，三态分开呈现
- 接口基址走构建期注入 `QTCLOUD_META_PROVIDER_URL`（不带 `VITE_` 前缀），本地缺省回落到 `https://api.quanttide.com/qtcloud-meta`
- 删除 Taro 工程痕迹：`project.config.json`、`babel.config.js`、`config/`、`types/`、`src/pages/**`、`src/data/category.ts` 及 `@tarojs/*` 依赖
- 补齐工具链与测试：vitest + RTL（mock fetch 三态）、eslint

## [0.1.0-alpha.1] - 2026-11-02

### 新增

- 子包初始化：Taro 4 + React + TS 骨架（照 qtcloud lite 模板，命令与上架步骤同款）
- 标准范畴展示页：两个九宫格 18 格 + Context、Archive，只读，数据摘录自正本《量潮标准范畴》
