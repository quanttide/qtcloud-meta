# Changelog

本文件记录 `assets/skills/` 下技能的变更。小节标题带 `skills/` 前缀，与 tag `skills/v*` 同号。

## [Unreleased]

## [skills/v0.1.0-beta.1] - 2026-12-24

口径对齐 CLI `0.1.1` 正式版（领域隔离）：内容与 alpha.2 一致（随 CLI 正式版无新增命令面），随正式版晋级 beta。

### Changed

- `SKILL.md`、`references/troubleshooting.md`、`assets/skills/README.md` 状态口径：CLI `0.1.1`（正式版）；技能版本 `skills/v0.1.0-beta.1`

## [skills/v0.1.0-alpha.2] - 2026-12-24

口径对齐 CLI `0.1.1-rc.1`（rc 段）：技能从 alpha.1 的 beta.1 口径刷新到 rc.1，补上 beta.1 新增命令与约束。

### Added

- `SKILL.md`：`--version`；主流程 A 加 `ontology update <文件> --dry-run` 预演并说明提交前本地完整校验；主流程 B 加 `golden validate --pending --domain --entity` 本地预检，以及 `golden get` / `golden list` / `golden index` / `mapping get` / `quarantine list/get` 回读与隔离区查看
- `references/golden.md`：待判数据标为 `golden validate --pending` 与 `golden create` 两种用途；新增只读回读一节（六条命令的参数、字符集与 404 处置）；`golden validate` 本体来源三选一与 `--pending` 模式说明；提醒缺省本体只适用于 `meta/category`
- `references/ontology.md`：`ontology update` 改为本地完整校验后整份替换，补 `--dry-run` 输出与不取令牌口径；`list` 属性不得带 `values` / `pattern`
- `references/analysis.md`：三条分析命令补 `--examples-dir <目录>`（只在指定目录下找表、不向上搜索，找不到回落内置快照并注明）
- `references/troubleshooting.md`：本地错误补 `--dry-run`、本地校验不合规、`--domain/--entity` 成对、`--limit`、`mdm_id`、`mapping get` 字符集、`quarantine get` 名字校验；读命令免令牌；422 指向 `quarantine list/get`

### Changed

- `SKILL.md`、`assets/skills/README.md` 状态口径：CLI `0.1.1`（当前 `0.1.1-rc.1`）；技能版本 `skills/v0.1.0-alpha.2`
- 边界不变：只做用户功能，只走 `qtcloud-meta` CLI，不包含开发者/维护者面

## [skills/v0.1.0-alpha.1] - 2026-12-24

首版：`qtcloud-meta` 命令行配套用户技能。

### Added

- `qtcloud-meta/SKILL.md`：五条口径、边界、命令总览、认证与基址、改本体与提交黄金记录两条主流程、分析报告入口、硬限制与收尾自答
- `qtcloud-meta/references/ontology.md`：本体子集规则、`ontology list/get/validate/update`、整份替换的影响与回滚口径、加实体/新域、错误表
- `qtcloud-meta/references/golden.md`：待判数据与黄金记录的区别、`golden create` 输出与状态码、`golden validate` 规则、错误处置
- `qtcloud-meta/references/analysis.md`：`paradigm within/between`、`property calibrate` 参数、报告与表装载规则
- `qtcloud-meta/references/troubleshooting.md`：分诊顺序、认证与凭据、服务端错误码、本地错误、常见 400 速查
- 口径对齐 CLI `0.1.1`（按 `0.1.1-beta.1` 写）领域隔离：`meta` / `pay` 两域、`--domain` 必填口径、`domain + slug` 定位本体
- 范围限定在用户功能：只走 `qtcloud-meta` CLI，不发版、不碰网关/云资源/provider 内部命令/对象存储
