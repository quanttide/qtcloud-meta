# ROADMAP — qtcloud-meta studio

当前版本 `studio/v0.1.0-alpha.1`：只有子包骨架（`pubspec.yaml`、README 指向设计文档、CHANGELOG），实现未开工。设计见 [开发指南](../docs/dev-guide/studio.md)，只读工作台的数据读面见 [接口参考](../docs/api-references/studio.md)。

版本取号规则：没有破坏性变更一律走 patch 号——在 `0.1.0` 预发布线上就是 `alpha.N` 递增，不跳 minor；只有工作台形态或字段与旧版不兼容时才升 minor。

## 下一版：`studio/v0.1.0-alpha.2`（只读工作台开工）

按现行草案做三页：概览、实例、本体——都基于对象存储的文件级读面，只读，不新增服务端接口。

- 概览：从对象清单出计数（黄金记录、映射、`inbox/` 待处理、隔离区）与最近对象；计数非实时要标出来。
- 实例：按 `mdm_id` / 识别字段 / `source_sys:source_id` 查单条；列举黄金记录。
- 本体：只读查看 `ontology/customer.yaml` 原文。
- 不进一级菜单：`inbox/`、`quarantine/`、`mapping/`（它们从概览与实例页的入口进）。
- 前置：读面用哪个身份（工作台读桶需凭据；若经 provider 读，则先有对应的只读端点）——这一条开工前定，别边做边换。

## 之后：`studio/v0.1.0-alpha.3`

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
