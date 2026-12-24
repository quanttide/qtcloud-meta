# Changelog

本文件记录 `assets/skills/` 下技能的变更。小节标题带 `skills/` 前缀，与 tag `skills/v*` 同号。

## [Unreleased]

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
