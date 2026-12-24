# 主数据与配套本体：量潮元云的现行方案

> 写资料的 AI 没有连续的记忆，同一样东西在几处叫法不同、口径不同。qtcloud-meta（量潮元云）现行做法：**以主数据加配套本体为中心**——主数据存事实（黄金记录、源 ID 映射、倒排索引），配套本体存「什么算一致」（实体概念、识别规则、属性约束），两者都以对象存储的文件形式存在，由处理函数串行消费上游投递。
>
> 已实现并发布：命令行（三条分析子命令与本体校验/读写、黄金记录/待判数据校验与提交、黄金记录/索引/映射/隔离区只读、账号查询与 `--version`，`cli/v0.1.1-beta.1`，见 [CLI 文档](../src/cli/docs/index.md)）、provider（领域隔离的主数据 + 配套本体读写面 `GET /domains` 与 `/domains/{domain}/…`，加上 `/healthz`、`/version`、`/me`、`/categories*`；`provider/v0.1.1-beta.1`，经 `https://api.quanttide.com/qtcloud-meta`）、介绍页 `https://meta.cloud.quanttide.com`（`site/v0.1.1-beta.1`）、网页版只读站 `https://lite.meta.cloud.quanttide.com`（`lite/v0.1.1-beta.1`）、只读工作台（Flutter Web，按域选择 `meta` / `pay`，构建产物未上线，`studio/v0.1.1-beta.1`）。
>
> 领域隔离（`0.1.1` 线）：对象键与接口路径首段是域（`domain`），`slug` 只在域内唯一；已入 `meta`（元云自己：范畴、本体、黄金记录三份本体 + 20 条范畴记录）与 `pay`（支付云：九份本体 + 38 条术语 + 3 条商品记录）两域；规格见[开发指南·provider](dev-guide/provider.md)、接口见[接口参考·provider](api-references/provider.md)。

## 一、整体结构

主数据接入流向：上游把原始数据投递到 `inbox/` → 处理函数按本体文件做认与校验 → 认出的写黄金记录、写源 ID 映射、更新倒排索引 → 认不出或校验不过的进 `quarantine/` 等人工处理。处理函数无状态、可重试、幂等，单消费者串行。

范式分析流向（已实现）：选定范式 → 范式内分析 / 跨范式映射翻译 → 输出报告；命令行只出事实不做裁决，判断由拿报告的一侧做。

## 二、三层职责

**L1 · 主数据层**：存实际数据实体。一份主数据域一份对象布局——本体文件、黄金记录与倒排索引、源 ID 映射、序号、投递区与隔离区，全部是对象存储里的对象，「文件即存储」。不引入数据库、消息队列或同步查询 API。

**L2 · 配套本体**：定义「世界由什么构成」——实体、属性与约束；本体按 `domain` + `slug` 定位（`0.1.1` 起，`slug` 只在域内唯一），子集固定：`domain` / `slug` / `entity` / `id_prefix` / `identity` / `attributes` / 两类约束语法。本体文件是语义与规则的唯一来源，处理函数只读它，识别与校验读同一份。

**L3 · 范式层**：管理不同方法论的本体如何共存、映射与切换。与主数据线并行，已实现的是命令行侧的三条分析命令（范式内、范式间、属性校准），它读本地本体表与范式表，不写主数据。

三者关系：主数据存事实，本体定结构与规则，范式管共存与翻译。本期重点在 L1 与 L2 的最小闭环，L3 保持已上线形态，不为它新增服务端接口。

## 三、文档导航

- [引论：它、我、AI](intro/index.md)：这份系统与创始人、与 AI 的关系；为什么先立核心本体，为什么这是迈向形式化智能的第一步。
- [用户指南](user-guide/index.md)：从使用者角度走完主数据接入与范式分析两个过程。
- [开发指南](dev-guide/index.md)：仓库现状、对象布局、本体文件规范、识别与合并流程、技术选型与日常维护任务。
- 端位开发指南：[provider](dev-guide/provider.md)（基于 OSS 的主数据与本体整合规格｜已实现 0.1.1-beta.1）、[studio](dev-guide/studio.md)（工作台交互设计）、[cli](dev-guide/cli.md)（命令行工程）、[lite](dev-guide/lite.md)（网页版只读展示工程与数据层）
- 接口参考：[provider](api-references/provider.md)（对象存储文件级 API 契约｜已实现 0.1.1-beta.1）、[studio](api-references/studio.md)（只读工作台的数据读面）、[cli](api-references/cli.md)（命令行子命令与报告字段）、[lite](api-references/lite.md)（网页版只读站消费的接口与字段）
