# 开发指南

面向刚接手 qtcloud-meta 维护的新人：先看清仓库现状，再按文档分工找到要改的地方，最后按仓库约定提交。

## 仓库现状

qtcloud-meta（量潮元云）位于 `domains/quanttide-meta/apps/qtcloud-meta`，是 quanttide-meta 的子模块：独立提交、独立推送，父仓库只更新指针。

五个端位并列在 `src/` 下，照实如下：

| 端位 | 目录 | 现状 | 出口与文档 |
|:--|:--|:--|:--|
| site | `src/site` | 已上线（Vite + React + TS）；介绍页说明域隔离与两域现状 | `https://meta.cloud.quanttide.com`，见 [site README](../../src/site/README.md) |
| lite | `src/lite` | 已发版（Vite + React + TS）；只读展示：首页 + 标准范畴，数据读 `/categories` 接口（元云元数据、不属域） | 网页版只读站，见 [lite README](../../src/lite/README.md) |
| studio | `src/studio` | 已建成（`0.1.1-beta.1`，Flutter Web 只读工作台，三页，按域选择 `meta` / `pay`）；构建产物未上线 | [studio 交互设计](studio.md)、[studio 数据读面](../api-references/studio.md)，见 [studio README](../../src/studio/README.md) |
| cli | `src/cli` | 已发布 `0.1.1-alpha.1`；本体校验/读写、黄金记录校验/提交、账号查询与三条分析命令可用 | 命令行，见 [CLI 文档](../../src/cli/docs/index.md) |
| provider | `src/provider` | 已发布 `provider/v0.1.1-alpha.1`；领域隔离的主数据 + 配套本体读写面（`/domains`、`/domains/{domain}/…`）与 `/healthz`、`/version`、`/me`、`/categories*` | 见 [provider README](../../src/provider/README.md) |

此前的旧 `src/studio` 已迁出至归档仓 platform/studio，新工作台设计见 [studio 交互设计](studio.md)。

目录结构：

- `README.md`：仓库简介；
- `docs/index.md`：现行方案总览（以主数据与配套本体为中心），只保留全局结构与文档导航；
- `docs/user-guide/index.md`：用户指南，主数据接入的使用过程与示例；
- `docs/dev-guide/index.md`：本文件，方案细节与维护任务；
- `docs/dev-guide/provider.md` / `docs/api-references/provider.md`：基于对象存储的主数据与本体规格，以及它们之上的 REST 读写口（**已实现，`provider/v0.1.1-alpha.1`，领域隔离**），是主数据线的事实源；
- `src/cli/`：已实现的命令行工程与它的文档（`src/cli/docs/`），见 [CLI 文档](../../src/cli/docs/index.md)；
- `docs/dev-guide/cli.md` / `docs/api-references/cli.md`：命令行工程与子命令参考；
- `docs/dev-guide/studio.md`：元数据工作台（studio）的交互设计——侧边导航壳、归属原则与三个分区（含范畴维护页）；只读三页已建成（`0.1.1-beta.1`）；
- `docs/api-references/studio.md`：只读工作台的数据读面（概览、实例、本体），按域选择 `meta` / `pay`；
- `docs/dev-guide/lite.md` / `docs/api-references/lite.md`：网页版只读站工程与它消费的接口；
- `src/lite/`：网页版只读展示站（Vite + React + TS），带自己的 README 与 CHANGELOG，发布 tag `lite/vX.Y.Z`；构建产物 `dist/` 不入库；
- `src/studio/`：工作台子包——README 指向设计文档，带自己的 CHANGELOG，发布 tag `studio/vX.Y.Z`；
- `src/site/`：对外介绍页，发布 tag `site/vX.Y.Z`；
- `src/provider/`：服务端（Go 单二进制 + FC 3.0），发布 tag `provider/vX.Y.Z`；
- `manifests/terraform/`：云资源清单（FC、数据桶、站点模块），见 [其 README](../../manifests/terraform/README.md)。

文档用雪花写作法逐层分解：`index.md` 建立对平台的全局想象，过程展开到用户指南，结构与实现细节展开到本文件。新增内容先判断归属，不把细节写回 `index.md`。接手后的阅读顺序：`docs/index.md` → `docs/user-guide/index.md` → 本文件；要上手命令另看 [CLI 用户指南](../../src/cli/docs/user-guide/index.md)。

## 方案细节

### 整体结构

三层不推翻，重心移到 L1 主数据与配套的 L2 本体：当前主线是「主数据 + 配套本体」（**已实现并发布，`provider/v0.1.1-alpha.1`**）：`0.1.1` 起按领域（domain）隔离，域是对象键与接口路径的首段、`slug` 只在域内唯一，已入 `meta`（元云自己）与 `pay`（支付云）两域；实体按域内 slug 分片，本体是三份核心本体（范畴、本体、黄金记录）与后续按同一形状扩的实体；唯一持久化基座是对象存储桶 `qtcloud-meta-provider`，不引入数据库与消息队列；HTTP 只有只读面（`GET /domains` 与 `/domains/{domain}/…`）与两条要身份云的写口（`POST /domains/{domain}/golden/{slug}`、`PUT /domains/{domain}/ontology/{slug}`）。L3 范式分析仍是已发布能力，与主线并行。

```text
┌─────────────────────────────────────────────┐
│  L3 · 范式层（已上线，与主线并行）            │
│  范式内 / 范式间 / 属性校准，cli 出报告       │
├─────────────────────────────────────────────┤
│  L2 · 本体层（当前主线配套）                  │
│  一份 {domain}/ontology/{slug}.yaml：          │
│  实体概念、识别规则、属性约束的唯一来源         │
├─────────────────────────────────────────────┤
│  L1 · 主数据层（当前主线）                    │
│  黄金记录 + 源ID映射 + 倒排索引，全在对象存储 │
└─────────────────────────────────────────────┘
```

主体链路的细节正本是 [主数据与本体整合 MVP 规格书](provider.md)，文件级接口正本是 [provider API 参考](../api-references/provider.md)；本文件只留骨架与阅读顺序，不重抄规格条款。

### 对象布局

```text
oss://qtcloud-meta-provider/
├── categories.json                  # 标准范畴对象（元云元数据，不属任何域）
├── inbox/                           # 待消费原始数据（不属任何域）
│   └── *.json
└── {domain}/                        # 域段（meta / pay / …）
    ├── ontology/
    │   └── {slug}.yaml
    ├── golden/
    │   └── {slug}/
    │       ├── index.json
    │       └── {mdm_id}.json
    ├── mapping/
    │   └── {source_sys}/
    │       └── {source_id}.json
    ├── counter/
    │   └── {slug}_seq.txt
    └── quarantine/
        ├── {原名}_{UTC时间戳}.json
        └── {原名}_{UTC时间戳}.error.json
```

| 路径 | 职责 | 读写方 |
|:--|:--|:--|
| `{domain}/ontology/` | 该域各实体语义与规则唯一来源，文件名为 `{slug}.yaml` | 人工维护或 `PUT /domains/{domain}/ontology/{slug}`；处理函数只读 |
| `{domain}/golden/{slug}/` | 该实体黄金记录与倒排索引（识别字段值 → MDM_ID） | 处理函数读写 |
| `{domain}/mapping/` | 该域源 ID → MDM_ID 映射 | 处理函数读写 |
| `{domain}/counter/` | 该域各实体 MDM_ID 自增序号，键 `{slug}_seq.txt` | 处理函数读写 |
| `inbox/` | 原始数据投递区（根下，不属域） | 上游写；处理函数消费后删除 |
| `{domain}/quarantine/` | 该域异常隔离（附 `.error.json`） | 处理函数写；人工处理 |

### 本体文件规范

`{domain}/ontology/{slug}.yaml` 是语义与规则的唯一来源：顶层 `domain` 与 `slug`（均 `[a-z][a-z0-9-]*`）唯一定位一份本体，`slug` 只在域内唯一；它同时承载实体概念（`entity`）、锚点前缀（`id_prefix`）、识别规则（`identity.by`、`on_conflict: quarantine`）、属性约束（`attributes` 的 `type` / `required` / `unique` / `pattern` / `values`，`type` 取 `string` / `enum` / `list`）与两类白名单 `constraints`（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`）。处理函数不改本体、不缓存，每次处理重新读取，且只解析固定本体子集；`relations` 保留在文件中但不解析、不参与计算。

出现本体无效（缺 `domain` 或格式不合、`entity` 为空、`identity.by` 缺失或非必填唯一字段、`on_conflict` 非 `quarantine`、非白名单约束、属性类型不在 `string` / `enum` / `list`）时，处理函数停止消费、不移动 inbox 对象；`PUT /domains/{domain}/ontology/{slug}` 回 400 且不覆盖旧本体。完整字段表与解析范围见 [规格书第 4 节](provider.md)。

### 识别与合并流程

1. 上游向 `inbox/*.json` 投递原始记录（根下、不属域），`source_sys`、`source_id`、`data` 必填，前两者只允许 `[A-Za-z0-9_-]+`；
2. 处理函数按 `{domain}/ontology/{slug}.yaml` 校验 `data`（`required` / `type` / `enum values` / `pattern` / `list` / 两类白名单约束），失败进该域隔离区；
3. 幂等键是 `source_sys + source_id`：先读 `{domain}/mapping/{source_sys}/{source_id}.json`；mapping 命中则复用其 `mdm_id`，未命中则用识别字段值查 `{domain}/golden/{slug}/index.json`；
4. 识别字段命中即同一实体：按字段级覆盖合并（非空新值覆盖旧值，空值不覆盖），`sources[]` 按 `sys + id` 去重追加并更新 `synced_at`，刷新 `updated_at`（UTC）；
5. 未命中则新建：`{domain}/counter/{slug}_seq.txt` 取号，按该本体 `id_prefix` 生成 `MDM-XX-{6位序号}` → 写 mapping 占位 → 写黄金记录 → 更新 index → 删除 inbox 原对象；
6. 识别字段不一致、mapping 与识别字段冲突或其他无法判定归属的情况，进该域隔离区。

处理侧必须单消费者串行：经子命令 `process <domain> <slug>` 定时列举 `inbox/*.json` 按对象名排序逐个处理；本期不做 CAS / If-Match、分布式锁与多消费者并发。合并策略、写序与幂等规则见 [规格书第 5–7 节](provider.md)。

### 隔离与重试

异常对象落在 `{domain}/quarantine/{原文件名}_{UTC时间戳}.json`，旁边附 `.error.json` 说明 `source_object`、`failed_at`、`source_sys`、`source_id`、`rule`、`reason`；隔离后删除 inbox 原对象，避免重复处理。人工处理隔离对象不在线提供重放接口，处理后按需重新投递 `inbox/`。

中断可重试靠 mapping 占位与识别字段判重：mapping 已写而黄金记录未写时，重试按 mapping 中的 `mdm_id` 补建、不新取号；重复投递只合并、不产生重复黄金记录；`counter` 允许跳号；`index.json` 损坏时停止消费，由数据负责人离线运行 `rebuild-index <domain> <slug>`（不提供在线索引重建，也不提供同步查询 API）。旧无域对象由 `migrate-domain` 一次性搬进域段（不改写本体内容）。

### 与 L3 范式分析的关系

三层职责不变，变的是重心：主数据与配套本体已实现并发布（`provider/v0.1.1-alpha.1`，领域隔离），范式分析同样是已实现并发布的能力（`cli/v0.1.1-alpha.1`），与主数据线并行。命令是纯本地只读计算：只读本地 YAML 表并出报告，不请求 provider、不调 LLM、不写任何表，因此与对象存储链路不耦合。三条子命令是 `paradigm within`、`paradigm between`、`property calibrate`，细节见 [CLI 文档](../../src/cli/docs/index.md)、[cli 开发指南](cli.md) 与 [cli API 参考](../api-references/cli.md)。

### 明确不做

照规格原文口径，本期明确不做：

- 关系型 / NoSQL / 图数据库；
- 推理机、SPARQL 与知识图谱；
- 模糊匹配与相似度算法；
- 消息队列与实时流式同步；
- 多租户鉴权（域只是键与路径上的一层，谁能写仍由身份云判）；
- 变更历史、审计日志、质量报表；
- 通用约束表达式引擎；
- `relations` 推理；
- 在线索引重建；
- 同步查询 API；
- 并发条件写（CAS / If-Match）与多消费者并发。

### 现行组件选型

| 组件 | 选型 | 说明 |
|:--|:--|:--|
| 持久化基座 | 对象存储（桶 `qtcloud-meta-provider`） | 黄金记录、本体、映射、索引、隔离区全部是对象；按 `{domain}/…` 分域 |
| 处理函数 | 无状态、单消费者串行 | `process <domain> <slug>` / `rebuild-index <domain> <slug>` / `migrate-domain`；幂等可重试 |
| 本体 | `{domain}/ontology/{slug}.yaml` | 人工维护或 `PUT /domains/{domain}/ontology/{slug}`；处理函数只读 |
| 读面 | provider REST 读面 + 只读工作台 | 读面公开；工作台三页，按域选择 `meta` / `pay` |
| 服务端 | provider（Go 单二进制 + FC 3.0） | 读面公开、写面两条要身份云令牌；`/healthz`、`/version`、`/me`、`/categories*` 不属域 |

### 早期方案（已让位）

早期草案主张用本地 SQLite 单文件存核心表（`entity`、`relation`、`change_request` 等），L2 用 Turtle/OWL 文件描述本体并以 SHACL 校验，非结构化输入先交本地 LLM 抽取候选概念、对齐现有本体后生成变更请求，再经 Web 审批页由人工确认写入本体文件；当时把本体写入与范式分析当作重心。现行口径已改为纯对象存储上的「主数据 + 配套本体」：语义与规则收进按 `domain` + `slug` 定位的本体文件（`{domain}/ontology/{slug}.yaml`），不再引入数据库、推理机与审批表，异常改走 `{domain}/quarantine/` 由人处理。本小节只作历史记录，不作为实现依据；现行细节以 [规格书](provider.md) 为准。

## 日常维护任务

1. 动笔前读父仓库的 AGENTS.md 与 CONTRIBUTING.md，按《量潮文档格式章程》写作；
1. 改完自查三处：`index.md` 的全局描述、用户指南的过程、本文件的细节是否一致；
1. 在本子模块内提交：先 `git status` 与 `git diff` 核对全量变更，只提交本次相关路径，提交信息用 `docs:` 前缀加中文说明；
1. 推送子模块时若处于分离头指针，用 `git push origin HEAD:main`；
1. 回父仓库 `domains/quanttide-meta` 更新子模块指针并提交推送，需要时逐层向上传递到根仓库。
