# ROADMAP — qtcloud-meta studio

当前版本 `studio/v0.1.1`（领域隔离）：只读工作台（Flutter Web，概览 / 实例 / 本体三页）按域选择（默认 `meta`，可选 `pay`），读面按对象键首段 `{domain}/…` 取，样件按域分组；构建产物未上线，上线仍归本线。设计见 [开发指南](../docs/dev-guide/studio.md)，只读工作台的数据读面见 [接口参考](../docs/api-references/studio.md)。

版本取号规则：没有破坏性变更一律走 patch 号——在 `0.1.0` 预发布线上就是预发布号递增（`alpha.N` → `beta.N` → `rc.N`），不跳 minor；只有工作台形态或字段与旧版不兼容时才升 minor。

## 本版：`studio/v0.1.1`（领域隔离，正式版）

- [x] 正式版发布：`pubspec.yaml` → `0.1.1`；CHANGELOG 新增 `studio/v0.1.1`（与 tag `studio/v0.1.1` 三处同号）
- [x] 文档状态标注同步到 `0.1.1`
- [ ] 构建产物上线（站点桶与发版流水线）仍待做
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版；构建产物未上线如实标注）

## 已完成（`studio/v0.1.1-rc.1`：领域隔离，rc 段）

- [x] 接口形状冻结：域路径、字段、错误码不新增变更；本版无代码改动（三页只读与域选择不变）
- [x] 版本与文档：`pubspec.yaml` → `0.1.1-rc.1`；CHANGELOG 新增 `studio/v0.1.1-rc.1`；文档状态标注同步

## 已完成（`studio/v0.1.1-beta.1`：领域隔离）

- [x] 概览 / 实例 / 本体三页加域选择（默认 `meta`，可选 `pay`）；读面按对象键首段 `{domain}/…` 取（`{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`、`{domain}/mapping/…`、`{domain}/quarantine/…`；`inbox/` 留根下）；每域默认 slug `meta` → `category`、`pay` → `product`
- [x] 样件数据按域分组（`meta` 三份本体 + 范畴记录、`pay` 九份本体 + 术语/商品记录）
- [x] `flutter analyze` 无告警、`flutter test` 8 条全绿（含域切换用例）
- [ ] 构建产物上线并入本线（建站点桶与发版流水线）——尚未做
- `pubspec.yaml` 版本 `0.1.0` → `0.1.1-beta.1`，CHANGELOG 新增 `## [studio/v0.1.1-beta.1] - 2026-12-24`

## 上版：`studio/v0.1.0`（正式版）

- 正式版交付：只读工作台三页（概览 / 实例 / 本体），全部只读、无写操作、无登录；内置样例与对象存储只读两套数据源可切。
- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）；此后只接受缺陷修复与文档改动。
- 构建产物未上线，只以 tag 记版本；上线归 `studio/v0.1.1`。
- [x] `pubspec.yaml` 版本 `0.1.0-rc.1` → `0.1.0`；CHANGELOG 新增 `studio/v0.1.0` 小节，与其余四个端位同号。

## 已完成：`studio/v0.1.0-rc.1`（接口形状冻结，版本收口）

- 接口形状冻结：黄金记录与本体路径按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/*`），核心本体为三份——范畴（`category`）、本体（`ontology`）、黄金记录（`golden`）。
- 本应用不新增功能，只跟冻结后的接口对齐与缺陷修复；只读三页与数据源不变，构建产物仍未上线（只用 tag 记版本）。
- [x] `pubspec.yaml` 版本 `0.1.0-beta.1` → `0.1.0-rc.1`；CHANGELOG 新增 `studio/v0.1.0-rc.1` 小节，与其余四个端位同号。

## 已完成：`studio/v0.1.0-beta.1`（只读工作台，已完成）

按现行草案做了三页：概览、实例、本体——都基于对象存储的文件级读面，只读，不新增服务端接口。

- [x] 概览：从对象清单出计数（黄金记录、映射、`inbox/` 待处理、隔离区）与最近对象；计数非实时已在页面标出。
- [x] 实例：按 `mdm_id` / 识别字段 `credit_code` / `source_sys:source_id` 查单条；列举黄金记录。
- [x] 本体：只读查看 `ontology/customer.yaml` 原文；缺失显示「本体文件缺失」。
- [x] 不进一级菜单：`inbox/`、`quarantine/`、`mapping/`（它们从概览与实例页的入口进）。
- [x] 读面身份已定：默认内置样例；配置 `QTCLOUD_OSS_*` 凭据与桶名（`--dart-define`）则直接走对象存储文件级读面，不经 provider 新增端点。
- [x] `flutter analyze`、`flutter test`、`flutter build web --release` 三绿。

## 本线剩余（studio/v0.1.1 其余项）

- 版本线：`0.1.1-alpha.1` → `0.1.1-beta.1` → `0.1.1-rc.1` → `0.1.1`（已发正式版；构建产物上线仍待做）
- 本线其余项：
  - 构建产物上线（建站点桶与发版流水线，部署到静态托管并回读验收）——截至 `0.1.1` 正式版仍未上线。
  - 隔离区与 `inbox/` 的人工处理面（是否开放写操作，待定；本线默认只读）。
  - 范畴维护页：等写面（新增/更新范畴）定稿后再落，不与只读版同版。

## 不做的事

- 不做登录、支付与用户管理；不做在线重放或重建索引。
- 不做实时计数与推送（计数来自列举，非实时）。
- 不为了工作台去新增 REST 业务接口——本期所有读面都是文件级 API。
- 不把 provider 直连地址写进工作台，一律走标准 API 网关。

## 验收判据

- `flutter analyze` 与 `flutter test` 通过；`flutter build web --release` 产物能跑。
- 三个页面只读、零写操作；页面文案与字段名照 `docs/api-references/studio.md`。
- CHANGELOG 新增 `## [<版本>]` 小节，`pubspec.yaml` 版本同号，tag `studio/v*`。
