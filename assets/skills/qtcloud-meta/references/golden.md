# 黄金记录：校验与提交

两个不同对象，别混：

| | 待判数据 | 黄金记录 |
|---|---|---|
| 是什么 | 要交给元云准入的一份数据 | 过了准入后的事实，带稳定锚点 |
| 形状 | `{source_sys, source_id, data}`（可选 `synced_at`） | `mdm_id` + 本体属性 + `sources[]` + `updated_at` |
| 在哪用 | `golden validate --pending`（本地预检）与 `golden create` 的输入 | `golden validate`（默认模式）的输入；由服务端生成，用 `golden list/get` 回读 |

## 命令

```bash
qtcloud-meta golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--pending] [--domain <domain> --entity <slug>] [--format md|json] [--out <路径>] [--strict]
qtcloud-meta golden create <待判数据.json...> --entity <slug> --domain <domain>
qtcloud-meta golden list --entity <slug> --domain <domain> [--limit <N>]
qtcloud-meta golden get <MDM_ID> --entity <slug> --domain <domain>
qtcloud-meta golden index --entity <slug> --domain <domain>
qtcloud-meta mapping get <SOURCE_SYS> <SOURCE_ID> --domain <domain>
qtcloud-meta quarantine list --domain <domain>
qtcloud-meta quarantine get <NAME> --domain <domain>
```

## 待判数据与 `golden create`

每条待判数据是一个 JSON 对象：

```json
{
  "source_sys": "gallery",
  "source_id": "Report",
  "data": {
    "name": "Report",
    "label": "报告",
    "grid": "statement",
    "row": "过去",
    "col": "事件类"
  }
}
```

- `source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+`；中文、空格、`·` 会让整批 400。
- `data` 是按该本体属性写的记录；服务端按本体子集的必填 / 类型 / 枚举 / `pattern` / 通用约束校验，不合规 400 `validation_failed` 不落对象。
- `--entity <slug>` 与 `--domain <domain>` 都必填，决定提交给哪个域的哪份本体；缺任一在本地报错并列出可用域 / slug，不发请求。可用 slug 以 `ontology list --domain <domain>` 为准。
- 输入可传多个文件或一个目录（读目录内全部 `.json`，按文件名排序）；单个文件可以是对象或对象数组。
- 认证：身份云令牌（与 `whoami` 同源）；基址 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）。无令牌直接报错、不发请求。
- 提交前可本地预检：`golden validate <文件> --pending --domain <domain> --entity <slug> --strict`（按待判数据外壳与本体属性、约束逐条校；`--domain/--entity` 只读向服务端取本体，不取令牌）。

### 输出与退出码

成功逐条打印 `{标签}：{mdm_id}：{created|merged}`（标签如 `./pending/category.json[0]`），最后一行：

```text
汇总：共 2 条，成功 2（created 1，merged 1），失败 0
```

失败逐条打印 `{标签}：失败：HTTP <状态码>：<code>：<message>`，其余条目仍继续提交；任一条失败则 stderr 打 `错误：有 F 条黄金记录提交失败`、退出码 1。全部成功退出码 0。

### 服务端返回什么

| 返回 | 含义 | 处置 |
|---|---|---|
| 201 `action=created` | 新事实建立，拿到新 `mdm_id` | 记录锚点；`golden get <mdm_id>` 回读 |
| 201 `action=merged` | 按识别字段判同并合并进已有黄金记录 | 记录锚点；`golden get <mdm_id>` 回读 |
| 400 `validation_failed` | 外壳或 `data` 没过本体校验，未落对象 | 按 `message` 改数据重提（先跑 `golden validate --pending`） |
| 422 `quarantined` | 冲突，进了隔离区（带原因） | `quarantine list/get` 看原文，按 `message` 修正后重提；该条不算成功 |
| 401 `authorization_required` / `token_revoked` / `token_expired` | 令牌问题 | `qtcloud-auth login` 重签后重跑 |
| 502 `auth_upstream_unavailable` | 身份云上游故障 | 稍后重试 |
| 404 `not_found` | 域或本体不存在 | 用 `ontology list` 核对域与 slug |

提交后的校验、判同 / 合并、进隔离与索引都由服务端完成，客户端只逐条提交并转报结果。

## 只读回读：`golden list/get/index`、`mapping get`、`quarantine list/get`

全部只读、免鉴权，参数先本地校验，返回体原样打印（不重排、不裁剪）；网络或 HTTP 非成功退出 1。

| 命令 | 必填参数 | 读什么 |
|---|---|---|
| `golden list --entity <slug> --domain <domain> [--limit <N>]` | `--entity`、`--domain`；`--limit` 为正整数 | 该域该实体的黄金记录数组（`?limit=N` 截断条数） |
| `golden get <MDM_ID> --entity <slug> --domain <domain>` | `mdm_id` 形如 `MDM-<1–2位大写字母>-<6位数字>` | 单条黄金记录原文 |
| `golden index --entity <slug> --domain <domain>` | `--entity`、`--domain` | 倒排索引 JSON 原文 |
| `mapping get <SOURCE_SYS> <SOURCE_ID> --domain <domain>` | 两个位置参数只允许 `[A-Za-z0-9_-]+` | 源 ID 映射 JSON 原文 |
| `quarantine list --domain <domain>` | `--domain` | 隔离区列表原文 |
| `quarantine get <NAME> --domain <domain>` | 名字匹配 `^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$`、不含 `..` | 单个隔离对象原文 |

读不到（域、实体、锚点、映射或隔离项不存在）按服务端 404 `not_found` 打印、退出 1。

## 黄金记录与 `golden validate`

黄金记录示例（`meta` 域 `category`，见 `examples/golden/category.json`）：

```json
{
  "mdm_id": "MDM-F-000001",
  "name": "Report",
  "label": "报告",
  "grid": "statement",
  "row": "过去",
  "col": "事件类",
  "sources": [
    {"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
```

`golden validate` 不提交（默认只读本地文件、不联网；`--domain/--entity` 只读向服务端取本体），按本体逐条核：

1. `mdm_id`：必填，形如 `MDM-<1–2位大写字母>-<6位数字>`（`^MDM-[A-Z]{1,2}-[0-9]{6}$`）。
2. 属性字段：与 `mdm_id` / `sources` / `updated_at` 同层；核必填、类型（`string` / `enum` / `list`；`list` 须非空字符串数组）、枚举 `values`、`pattern`、识别字段与两类约束（空值含缺失、空白字符串、空数组）。
3. `sources[]`：必填非空数组；每项对象，`sys` / `id` 必填且只允许 `[A-Za-z0-9_-]+`，`synced_at` 必填且 RFC3339 形。
4. `updated_at`：必填且 RFC3339 形。
5. 本体来源三选一：
   - 默认 `examples/ontology/category.yaml`（当前目录向上找 `examples/ontology/`，找不到回落内置快照）——**只适用于 `meta/category`**，其它实体/域不要用默认；
   - `--ontology <本体.yaml>` 指定本地本体；
   - `--domain <domain> --entity <slug>`（必须成对给、与 `--ontology` 二选一）：只读向服务端取该域该实体本体当规则（不取令牌）。
   本体都会先按同一子集自检，不合规直接报错（先跑 `ontology validate` 查）。

> 要校 `pay` 域的黄金记录：首选 `--domain pay --entity order`（省下拉到本地）；或 `ontology get order --domain pay > order.yaml` 再 `--ontology order.yaml`。

### `--pending`：校待判数据

- 加上 `--pending` 改校待判数据：报告标题为「待判数据校验报告」；外壳 `source_sys` / `source_id` 必填且只允许 `[A-Za-z0-9_-]+`，`synced_at` 可选且为字符串，`data` 必填且为属性对象；`data` 逐属性校必填、类型、枚举、`pattern`、`list`（不得空数组）、识别字段与两类约束。
- 仍不提交；`--strict` 任一条不合规即退出 1。提交前预检推荐：`golden validate <文件> --pending --domain <domain> --entity <slug> --strict`。

- 不合规是报告事实，默认退出码 0；`--strict` 才非零。
- 文件读不到、目录无 `.json`、本体不合规、记录为空、`--domain/--entity` 不成对或与 `--ontology` 同用：命令错误，退出码 1。
- 校验报告逐份给合规/不合规与逐条原因；`--format json` / `--out` 可用。

> `golden validate` 默认模式不是校待判数据的：待判数据没有 `mdm_id` / `sources` / `updated_at`，不加 `--pending` 必然报不合规；最终验收仍在 `golden create` 服务端。

## 常见错误

| 场景 | 处置 |
|---|---|
| `golden create` 缺 `--domain` 或 `--entity` | 两者都必填；缺时本地报错并列出可用项 |
| 整批 400、message 指向 `source_id` | `source_id` 含非法字符：改用 `[A-Za-z0-9_-]+`，如 `<kind>-<value>` |
| 单条 400 | 按 `message` 修 `data` 字段（缺必填、枚举不在 `values`、`pattern`、`list` 空、约束） |
| 单条 422 `quarantined` | 冲突未过准入；按原因修正后重提 |
| 401 | 令牌过期 / 撤销，重签 `qtcloud-auth login` |
| `golden validate` 报本体不合规 | 先 `ontology validate --strict` 修本体（或改 `--ontology`） |
| 校待判数据报缺 `mdm_id` / `sources` / `updated_at` | 待判数据要加 `--pending`；默认模式只校成型黄金记录 |
| `--domain/--entity` 报错 | 两者成对给，且不能与 `--ontology` 同用 |
| 默认本体报不适用 | 默认只适用于 `meta/category`；其它用 `--domain/--entity` 或 `--ontology` |
| 读命令报参数非法 | `--limit` 须为正整数；`mdm_id` 形如 `MDM-F-000001`；`mapping get` 两参数只允许 `[A-Za-z0-9_-]+`；`quarantine get` 名字须匹配 `^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$` 且不含 `..` |
| 读命令 404 | 用 `ontology list --domain <domain>` 核实体 slug，或 `quarantine list` 核隔离区名字 |
| 退出码 0 但报告列出不合规 | 不合规是事实报告；加 `--strict` 才非零 |

## 事实源

`docs/api-references/cli.md` 第 9、10、15 节；`src/cli/README.md`；黄金记录字段正本见 `docs/dev-guide/provider.md` 第 5.2 节。
