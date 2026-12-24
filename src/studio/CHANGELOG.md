# Changelog

本子包（`src/studio`）的版本变更；仓库级大变更才进根 CHANGELOG。发布打 tag `studio/vX.Y.Z`。

## [Unreleased]

## [studio/v0.1.1] - 2026-12-24

### 变更

- 正式版：领域隔离线 `0.1.1-rc.1` → `0.1.1`；本版无代码改动（三页只读与域选择不变）；构建产物上线仍未做（待站点桶与发版流水线）
- `pubspec.yaml` 版本 `0.1.1-rc.1` → `0.1.1`，与其余四端位同号
- 文档状态标注同步到 `0.1.1`

## [studio/v0.1.1-rc.1] - 2026-12-24

### 变更

- 领域隔离线 rc 段：域路径、字段、错误码冻结；本版无代码改动（三页只读与域选择不变）；构建产物上线仍未做（待站点桶与发版流水线）
- `pubspec.yaml` 版本 `0.1.1-beta.1` → `0.1.1-rc.1`，与其余四端位同号
- 文档状态标注同步到 `0.1.1-rc.1`

## [studio/v0.1.1-beta.1] - 2026-12-24

### 变更

- 领域隔离落地：页头加域选择（默认 `meta`，可选 `pay`）；三页读面按对象键首段 `{domain}/…` 取（`{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`、`{domain}/mapping/…`、`{domain}/quarantine/…`；`inbox/` 留根下）；每域默认 slug：`meta` → `category`、`pay` → `product`
- 样件按域分组：`meta` 三份本体 + 范畴记录（另映射、隔离、inbox 样例）；`pay` 九份本体 + 商品 / 术语记录；三份自举本体样例补 `domain: meta`
- `flutter analyze` 无告警、`flutter test` 8 条全绿（含域切换用例）；构建产物上线仍未做（待建站点桶与发版流水线）
- `pubspec.yaml` 版本 `0.1.0` → `0.1.1-beta.1`

## [studio/v0.1.0] - 2026-12-24

### 变更

- 正式版：只读工作台（Flutter Web）交付三页——概览 / 实例 / 本体，全部只读、无写操作、无登录；内置样例与对象存储只读两套数据源可切
- 构建产物未上线，只以 tag 记版本；上线归 `studio/v0.1.1`
- 接口形状自此冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动
- `pubspec.yaml` 版本 `0.1.0-rc.1` → `0.1.0`

## [studio/v0.1.0-rc.1] - 2026-12-24

### 变更

- 随整仓进入 rc 阶段，接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）
- 内置样例与页面路径口径跟到「按实体 slug 分片 + 三份核心本体（范畴/本体/黄金记录）」，锚点前缀 `MDM-F-`、识别字段 `name`，与旧口径（客户）相关的样例数据一并删除
- 本应用不新增功能，只跟冻结后的接口对齐与缺陷修复；只读三页与数据源不变（构建产物未上线，只用 tag 记版本）；`pubspec.yaml` 版本 `0.1.0-beta.1` → `0.1.0-rc.1`，与其余四个端位同号

## [0.1.0-beta.1] - 2026-12-24

### 新增

- 只读工作台开工（Flutter Web，Material 3）：三页导航**概览 / 实例 / 本体**，全部只读、无写操作、无登录。
  - 概览：黄金记录、映射对象、Inbox 待处理、隔离区四个计数（来自 `ListObjects`，页面标注非实时）与最近黄金记录、待处理 Inbox、隔离区列表；点「查看」只读打开对象原文。
  - 实例：按 `mdm_id`、识别字段 `credit_code`、`source_sys:source_id` 三种精确查询，未命中显示「未找到」；列举 `golden/customer/`（排除 `index.json`）。
  - 本体：只读展示 `ontology/customer.yaml` 原文，缺失显示「本体文件缺失」。
- 数据层 `StudioRepo` 抽象 + 两个实现：内置样例（默认，不联网，供 Web 构建与无凭据演示）、对象存储 OSS/S3 兼容只读实现（SigV4，`ListObjectsV2` + `GET object`，桶名与凭据走 `--dart-define`）。
- 内置样例按 `docs/dev-guide/provider.md` 对象布局与字段口径（黄金记录、索引、映射、inbox、隔离区与 `.error.json`、本体）。
- `flutter test` widget 测试：三页渲染、概览计数取自 repo、实例两种入口查询命中与未命中、本体原文与缺失提示，均用样例 repo 不联网。

### 变更

- `pubspec.yaml` 版本 `0.1.0-alpha.1` → `0.1.0-beta.1`，补 Flutter 依赖与 `web/` 平台骨架（Material 3，seed `#1677FF`）。

## [0.1.0-alpha.1] - 2026-11-02

### 新增

- 交互设计定稿（`docs/dev-guide/studio.md`）：三栏骨架、NavigationRail 侧边导航（范式 / 范畴 / 属性三个名词分区 + 设置沉底）、归属原则、详情工具带三规矩、范畴维护页（写口 = 机读表，gallery 正本不代改）；实现未开工
