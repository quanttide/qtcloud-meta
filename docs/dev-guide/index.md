# 开发指南

面向刚接手 qtcloud-meta 维护的新人：先看清仓库现状，再按文档分工找到要改的地方，最后按仓库约定提交。

## 仓库现状

qtcloud-meta（量潮元云）位于 `domains/quanttide-meta/apps/qtcloud-meta`，是 quanttide-meta 的子模块：独立提交、独立推送，父仓库只更新指针。

仓库几块：`docs/` 是三层方案与各端位文档的事实源；`src/cli` 是已实现的命令行（三条命令，crates.io 发到 0.1.0-alpha.4），其文档在 [CLI 文档](../../src/cli/docs/index.md)；`src/lite` 是微信小程序（首页 + 标准范畴只读展示）；`src/studio` 是工作台子包（设计定稿，实现未开工）；`src/site` 是对外介绍页（`meta.cloud.quanttide.com`）；`src/provider` 是服务端（现行为服务骨架与身份回查）。此前的旧 `src/studio` 已迁出至归档仓 platform/studio，新工作台设计见 [studio 交互设计](studio.md)。

目录结构：

- `README.md`：仓库简介；
- `docs/index.md`：三层极简架构方案总览，只保留全局结构与文档导航；
- `docs/user-guide/index.md`：用户指南，完整的使用过程与示例；
- `docs/dev-guide/index.md`：本文件，方案细节与维护任务；
- `src/cli/`：已实现的命令行工程与它的文档（`src/cli/docs/`），见 [CLI 文档](../../src/cli/docs/index.md)；
- `docs/dev-guide/studio.md`：元数据工作台（studio）的交互设计——侧边导航壳、归属原则与三个分区（含范畴维护页），尚未开工；
- `src/lite/`：微信小程序（Taro 4 + React + TS）——首页与标准范畴展示页，照子包惯例带自己的 README 与 CHANGELOG，发布 tag `lite/vX.Y.Z`；构建产物 `dist/` 不入库；
- `src/studio/`：工作台子包——README 指向设计文档，带自己的 CHANGELOG，发布 tag `studio/vX.Y.Z`；
- `src/site/`：对外介绍页（Vite + React + TS）——站点 `meta.cloud.quanttide.com`，发布 tag `site/vX.Y.Z`，其文档见 `src/site/README.md`；
- `src/provider/`：服务端（Go 单二进制 + FC 3.0）——现行只有服务骨架与身份回查（`/healthz`、`/version`、`/me`，经 `api.quanttide.com/qtcloud-meta`），发布 tag `provider/vX.Y.Z`，见 [provider 文档](../../src/provider/README.md)；
- `docs/dev-guide/provider.md` / `docs/api-references/provider.md`：基于 OSS 的主数据与本体整合规格与文件级 API 契约（**草案，未实现**）；
- `docs/dev-guide/cli.md` / `docs/api-references/cli.md`：命令行工程与子命令参考；
- `docs/api-references/studio.md`：只读工作台的数据读面（尚未开工）；
- `manifests/terraform/`：云资源清单（FC、数据桶、站点模块），见 [其 README](../../manifests/terraform/README.md)。

文档用雪花写作法逐层分解：`index.md` 建立对平台的全局想象，过程展开到用户指南，结构与实现细节展开到本文件。新增内容先判断归属，不把细节写回 `index.md`。接手后的阅读顺序：`docs/index.md` → `docs/user-guide/index.md` → 本文件；要上手命令另看 [CLI 用户指南](../../src/cli/docs/user-guide/index.md)。

## 方案细节

### 整体结构

```text
┌─────────────────────────────────────────────┐
│  L3 · 范式层                                │
│  不同方法论的本体如何共存、映射、切换         │
├─────────────────────────────────────────────┤
│  L2 · 本体层                                │
│  定义“世界由什么构成”——实体、属性、关系       │
├─────────────────────────────────────────────┤
│  L1 · 主数据层                              │
│  存实际数据实例，可追溯、可审批、可版本化     │
└─────────────────────────────────────────────┘
         ▲
         │ 本体写入 / 分析读取
         │
┌─────────────────────────────────────────────┐
│  LLM 知识库（驱动引擎）                      │
│  非结构化数据 → 抽取候选 → 对齐现有本体       │
│  → 本体变更（待审批）→ 人类确认 → 写入本体    │
└─────────────────────────────────────────────┘
```

### 核心表结构

L1 主数据三表：实体实例、关系与变更请求，变更请求是人类审批的核心。

```sql
-- 实体实例表
CREATE TABLE entity (
    id TEXT PRIMARY KEY,
    category_id TEXT NOT NULL,        -- 属于哪个范式
    entity_type TEXT NOT NULL,        -- 属于哪个本体类
    data JSON NOT NULL,               -- 实例数据（JSON）
    status TEXT DEFAULT 'draft',      -- draft / active / retired
    version INTEGER DEFAULT 1,
    source TEXT,                      -- 来源（LLM抽取 / 人工 / 系统）
    created_by TEXT,
    approved_by TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 关系表
CREATE TABLE relation (
    id TEXT PRIMARY KEY,
    from_entity TEXT REFERENCES entity(id),
    to_entity TEXT REFERENCES entity(id),
    relation_type TEXT NOT NULL,      -- 本体中定义的关系名
    data JSON,
    status TEXT DEFAULT 'draft',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 变更请求表（人类审批的核心）
CREATE TABLE change_request (
    id TEXT PRIMARY KEY,
    entity_id TEXT,
    action TEXT NOT NULL,             -- create / update / merge / retire
    proposed_data JSON,
    human_edit JSON,                  -- 人类审批时的修正
    risk_level TEXT,                  -- low / medium / high
    decision TEXT DEFAULT 'pending',  -- pending / approved / rejected
    decided_by TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

L3 范式三表：范式注册、范式间映射（函子）与冲突记录，与 L1 同库不同表。

```sql
-- 范式注册表
CREATE TABLE category (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,               -- 如“流程导向”“实体导向”
    methodology TEXT,                 -- process / entity / event / capability
    ontology_file TEXT,               -- 对应本体文件路径
    commitment TEXT,                  -- 本体承诺声明
    status TEXT DEFAULT 'active',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 范式间映射表（函子）
CREATE TABLE category_mapping (
    id TEXT PRIMARY KEY,
    source_category TEXT REFERENCES category(id),
    target_category TEXT REFERENCES category(id),
    mapping_type TEXT,                -- equivalent / weak / perspective_diff
    mapping_rule TEXT,                -- 映射表达式
    confidence REAL,
    approved_by TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- 冲突记录表
CREATE TABLE conflict (
    id TEXT PRIMARY KEY,
    source_category TEXT,
    target_category TEXT,
    assertion_a TEXT,
    assertion_b TEXT,
    conflict_type TEXT,               -- perspective_diff / true_conflict
    resolution TEXT,
    resolved_by TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);
```

### 本体示例

L2 用 Turtle/OWL 文件描述，最小本体示例（自媒体场景）：

```turtle
@prefix : <http://example.org/mdm#> .

:Content a owl:Class ;
    rdfs:label "内容" .

:Account a owl:Class ;
    rdfs:label "账号" .

:Material a owl:Class ;
    rdfs:label "素材" .

:publishedOn a owl:ObjectProperty ;
    rdfs:domain :Content ;
    rdfs:range :Account .

:usesMaterial a owl:ObjectProperty ;
    rdfs:domain :Content ;
    rdfs:range :Material .

:title a owl:DatatypeProperty ;
    rdfs:domain :Content ;
    rdfs:range xsd:string .

:status a owl:DatatypeProperty ;
    rdfs:domain :Content ;
    rdfs:range xsd:string .
```

### 抽取 Prompt

LLM 抽取阶段用本体约束输出，Prompt 模板：

```python
EXTRACT_PROMPT = """
你是一个本体抽取引擎。从文本中抽取候选概念，用于扩充或修订本体。

## 现有本体
{ontology_ttl}

## 当前范式
{category_name}: {category_commitment}

## 输入文本
{raw_text}

## 输出要求
返回 JSON 数组，每个元素格式：
{{
  "candidate_kind": "class / property / relation",
  "label": "候选概念名",
  "definition": "一句话定义",
  "domain": "（property/relation 必填）所属类",
  "range": "（property/relation 必填）取值类型或目标类",
  "matched_existing": "现有本体中对应的概念名，无则 null",
  "confidence": 0.0-1.0,
  "source_span": "原文片段"
}}

只输出 JSON，不要解释。
"""
```

### 技术选型

| 层 | 组件 | 选型 | 说明 |
|:--|:--|:--|:--|
| L1 主数据 | 存储 | SQLite | 单文件，零运维，支持 JSON 字段 |
| L2 本体 | 编辑 | Protégé（设计时） | 设计期编辑本体文件 |
| L2 本体 | 推理校验 | Apache Jena / pySHACL | 本地推理与校验 |
| L3 范式 | 存储 | SQLite（与 L1 同库不同表） | 范式注册、函子映射、冲突记录 |
| LLM 知识库 | 本地 LLM | Ollama + Qwen2.5 / Llama3 | 本地跑，无需联网 |
| LLM 知识库 | 向量检索 | ChromaDB 或 SQLite + sqlite-vec | 存非结构化原文的向量，做语义检索 |
| LLM 知识库 | 编排 | LangChain 或 LlamaIndex | 编排「检索→抽取→对齐→校验→写入本体」流程 |
| 人类确认 | Web UI | FastAPI + 简单 HTML | 审批页面 |
| 事件通知 | — | 本地 SQLite trigger + 轮询 | 本地通知机制 |

全部本地运行，无需 Docker、Kafka、Neo4j、DataHub，一台开发机即可。

### 设计演进

方案从五层收敛为三层：

| 之前的五层方案 | 现在的三层方案 |
|:--|:--|
| L1 数据接入 + L2 事实源 | 合并为 L1 主数据 |
| L3 本体语义 | 保留为 L2 本体 |
| L4 元认知 | 保留为 L3 范式 |
| L5 应用消费 | 简化为人类确认 Web 页 |
| Kafka + Debezium + DataHub + Neo4j | 全部去掉，用 SQLite + Ollama + ChromaDB |

核心保留：范式注册、函子映射、冲突标注、人类确认。

核心砍掉：CDC 事件流、元数据管理平台、图数据库、微服务编排、多级审批引擎。

## 日常维护任务

1. 动笔前读父仓库的 AGENTS.md 与 CONTRIBUTING.md，按《量潮文档格式章程》写作；
1. 改完自查三处：`index.md` 的全局描述、用户指南的过程、本文件的细节是否一致；
1. 在本子模块内提交：先 `git status` 与 `git diff` 核对全量变更，只提交本次相关路径，提交信息用 `docs:` 前缀加中文说明；
1. 推送子模块时若处于分离头指针，用 `git push origin HEAD:main`；
1. 回父仓库 `domains/quanttide-meta` 更新子模块指针并提交推送，需要时逐层向上传递到根仓库。
