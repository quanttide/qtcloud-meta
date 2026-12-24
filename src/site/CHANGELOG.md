# CHANGELOG

## [Unreleased]

## [site/v0.1.1-rc.1] - 2026-12-24

### 变更

- 领域隔离线 rc 段：域路径、字段、错误码冻结；本站无页面改动（线上构建与 beta.1 一致）
- `package.json` / `package-lock.json` 版本 `0.1.1-beta.1` → `0.1.1-rc.1`，与其余四端位同号
- 文档状态标注同步到 `0.1.1-rc.1`

## [site/v0.1.1-beta.1] - 2026-12-24

### 变更

- 领域隔离同步：现状块改为两域现状（`meta` 元云自己 / `pay` 支付云），能力卡补「域」一格（域是对象键与接口路径兼段，`slug` 只在域内唯一）；页面结构不变
- `npm run build`、`npm run lint`、`npm test` 三绿（测试 7 条）；`package.json` 版本 `0.1.0` → `0.1.1-beta.1`

## [site/v0.1.0] - 2026-12-24

### 变更

- 正式版：介绍站（`meta.cloud.quanttide.com`）交付现主题——形式化智能，定位为事实准入层（投递成功≠事实成立，进隔离区就是没过关）；页面自 `0.1.0-alpha.3` 起无改动，本版只随整仓从 `rc.1` 收到正式版 `0.1.0`
- 接口形状自此冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动
- `package.json` 版本 `0.1.0-rc.1` → `0.1.0`

## [site/v0.1.0-rc.1] - 2026-12-24

### 变更

- 随整仓进入 rc 阶段，接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）
- 本站不新增功能，只跟冻结后的接口与文档口径对齐；本版无页面改动，线上构建与 `0.1.0-beta.1` 一致；版本线与其余四个端位同号

## [0.1.0-beta.1] - 2026-12-24

### 变更

- 随整仓进入 beta 阶段，版本线由 alpha 提到 `0.1.0-beta.1`；本版无页面改动，线上构建与 `0.1.0-alpha.3` 一致

## [0.1.0-alpha.3] - 2026-12-24

### 变更

- 站点主题改为**形式化智能**：首屏、痛点、能力卡、三层、现状与端位表整份重写——概率化智能
  与形式化智能各司其职，元云做的是形式化智能的事实基础（把判断写进结构：本体定语义与约束、
  主数据存权威事实、六道关口、规则写死、命令行出报告）
- 小节标题与 `<title>`、description 同步；端位一节从「命令行 / 小程序 / 工作台」改为
  「命令行 / 网页版 / 工作台」
- 现状块按现在实况重列：已上线（provider 骨架与范畴读面、cli 三条报告、lite 网页版）、
  草案尚未实现（主数据 + 配套本体 MVP）、设计定稿未开工（只读工作台）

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
