# 范畴主数据 MDM 服务端 API 文档

| 项 | 内容 |
|---|---|
| 文档版本 | v1.4 |
| 对应规格 | 《基于 OSS 的多本体主数据整合 MVP 规格书（精简实现版）》v1.2 |
| API 类型 | REST 风格资源读写口（provider 网关端点），按实体 slug 分片；数据面仍是对象存储对象 |
| 存储基座 | OSS/S3 兼容 |
| 状态 | 已实现（`provider/v0.1.0-beta.6`） |

---

## 1. 定位

**数据面仍是对象存储里的那些对象，REST 是它们之上的读写口。按实体 slug 分片。**

资源名只用原始建模里的五个：`ontology`（本体）、`golden`（黄金记录）、`mapping`（映射）、`quarantine`（隔离区）、`index`（倒排索引）。服务端不新增数据库、消息队列或检索/复杂查询 API；REST 读写口直接读写桶里的既有对象，对象键按实体 slug 派生：

| REST 资源 | 对象存储对象 |
|---|---|
| `ontology`（列举） | `ontology/{slug}.yaml`（元云自举三份：`category`、`ontology`、`golden`） |
| `ontology/{slug}` | `ontology/{slug}.yaml` |
| `golden/{slug}` | `golden/{slug}/{mdm_id}.json`（列举排除 `index.json`） |
| `golden/{slug}/index` | `golden/{slug}/index.json` |
| `mapping` | `mapping/{source_sys}/{source_id}.json` |
| `quarantine` | `quarantine/{原名}_{UTC时间戳}.json` 与 `.error.json` |
| 计数面 | `counter/{slug}_seq.txt` |

写面有两条：`POST /golden/{slug}`（按该实体本体同步完成校验、识别、新建或合并、写映射 / 黄金记录 / 索引 / 计数器）与 `PUT /ontology/{slug}`（整份替换该 slug 的本体对象，写入前按同一套本体子集校验且请求体 `slug` 必须等于路径 `slug`）；`process <slug>` 与 `rebuild-index <slug>` 子命令保留。读面全部公开、免鉴权。

**本体生效时机**：服务端不缓存在进程内的本体快照——`GET /ontology/{slug}`、`GET /golden/{slug}*`、`POST /golden/{slug}` 每次请求按 slug 直接从对象存储读取本体；`process <slug>` 每次运行开始时读取。因此 `PUT /ontology/{slug}` 写成功后，后续请求与下一次 `process` 立即使用新本体，无需重启服务。

---

## 2. 基础约定

### 2.1 Base URL

```text
https://api.quanttide.com/qtcloud-meta
```

所有路径直挂根路径，不带 `/api/v1` 前缀；实体用 `{slug}` 路径段区分（`[a-z][a-z0-9-]*`，对应本体顶层 `slug`）。

### 2.2 编码与时间

- 请求/响应体：`application/json; charset=utf-8`（`GET /ontology/{slug}` 为 `text/yaml; charset=utf-8`；`PUT /ontology/{slug}` 请求体为 YAML 原文，宽容接受 `text/yaml`、`application/yaml` 或纯文本，不强制 Content-Type）；
- 时间：ISO 8601 UTC，如 `2026-12-24T10:00:00Z`；
- `source_sys`、`source_id` 仅允许 `[A-Za-z0-9_-]+`；
- `slug` 仅允许 `[a-z][a-z0-9-]*`，格式非法回 400 `invalid_argument`；
- `mdm_id` 格式：`^MDM-[A-Z]{1,2}-\d{6}$`；默认前缀由本体 `id_prefix` 决定（范畴 `MDM-F-`、本体 `MDM-O-`、黄金记录 `MDM-G-`），后接 6 位序号；
- 隔离对象名：`{原名}_{UTC时间戳}.json` 或 `.error.json`，仅允许 `[A-Za-z0-9._-]`。

### 2.3 认证

| 面 | 口径 |
|---|---|
| 读面（全部 `GET`） | 公开、免鉴权（`/healthz`、`/version`、`/categories*`、`/ontology`、`/ontology/{slug}`、`/golden/{slug}*`、`/mapping/*`、`/quarantine*`） |
| `/me` | 透传 `Authorization` 回查身份云 `/userinfo` |
| 写面 `POST /golden/{slug}`、`PUT /ontology/{slug}` | 必须 `Authorization: Bearer <token>`，回查身份云 `/userinfo` 判人；失败一律按身份云码表回 401（`authorization_required` / `token_revoked` / `token_expired`，带 `WWW-Authenticate` 挑战头）或 502（`auth_upstream_unavailable`） |

不新增自建登录，不发令牌，不自建用户表；身份判定不本地化。

### 2.4 错误响应

统一形状：

```json
{
  "error": {
    "code": "not_found",
    "message": "黄金记录不存在：MDM-F-999999"
  }
}
```

---

## 3. 端点总览

| 方法 | 路径 | 用途 | 成功码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查，响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}` | 200 |
| GET | `/me` | 当前登录人账号信息（Bearer 回查身份云） | 200 |
| GET | `/categories` | 标准范畴全集（`categories.json` 原文） | 200 |
| GET | `/categories/{name}` | 单条范畴 | 200 |
| GET | `/ontology` | 列举全部本体（`slug` / `entity` / `object`） | 200 |
| GET | `/ontology/{slug}` | 该份本体文件原文（YAML） | 200 |
| PUT | `/ontology/{slug}` | 整份替换该 slug 的本体对象（需 Bearer，写前按本体子集校验且 slug 与路径一致） | 200 |
| GET | `/golden/{slug}` | 列举该实体黄金记录（排除 `index.json`），可选 `?limit=` | 200 |
| GET | `/golden/{slug}/{mdm_id}` | 该实体单条黄金记录原文 | 200 |
| GET | `/golden/{slug}/index` | 该实体倒排索引原文 | 200 |
| GET | `/mapping/{source_sys}/{source_id}` | 源 ID 反查 MDM_ID | 200 |
| GET | `/quarantine` | 隔离区列表（含 `.error.json` 的 `rule` / `reason`） | 200 |
| GET | `/quarantine/{name}` | 单个隔离对象原文 | 200 |
| POST | `/golden/{slug}` | 按该实体本体同步写入一条待判数据（需 Bearer） | 201 |

---

## 4. 读端点

读端点全部公开、免鉴权；对象（本体、黄金记录、索引、映射、隔离对象）不存在回 404 `not_found`；存储读/列举失败回 500 `internal_error`，**不伪装成空**。

### 4.1 GET /ontology

列举 `ontology/` 前缀下全部本体，按 `slug` 字典序返回 JSON 数组，每项给 `slug`、`entity`、本体对象键 `object`：

```http
GET /ontology HTTP/1.1
Host: api.quanttide.com
```

```json
[
  {"slug": "category", "entity": "范畴", "object": "ontology/category.yaml"},
  {"slug": "golden", "entity": "黄金记录", "object": "ontology/golden.yaml"},
  {"slug": "ontology", "entity": "本体", "object": "ontology/ontology.yaml"}
]
```

无本体时返回 `[]`；目录中本体对象损坏/不可解析回 500 `internal_error`。

### 4.2 GET /ontology/{slug}

返回该 slug 本体文件原文。

```http
GET /ontology/category HTTP/1.1
Host: api.quanttide.com
```

```http
200 OK
Content-Type: text/yaml; charset=utf-8
```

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

失败：`slug` 格式非法 400 `invalid_argument`；本体文件不存在 404 `not_found`；读失败 500 `internal_error`。写见 5.2 `PUT /ontology/{slug}`。

### 4.3 GET /golden/{slug}

列举该实体黄金记录，按对象键字典序返回 JSON 数组，**排除 `index.json`** 与目录占位对象。可选查询参数 `limit`（正整数）截断条数。

```http
GET /golden/category?limit=2 HTTP/1.1
Host: api.quanttide.com
```

```json
[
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
]
```

无记录时返回空数组 `[]`。`limit` 非正整数回 400 `invalid_argument`；本体不存在 404 `not_found`；列举或读取失败回 500 `internal_error`（损坏对象也报错，不静默跳过）。

### 4.4 GET /golden/{slug}/{mdm_id}

返回该实体单条黄金记录原文。

```http
GET /golden/category/MDM-F-000123 HTTP/1.1
Host: api.quanttide.com
```

```json
{
  "mdm_id": "MDM-F-000123",
  "name": "accounting",
  "label": "财务会计",
  "grid": "statement",
  "sources": [
    {"sys": "crm", "id": "C100", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
```

失败：`slug` 不合法 400 `invalid_argument`；`mdm_id` 不符合 `^MDM-[A-Z]{1,2}-\d{6}$` 回 400 `invalid_argument`（例 `MDM-TOOLONG-000001`）；本体或记录不存在回 404 `not_found`；读失败 500 `internal_error`。

### 4.5 GET /golden/{slug}/index

返回该实体倒排索引原文（识别字段值 → MDM_ID）。

```http
GET /golden/category/index HTTP/1.1
Host: api.quanttide.com
```

```json
{
  "accounting": "MDM-F-000123",
  "management": "MDM-F-000124"
}
```

失败：`slug` 不合法 400；本体或索引不存在 404 `not_found`；读失败 500 `internal_error`。

### 4.6 GET /mapping/{source_sys}/{source_id}

源系统 ID 反查 MDM_ID。

```http
GET /mapping/crm/C100 HTTP/1.1
Host: api.quanttide.com
```

```json
{
  "mdm_id": "MDM-F-000123",
  "source_sys": "crm",
  "source_id": "C100"
}
```

失败：路径段不符合 `[A-Za-z0-9_-]+` 回 400 `invalid_argument`；映射不存在 404 `not_found`；读失败 500 `internal_error`。

### 4.7 GET /quarantine

返回隔离区对象列表，每行带对应 `.error.json` 的 `rule` 与 `reason`。

```http
GET /quarantine HTTP/1.1
Host: api.quanttide.com
```

```json
[
  {
    "name": "api_crm_C100_20261224T100000Z.json",
    "rule": "conflict",
    "reason": "识别字段 name 与黄金记录不一致：已有=\"management\" 新值=\"accounting\"",
    "failed_at": "2026-12-24T10:00:00Z",
    "source_object": "POST /golden/category",
    "source_sys": "crm",
    "source_id": "C100"
  }
]
```

无对象时返回 `[]`。隔离对象存在但对应 `.error.json` 缺失时该行 `rule` / `reason` 为空；列举、读取失败或错误对象损坏回 500 `internal_error`。

### 4.8 GET /quarantine/{name}

返回单个隔离对象原文（数据对象或 `.error.json` 均可）。

```http
GET /quarantine/api_crm_C100_20260701T100000Z.json HTTP/1.1
Host: api.quanttide.com
```

```json
{
  "source_sys": "crm",
  "source_id": "C100",
  "synced_at": "2026-12-24T10:00:00Z",
  "data": {
    "name": "accounting",
    "label": "财务会计",
    "grid": "statement"
  }
}
```

失败：对象名不合法回 400 `invalid_argument`；不存在 404 `not_found`；读失败 500 `internal_error`。

---

## 5. 写端点

### 5.1 POST /golden/{slug}

按该实体本体同步提交一条待判数据：服务端每次按 slug 读 `ontology/{slug}.yaml`，先按本体与必需字段/格式校验，通过后用与 `process <slug>` 相同的处理逻辑（同一份 `internal/mdm` 代码）同步完成识别 → 新建或合并 → 写 `mapping` / `golden/{slug}/{mdm_id}.json` / `golden/{slug}/index.json` / `counter/{slug}_seq.txt`；冲突等无法判定归属的情况写入隔离区（数据对象 + `.error.json`）。

请求头：

```http
Authorization: Bearer <token>
Content-Type: application/json
```

请求体字段（外壳同规格第 5.1 节）：

| 字段 | 类型 | 必填 | 说明 |
|---|---|---|---|
| `source_sys` | string | 是 | 源系统标识，`[A-Za-z0-9_-]+` |
| `source_id` | string | 是 | 源系统内 ID，`[A-Za-z0-9_-]+` |
| `synced_at` | string | 否 | 源同步时间，UTC；缺省取当前时间 |
| `data` | object | 是 | 属性对象；属性类型 `string` / `enum` / `list`（字符串数组、元素非空），按本体约束校验 |

请求体示例（`category`）：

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

`list` 类型示例（`golden` 本体）：

```json
{
  "source_sys": "crm",
  "source_id": "G1",
  "synced_at": "2026-12-24T10:00:00Z",
  "data": {
    "mdm_id": "MDM-G-000001",
    "entity": "范畴",
    "sources": ["crm:C100"],
    "updated_at": "2026-12-24T10:00:00Z"
  }
}
```

**新建或合并（201 Created）**

```json
{
  "mdm_id": "MDM-F-000001",
  "action": "created"
}
```

`action` 取值：`created`（新建，取号并写 `mapping` / 黄金记录 / `index` / `counter`）或 `merged`（识别字段命中或同源同 ID 幂等重投，合并不新增 `mdm_id`）。`mdm_id` 前缀取该份本体 `id_prefix`（范畴 `MDM-F-`、本体 `MDM-O-`、黄金记录 `MDM-G-`）。

**校验失败（400 validation_failed）**

外壳字段缺失/格式非法、非法 JSON、data 属性违反本体（必填 / 类型 / 枚举 / 正则 / list / 通用约束 `X 不可为空` 与 `enum=值 时 X 必填`）都回 400，**不落任何主数据对象**；`message` 写明规则与原因，形如：

```json
{
  "error": {
    "code": "validation_failed",
    "message": "constraint：grid=ungridded 时 role 必填"
  }
}
```

**本体不存在（404 not_found）**

该 slug 没有本体对象时回 404 `not_found`，不落任何对象。

**冲突进隔离（422 quarantined）**

通过校验但无法判定归属（如 `source_sys + source_id` 的映射与识别字段冲突、索引指向的黄金记录不一致等）时，写入 `quarantine/api_{source_sys}_{source_id}_{UTC时间戳}.json` 与 `.error.json`，回 422：

```json
{
  "error": {
    "code": "quarantined",
    "message": "conflict：识别字段 name 与黄金记录不一致：已有=\"management\" 新值=\"accounting\""
  }
}
```

**状态码语义汇总**

| HTTP | code | 含义 |
|---|---|---|
| 201 | — | 已处理：`created` 或 `merged` |
| 400 | `validation_failed` / `invalid_argument` | 外壳或本体校验不过，未写主数据对象；`slug`/参数非法 |
| 401 | `authorization_required` / `token_revoked` / `token_expired` | 缺令牌或令牌无效/撤销/过期（带 `WWW-Authenticate`） |
| 404 | `not_found` | 该 slug 本体不存在 |
| 422 | `quarantined` | 冲突进隔离区，已写隔离对象与 `.error.json` |
| 500 | `internal_error` | 存储/本体/索引故障，未伪装成功 |
| 502 | `auth_upstream_unavailable` | 身份云不可用 |

### 5.2 PUT /ontology/{slug}

整份替换该 slug 的本体对象（`ontology/{slug}.yaml`）。写入前用与启动、`process <slug>`、`POST /golden/{slug}` 相同的 `internal/ontology` 固定子集解析与校验，且请求体 `slug` 必须等于路径 `slug`；不合规**不覆盖**已有本体。

请求头：

```http
Authorization: Bearer <token>
Content-Type: text/yaml
```

`Content-Type` 宽容接受：`text/yaml`、`application/yaml` 或纯文本均可，缺省也不拦；请求体即本体 YAML 原文（UTF-8），上限 1 MiB。

请求体示例（`category`）：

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

**成功（200 OK）**

```json
{
  "object": "ontology/category.yaml"
}
```

对象键取路径 `slug` + 配置 `ontology_prefix`（默认 `ontology/`）。写入成功后，后续 `GET /ontology/{slug}`、`POST /golden/{slug}` 立即读到新本体（服务端不缓存本体，每次请求重读），`process <slug>` 下次运行也直接读取新本体，无需重启。向新 slug 写入合规本体即新建该实体本体对象。

**校验失败（400 validation_failed）**

任何一条本体子集规则不过、请求体 `slug` 与路径不一致、空请求体或非 YAML 都回 400，**不覆盖已有本体**；`message` 写明哪条规则不过，形如：

```json
{
  "error": {
    "code": "validation_failed",
    "message": "本体无效：缺少 entity"
  }
}
```

**状态码语义汇总**

| HTTP | code | 含义 |
|---|---|---|
| 200 | — | 已覆盖写本体对象，返回 `{"object":"<ontology_key>"}` |
| 400 | `validation_failed` / `invalid_argument` | 本体子集校验不过 / slug 不一致 / 空请求体 / 非 YAML / slug 非法，未覆盖旧本体 |
| 401 | `authorization_required` / `token_revoked` / `token_expired` | 缺令牌或令牌无效/撤销/过期（带 `WWW-Authenticate`） |
| 413 | `payload_too_large` | 请求体超过 1 MiB，未覆盖旧本体 |
| 500 | `internal_error` | 存储写失败或身份服务未配置，未伪装成功 |
| 502 | `auth_upstream_unavailable` | 身份云不可用 |

---

## 6. 错误码表

错误体统一 `{"error":{"code","message"}}`。

| HTTP | code | 场景 |
|---|---|---|
| 400 | `invalid_argument` | 路径参数/查询参数格式非法（`slug`、`mdm_id`、`source_sys`/`source_id`、`limit`、隔离对象名） |
| 400 | `validation_failed` | `POST /golden/{slug}` 请求体外壳或本体数据校验不过；`PUT /ontology/{slug}` 本体子集校验不过 / slug 与路径不一致 / 空体 / 非 YAML |
| 401 | `authorization_required` | 缺 `Authorization` 或令牌无效（带 `WWW-Authenticate`） |
| 401 | `token_revoked` | 令牌已撤销（带 `WWW-Authenticate`） |
| 401 | `token_expired` | 令牌已过期（带 `WWW-Authenticate`） |
| 404 | `not_found` | 资源对象不存在（本体、黄金记录、索引、映射、隔离对象、范畴） |
| 413 | `payload_too_large` | `PUT /ontology/{slug}` 请求体超过 1 MiB，未覆盖旧本体 |
| 422 | `quarantined` | `POST /golden/{slug}` 校验通过但冲突，已进隔离区 |
| 500 | `internal_error` | 存储读写/列举失败、本体或索引损坏等内部故障 |
| 502 | `auth_upstream_unavailable` | 身份云不可用或上游响应异常 |

---

## 7. 与规格的一致性声明

- REST 读写口建立在对象存储既有对象之上，并按实体 slug 分片：`ontology/{slug}.yaml`、`golden/{slug}/{index.json,{mdm_id}.json}`、`mapping/{source_sys}/{source_id}.json`、`counter/{slug}_seq.txt`、`quarantine/`；不新增数据库、消息队列或第二套存储；
- 资源名只用 `ontology` / `golden` / `mapping` / `quarantine` / `index`；
- 读面公开、免鉴权；写面有 `POST /golden/{slug}` 与 `PUT /ontology/{slug}`，按身份云回查判人；每次请求按 slug 读本体、不缓存进程内；
- 本体子集含顶层 `slug`（`[a-z][a-z0-9-]*`）、`entity`（非空即可）、`id_prefix`（`^MDM-[A-Z]{1,2}-$`）、`identity`、属性 `type`（`string`/`enum`/`list`，`list` 不写 `values`）、通用两类 `constraints`；`PUT /ontology/{slug}` 写入前与消费侧同一口径校验（同一份 `internal/ontology` 代码），不合规 400 且不覆盖旧本体；
- 写面校验与 `process <slug>` 消费侧同一口径（同一份本体解析与校验代码），`POST /golden/{slug}` 与 `process <slug>` 共用同一份 `internal/mdm` 识别、新建、合并、写序逻辑；`mdm_id` 使用该份本体 `id_prefix` + 6 位序号，格式 `^MDM-[A-Z]{1,2}-\d{6}$`；
- 不提供检索/复杂查询 API、在线索引重建 API、隔离区重放 API、处理触发 API；索引重建仍走离线 `rebuild-index <slug>`；
- 读失败一律报错不伪装空；`file` 与 `oss` 两驱动同形；对象前缀仍走 `internal/config` 三段式配置（`ontology_prefix`、`golden_prefix`、`mapping_prefix`、`counter_prefix`、`inbox_prefix`、`quarantine_prefix`）。
