# 基于 OSS 的多本体主数据整合 MVP 规格书（精简实现版）

| 项 | 内容 |
|---|---|
| 文档版本 | v1.2（多本体 / 按实体 slug 分片） |
| 状态 | 已实现（`provider/v0.1.0-beta.6`）——第 11 节验收项由测试与本地真实链路复核 |
| 适用范围 | 元云自举多主数据域（范畴、本体、黄金记录三份本体）的 MDM + 本体整合最小实现 |
| 存储基座 | 对象存储（OSS/S3 兼容） |
| 相对 v1.0 | 保留双闭环核心；后置 CAS/If-Match、通用表达式引擎、关系解析、在线重建、查询 API；v1.2 起多本体按 slug 分片，约束为两类通用语法、类型含 list |

—

## 1. 概述

### 1.1 目标

以纯对象存储为唯一持久化基座，实现元云多实体主数据的最小 MDM 闭环：

- 单一可信数据：黄金记录 + 倒排索引 + 源 ID 映射；
- 单一可信语义：每份 `ontology/{slug}.yaml` 同时承载 slug、实体概念、识别规则、锚点前缀与属性约束；
- 自举本体：元云先把自己的「范畴」「本体」「黄金记录」三份本体写进系统，`testdata/ontology/` 与 `src/cli/examples/ontology/` 夹具逐字一致；
- 无状态处理：处理函数无状态、可重试、幂等；
- 单消费者串行：MVP 通过串行消费规避并发写冲突。

### 1.2 非目标

明确不做：

- 不部署关系型 / NoSQL / 图数据库；
- 不引入 OWL 推理机、SPARQL、知识图谱；
- 不做模糊匹配、相似度算法；
- 不做实时流式同步、消息队列；
- 不做变更历史、审计日志、质量报表；
- 不做通用约束表达式引擎（约束只支持第 4 节两类语法）；
- 不做 relations 推理；
- 不做在线索引重建；
- 不做检索 / 复杂查询 API（只提供第 8 节的资源读写口）。

### 1.3 设计原则

- 文件即存储：黄金记录、本体、映射、索引全部为 OSS 对象；
- 本体驱动：识别与校验读取同一份本体文件；每次请求按 slug 重读、不缓存进程内；
- 克制实现：只解析固定本体子集；
- 按实体 slug 分片：本体键、黄金记录前缀、计数器键都由 slug 派生；
- 串行优先：单消费者串行处理，暂不实现条件写并发控制；
- 幂等可重试：以 source_sys + source_id 和识别字段判重。

—

## 2. 术语

| 术语 | 定义 |
|---|---|
| 黄金记录 | 清洗合并后的唯一权威记录（按实体 slug 分片） |
| MDM_ID | 全局唯一主数据锚点，格式 `^MDM-[A-Z]{1,2}-\d{6}$`；前缀取该份本体的 `id_prefix`（如 `MDM-F-`、`MDM-O-`、`MDM-G-`）后接 6 位序号 |
| 本体文件 | `ontology/{slug}.yaml`，描述 slug、实体、锚点前缀、识别规则、属性约束 |
| 实体 slug | 本体 `slug`，仅允许 `[a-z][a-z0-9-]*`；决定对象键与路由路径段（如 `category`、`ontology`、`golden`） |
| 倒排索引 | `golden/{slug}/index.json`，识别字段值 → MDM_ID |
| inbox | 待接入原始数据落地目录 |
| quarantine | 校验失败或冲突的隔离区 |
| 幂等键 | `source_sys` + `source_id` |
| 识别字段 | 本体 `identity.by` 指定字段（范畴为 `name`，本体为 `name`，黄金记录为 `mdm_id`） |

—

## 3. 存储结构

```text
oss://{bucket}/
├── ontology/
│   ├── category.yaml                  # 范畴本体（slug: category, id_prefix: MDM-F-）
│   ├── ontology.yaml                  # 本体本体（slug: ontology, id_prefix: MDM-O-）
│   └── golden.yaml                    # 黄金记录本体（slug: golden, id_prefix: MDM-G-）
├── golden/
│   └── {slug}/
│       ├── index.json
│       └── {mdm_id}.json
├── mapping/
│   └── {source_sys}/
│       └── {source_id}.json
├── counter/
│   └── {slug}_seq.txt
├── inbox/
│   └── *.json
└── quarantine/
    ├── {原名}_{UTC时间戳}.json
    └── {原名}_{UTC时间戳}.error.json
```

### 3.1 目录职责

| 路径 | 职责 | 读写方 |
|---|---|---|
| ontology/ | 各实体语义与规则唯一来源，文件名为 `{slug}.yaml` | 人工或 `PUT /ontology/{slug}` 维护；处理函数只读 |
| golden/{slug}/ | 该实体黄金记录与索引 | 处理函数读写 |
| mapping/ | 源 ID → MDM_ID 映射 | 处理函数读写 |
| counter/ | 各实体 MDM_ID 自增序号，键 `{slug}_seq.txt` | 处理函数读写 |
| inbox/ | 原始数据投递区 | 上游直写（写前按第 5.1 节外壳与第 4 节本体校验）；处理函数消费后删除 |
| quarantine/ | 异常隔离 | 处理函数写；人工处理 |

---

## 4. 本体文件规范

文件：`ontology/{slug}.yaml`。元云自举三份正本见 `src/cli/examples/ontology/`，provider 夹具在 `src/provider/testdata/ontology/`（逐字一致）。

范畴本体示例（`category.yaml`）：

```yaml
slug: category
entity: 范畴
identity: {by: name, on_conflict: quarantine}
id_prefix: MDM-F-
attributes:
  name:  {type: string, required: true, unique: true}
  label: {type: string, required: true}
  grid:  {type: enum, values: [statement, procedural, ungridded]}
  row:   {type: string}
  col:   {type: string}
  role:  {type: string}
constraints:
  - "grid=ungridded 时 role 必填"
  - "label 不可为空"
```

另两份自举本体同子集：`ontology.yaml`（`slug: ontology`、`entity: 本体`、`id_prefix: MDM-O-`）与 `golden.yaml`（`slug: golden`、`entity: 黄金记录`、`id_prefix: MDM-G-`，含 `list` 类型的 `sources` 与 `attributes`/`constraints` 字段）。

### 4.1 解析范围

处理函数只解析以下内容：

- `slug`：必填，仅允许 `[a-z][a-z0-9-]*`；对象键与路径段（`ontology/{slug}.yaml`）；
- `entity`：必填且只要求非空，不限定取值（自举实体为「范畴」「本体」「黄金记录」）；
- `id_prefix`：必填，匹配 `^MDM-[A-Z]{1,2}-$`；新建锚点前缀，后接 6 位序号；
- `identity.by`：必须为 attributes 中 `required: true` 且 `unique: true` 的字段；
- `identity.on_conflict`：仅支持 `quarantine`；
- `attributes.*`：`type` 支持 `string` / `enum` / `list`，以及 `required`、`unique`、`pattern`、`values`；`enum` 必须带 `values`；`list` 只写 `type`，不带 `values`，记录里必须是字符串数组、元素非空；
- `constraints`：支持两类通用语法并解析为规则：
  1. `<属性> 不可为空`（list 值指字符串数组非空）；
  2. `<enum属性>=<取值> 时 <属性> 必填`。

`relations` 保留在 YAML 中，但不解析、不参与计算。

### 4.2 本体有效性

出现以下情况视为本体无效，处理函数停止消费，不移动 inbox 对象；`PUT /ontology/{slug}` 回 400 且不覆盖旧本体：

- 缺 `slug` 或 `slug` 不符合 `[a-z][a-z0-9-]*`；
- 缺 `entity` 或 `entity` 为空；
- 缺 `id_prefix` 或不匹配 `^MDM-[A-Z]{1,2}-$`；
- `identity.by` 缺失，或不是 `required: true` + `unique: true` 字段；
- `identity.on_conflict` 非 `quarantine`；
- 约束语法不合法（不是两类通用写法之一）；
- 约束指向不存在的属性；条件属性不存在或不是 `enum`；条件取值不在枚举 `values` 中；目标属性不存在；
- 属性类型不是 `string` / `enum` / `list`；`enum` 缺 `values`；`list` 写了 `values`。

本体每次请求按 slug 重新读取，不做缓存。本体写入（`PUT /ontology/{slug}`）沿用同一套解析与校验，且请求体 `slug` 必须等于路径 `slug`：不合规回 400 且不覆盖旧本体；写成功后后续请求与下次处理立即使用新本体。

---

## 5. 数据对象规范

### 5.1 inbox 原始对象

```json
{
  "source_sys": "crm",
  "source_id": "C100",
  "synced_at": "2026-12-24T10:00:00Z",
  "data": {
    "name": "accounting",
    "label": "财务会计",
    "grid": "statement",
    "row": "A",
    "col": "1"
  }
}
```

要求：

- `source_sys`、`source_id`、`data` 必填；
- `source_sys`、`source_id` 仅允许 `[A-Za-z0-9_-]+`；
- `data` 为属性对象，按所选 slug 的本体校验（`process <slug>` 指定处理哪份本体）。

对象名由上游按文件级 PUT 自定（建议唯一）；同一 `source_sys` + `source_id` 重复投递按 mapping 判重，不产生重复黄金记录。

### 5.2 黄金记录 `golden/{slug}/{mdm_id}.json`

```json
{
  "mdm_id": "MDM-F-000123",
  "name": "accounting",
  "label": "财务会计",
  "grid": "statement",
  "row": "A",
  "col": "1",
  "sources": [
    {"sys": "crm", "id": "C100", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
```

说明：

- `mdm_id`：全局唯一锚点，前缀取该份本体 `id_prefix` + 6 位序号；
- 属性字段与 `mdm_id`/`sources`/`updated_at` 同层；`list` 类型字段写成字符串数组；
- `sources[]`：按 `sys + id` 去重追加；已存在则更新 `synced_at`；
- `updated_at`：最近更新时间，UTC；
- 可选字段无值时可不写入。

### 5.3 倒排索引 `golden/{slug}/index.json`

```json
{
  "accounting": "MDM-F-000123",
  "management": "MDM-F-000124"
}
```

- 键：识别字段值；
- 值：MDM_ID；
- 单消费者串行更新，不做版本条件写；
- 损坏时停止消费，人工运行 `rebuild-index <slug>`。

### 5.4 映射对象 `mapping/{source_sys}/{source_id}.json`

```json
{
  "mdm_id": "MDM-F-000123",
  "source_sys": "crm",
  "source_id": "C100"
}
```

### 5.5 计数器 `counter/{slug}_seq.txt`

- 纯文本整数；
- 单消费者串行下采用「读整数 → +1 → 写回」；
- 允许因中断产生跳号；
- 生成格式：该份本体 `id_prefix` + 6 位序号，如 `MDM-F-000123`、`MDM-O-000001`、`MDM-G-000002`。

---

## 6. 处理流程

触发方式不限定，可采用 OSS 事件触发或定时轮询；处理侧必须保证单消费者串行。推荐定时列举 `inbox/*.json`，按对象名排序逐个处理；处理前指定实体 slug（`process <slug>`）。

```text
inbox 新对象（处理 slug=S）
  │
  ① 解析 inbox JSON，校验 source_sys/source_id/data
  │      └─ 失败 → quarantine + error，删除 inbox
  │
  ② 载入 ontology/{S}.yaml
  │      └─ 本体无效/不存在 → 停止消费，不移动对象
  │
  ③ 按本体校验 data：
  │     required / type / enum values / pattern / list / 解析出的 constraints
  │      └─ 失败 → quarantine + error，删除 inbox
  │
  ④ 幂等与映射检查：读 mapping/{source_sys}/{source_id}.json
  │
  ├─ mapping 存在：
  │     ├─ 黄金记录存在：
  │     │     ├─ 识别字段一致 → 合并更新
  │     │     └─ 识别字段不一致 → quarantine 冲突
  │     └─ 黄金记录不存在：
  │           └─ 使用 mapping.mdm_id 补建 golden/{S}/ 下黄金记录
  │
  └─ mapping 不存在：
        ├─ 取识别字段值，查 golden/{S}/index.json
        ├─ 命中：读黄金记录 → 合并更新 → 写 mapping
        └─ 未命中：
              → counter/{S}_seq.txt 取号，前缀取本体 id_prefix
              → 写 mapping 占位
              → 写 golden/{S}/{mdm_id}.json
              → 更新 golden/{S}/index.json
  │
  ⑤ 删除 inbox 原对象
```

### 6.1 合并策略

- 识别字段命中即视为同一实体；
- 字段级覆盖：非空新值覆盖旧值，空值不覆盖（list 空数组视为空）；
- `sources[]` 按 `sys + id` 去重追加，已存在则更新 `synced_at`；
- `updated_at` 更新为当前 UTC；
- 无法判定或冲突 → quarantine。

### 6.2 新建记录写序

未命中时采用以下写序，保证中断后可重试修复：

1. `counter/{slug}_seq.txt` 取号，按该份本体 `id_prefix` 生成 mdm_id；
2. 写 `mapping/{source_sys}/{source_id}.json` 占位；
3. 写 `golden/{slug}/{mdm_id}.json`；
4. 更新 `golden/{slug}/index.json`；
5. 删除 inbox 原对象。

若第 2 步后中断，重试时 mapping 已存在但黄金记录不存在，则按 mapping 中的 mdm_id 补建记录。

### 6.3 幂等规则

- 同一 `source_sys` + `source_id` 重复投递：mapping 命中，执行合并，不新增黄金记录；
- mapping 存在但识别字段与黄金记录不一致：隔离；
- mapping 存在且黄金记录不存在：补建，不新取号；
- 重复投递不得产生重复黄金记录。

---

## 7. 并发与一致性

MVP 采用单消费者串行消费 inbox，因此：

| 风险 | 处置 |
|---|---|
| 并发写同一记录/index | 不做条件写；通过单消费者串行规避 |
| index 与记录不同步 | 写序：mapping 占位 → 黄金记录 → index；index 损坏时停止消费，人工重建 |
| 计数器并发 | 不做 CAS；单消费者读改写，允许跳号 |
| 处理中断重试 | 通过 mapping 占位 + 识别字段判重实现幂等 |
| 重复投递 | mapping 判重，不产生重复黄金记录 |

明确后置：If-Match、CAS、分布式锁、多消费者并发。

—

## 8. 接口约定

服务端按 REST 风格提供主数据与本体对象的读写口，**按实体 slug 分片**；数据面仍是第 3 节的对象存储对象，REST 是它们之上的读写口。资源名只用 `ontology`（本体）、`golden`（黄金记录）、`mapping`（映射）、`quarantine`（隔离区）、`index`（倒排索引），不新增数据库、消息队列或检索/复杂查询 API：

| 方法 | 路径 | 用途 | 成功码 |
|---|---|---|---|
| GET | `/ontology` | 列举全部本体（每项 `slug`/`entity`/`object`） | 200 |
| GET | `/ontology/{slug}` | 该份本体文件原文 | 200 |
| PUT | `/ontology/{slug}` | 整份替换该 slug 的本体对象（需 Bearer，写前按本体子集校验且 slug 必须与路径一致） | 200 |
| GET | `/golden/{slug}` | 列举该实体黄金记录（排除 `index.json`），可选 `?limit=` | 200 |
| GET | `/golden/{slug}/{mdm_id}` | 该实体单条黄金记录 | 200 |
| GET | `/golden/{slug}/index` | 该实体倒排索引原文 | 200 |
| GET | `/mapping/{source_sys}/{source_id}` | 映射查询（源 ID 反查 MDM_ID） | 200 |
| GET | `/quarantine` | 隔离区列表（含 `.error.json` 的 `rule`/`reason`） | 200 |
| GET | `/quarantine/{name}` | 单个隔离对象原文 | 200 |
| POST | `/golden/{slug}` | 按该实体本体同步写入一条待判数据（需 Bearer） | 201 |

- 读面全部公开、免鉴权；对象（本体、黄金记录、索引、映射、隔离对象）不存在回 404 `not_found`，存储读写失败回 500 `internal_error`，不伪装成空；错误统一形状 `{"error":{"code","message"}}`。
- 写面 `POST /golden/{slug}` 要 `Authorization: Bearer <token>` 回查身份云 `/userinfo` 判人，失败按身份云码表（401 `authorization_required`/`token_revoked`/`token_expired`，上游故障 502 `auth_upstream_unavailable`）。请求体同第 5.1 节外壳：先按该 slug 本体与外壳校验，不过回 400 `validation_failed`（`message` 写规则与原因、不落对象）；本体不存在回 404 `not_found`；通过后复用 `process` 同一份 `internal/mdm` 逻辑同步完成识别 → 新建或合并 → 写 `mapping`/`golden/{slug}/`/`index`/`counter/{slug}_seq.txt`，新建或合并回 201 `{"mdm_id":"...","action":"created|merged"}`；冲突等无法判定进 `quarantine/` 并写 `.error.json`，回 422 `quarantined`。
- 写面 `PUT /ontology/{slug}` 同样要 `Authorization: Bearer <token>` 回查身份云判人，失败按身份云码表 401/502；请求体为本体 YAML 原文（宽容接受 `text/yaml` / `application/yaml` / 纯文本，上限 1 MiB）：写入前按第 4 节本体子集校验且请求体 `slug` 必须等于路径 `slug`，不合规回 400 `validation_failed`（`message` 写明哪条规则不过）且不覆盖已有本体；合规覆盖写 `ontology/{slug}.yaml` 并回 200 `{"object":"ontology/{slug}.yaml"}`（对象前缀取配置 `ontology_prefix`）；写失败 500 `internal_error`，超限 413 `payload_too_large`。本体不缓存在进程内，PUT 成功后后续 `GET /ontology/{slug}`、`POST /golden/{slug}` 与下次 `process <slug>` 立即使用新本体。
- 对象前缀由 `internal/config` 三段式配置派生（`ontology_prefix`、`golden_prefix`、`mapping_prefix`、`counter_prefix`、`inbox_prefix`、`quarantine_prefix`）；`file` 与 `oss` 两驱动同形；`process <slug>` 与 `rebuild-index <slug>` 子命令保留。

—

## 9. 异常与隔离

以下情况进入 quarantine/：

- inbox JSON 无效；
- `source_sys` / `source_id` / `data` 缺失或格式非法；
- 属性校验失败（必填 / 类型 / 枚举 / 正则 / list）；
- 通用约束失败（不可为空 / 条件必填）；
- 识别字段缺失；
- mapping 与识别字段冲突；
- 同一源 ID 映射到不同实体；
- 其他无法判定归属的情况。

隔离对象命名：

```text
quarantine/{原文件名}_{UTC时间戳}.json
quarantine/{原文件名}_{UTC时间戳}.error.json
```

error.json 示例：

```json
{
  "source_object": "inbox/abc.json",
  "failed_at": "2026-12-24T10:00:00Z",
  "source_sys": "crm",
  "source_id": "C100",
  "rule": "constraint",
  "reason": "label 不可为空"
}
```

隔离后删除 inbox 原对象，避免重复处理。

服务端写入校验与消费侧校验的关系：

- `POST /golden/{slug}` 写面校验：先按同一套口径（第 5.1 节外壳 + 第 4 节该 slug 本体）校验，不过回 400 `validation_failed`（错误体写明规则与原因）且不落任何主数据对象；通过后复用 `process` 的同一份 `internal/mdm` 处理逻辑同步完成识别、新建或合并与写序；冲突等无法判定进 `quarantine/` 并写 `.error.json`，回 422 `quarantined`。
- 对象存储文件级投递（inbox/）由 `process <slug>` 消费侧校验兜底：直接写对象投递的数据全部由消费侧按该份本体重新校验（本体每次处理重读，提交后本体变化、mapping/识别字段冲突等仍会进 quarantine/ 并写 .error.json）。
- 读本体失败或本体缺失/无效时：`POST /golden/{slug}` 本体缺失回 404 `not_found`、本体损坏/读失败回 500 `internal_error`，不伪装成功；`process <slug>` 停止消费、不动 inbox，报错说明哪条不合法。

—

## 10. 治理

| 项 | 约定 |
|---|---|
| 数据负责人 | 1 名，处理隔离区与冲突 |
| 本体维护人 | 1 名，维护 `ontology/{slug}.yaml` 三份自举本体 |
| 校验规则 | 识别字段必填且唯一；属性 type/required/unique/pattern/values/list；约束按本体 `constraints` 两类语法解析执行（不可为空 / 条件必填） |
| 变更频率 | 本体低频（季度级）；数据持续更新 |
| 索引重建 | 数据负责人按需运行 `rebuild-index <slug>` |
| 审计 | 本期不做 |
| 本体写入 | 经 `PUT /ontology/{slug}` 需 Bearer；写入前与消费侧同一套本体子集校验且 slug 必须与路径一致，不合规 400 不覆盖旧本体；超 1 MiB 413；写成功后立即生效（不缓存） |

—

## 11. 验收标准

☑ Bucket 按第 3 节目录结构创建完毕（本体 `ontology/{slug}.yaml`、黄金记录 `golden/{slug}/`、计数器 `counter/{slug}_seq.txt`）；
☑ `testdata/ontology/{category,ontology,golden}.yaml` 三份夹具与 `src/cli/examples/ontology/` 逐字一致，均可解析出 `slug`、`entity`、`id_prefix`、`identity`、`attributes` 与 `constraints` 规则；
☑ 本体子集校验覆盖 `slug` / `entity` 非空 / `id_prefix` 格式、约束语法错、枚举取值不在 values、指向不存在属性、`list` 类型及不带 values；
☑ 合规数据投递 → 生成该 slug 的黄金记录 + index + mapping + counter；
☑ 同识别字段数据投递 → 命中合并，不产生新记录；
☑ 同一 `source_sys` + `source_id` 重复投递 → 不产生重复黄金记录；
☑ 违反必填 / 类型 / 枚举 / pattern / list / 约束 → 进入 quarantine，附 error.json；
☑ `grid=ungridded` 缺 `role`、`label` 为空、list 空数组等通用约束在记录校验与 `POST /golden/{slug}` 中生效；
☑ mapping 与识别字段冲突 → 进入 quarantine；
☑ mapping 占位后中断，重试可补建黄金记录且不新取号；
☑ relations 不参与计算，不影响处理结果；
☑ 服务端按 REST 风格提供按 slug 分片的资源读写口（读面公开：`/ontology`（列举）、`/ontology/{slug}`、`/golden/{slug}`、`/golden/{slug}/{mdm_id}`、`/golden/{slug}/index`、`/mapping/{source_sys}/{source_id}`、`/quarantine`、`/quarantine/{name}`，以及 `/healthz`、`/version`、`/me`、`/categories*`；写面 `POST /golden/{slug}` 与 `PUT /ontology/{slug}` 需 Bearer），数据面仍是对象存储对象；对象缺失 404；不提供检索/复杂查询、在线重建、隔离重放、处理触发 API；
☑ `mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`，默认前缀由本体 `id_prefix` 决定（`MDM-F-` / `MDM-O-` / `MDM-G-`），新建按该份本体前缀 + 6 位序号；
☑ index.json 损坏时停止消费；手工运行 `rebuild-index <slug>` 可从 `golden/{slug}/` 重建；
☑ 处理侧单消费者串行，未使用数据库、消息队列、推理机。

—

## 12. 演进路线（超出 MVP）

- 关系推理：将 relations 升级为正式本体，接入推理机；
- 模糊匹配：补充相似度算法处理无唯一码场景；
- 查询能力：黄金记录同步至 ES/数仓，提供检索与复杂查询；
- 更多自举本体：按同一 slug 机制扩展产品、供应商等实体域；
- 实时同步：接入消息队列实现源系统变更实时入链；
- 并发增强：引入 If-Match/CAS、多消费者锁、在线索引重建。
