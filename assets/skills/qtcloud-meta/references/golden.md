# 黄金记录：校验与提交

两个不同对象，别混：

| | 待判数据 | 黄金记录 |
|---|---|---|
| 是什么 | 要交给元云准入的一份数据 | 过了准入后的事实，带稳定锚点 |
| 形状 | `{source_sys, source_id, data}` | `mdm_id` + 本体属性 + `sources[]` + `updated_at` |
| 在哪用 | `golden create` 的输入 | `golden validate` 的输入；由服务端生成 |

## 命令

```bash
qtcloud-meta golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--format md|json] [--out <路径>] [--strict]
qtcloud-meta golden create <待判数据.json...> --entity <slug> --domain <domain>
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

### 输出与退出码

成功逐条打印 `{标签}：{mdm_id}：{created|merged}`（标签如 `./pending/category.json[0]`），最后一行：

```text
汇总：共 2 条，成功 2（created 1，merged 1），失败 0
```

失败逐条打印 `{标签}：失败：HTTP <状态码>：<code>：<message>`，其余条目仍继续提交；任一条失败则 stderr 打 `错误：有 F 条黄金记录提交失败`、退出码 1。全部成功退出码 0。

### 服务端返回什么

| 返回 | 含义 | 处置 |
|---|---|---|
| 201 `action=created` | 新事实建立，拿到新 `mdm_id` | 记录锚点 |
| 201 `action=merged` | 按识别字段判同并合并进已有黄金记录 | 记录锚点 |
| 400 `validation_failed` | 外壳或 `data` 没过本体校验，未落对象 | 按 `message` 改数据重提 |
| 422 `quarantined` | 冲突，进了隔离区（带原因） | 按 `message` 修正后重提；该条不算成功 |
| 401 `authorization_required` / `token_revoked` / `token_expired` | 令牌问题 | `qtcloud-auth login` 重签后重跑 |
| 502 `auth_upstream_unavailable` | 身份云上游故障 | 稍后重试 |
| 404 `not_found` | 域或本体不存在 | 用 `ontology list` 核对域与 slug |

提交后的校验、判同 / 合并、进隔离与索引都由服务端完成，客户端只逐条提交并转报结果。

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

`golden validate` 只读本地文件，不提交、不联网；按本体逐条核：

1. `mdm_id`：必填，形如 `MDM-<1–2位大写字母>-<6位数字>`（`^MDM-[A-Z]{1,2}-[0-9]{6}$`）。
2. 属性字段：与 `mdm_id` / `sources` / `updated_at` 同层；核必填、类型（`string` / `enum` / `list`；`list` 须非空字符串数组）、枚举 `values`、`pattern`、识别字段与两类约束（空值含缺失、空白字符串、空数组）。
3. `sources[]`：必填非空数组；每项对象，`sys` / `id` 必填且只允许 `[A-Za-z0-9_-]+`，`synced_at` 必填且 RFC3339 形。
4. `updated_at`：必填且 RFC3339 形。
5. 本体来源：默认 `examples/ontology/category.yaml`（当前目录向上找 `examples/ontology/`，找不到回落内置快照）；用 `--ontology <本体.yaml>` 指定别的本体。本体会先按同一子集自检，不合规直接报错（先跑 `ontology validate` 查）。

> 要校 `pay` 域的黄金记录：先用 `ontology get order --domain pay > order.yaml` 把该本体拉到本地，再 `golden validate rec.json --ontology order.yaml`。

- 不合规是报告事实，默认退出码 0；`--strict` 才非零。
- 文件读不到、目录无 `.json`、本体不合规、记录为空：命令错误，退出码 1。
- 校验报告逐份给合规/不合规与逐条原因；`--format json` / `--out` 可用。

> **别拿 `golden validate` 校待判数据**：待判数据没有 `mdm_id` / `sources` / `updated_at`，必然报不合规；它的形状按本体属性核对，最终由 `golden create` 在服务端验收。

## 常见错误

| 场景 | 处置 |
|---|---|
| `golden create` 缺 `--domain` 或 `--entity` | 两者都必填；缺时本地报错并列出可用项 |
| 整批 400、message 指向 `source_id` | `source_id` 含非法字符：改用 `[A-Za-z0-9_-]+`，如 `<kind>-<value>` |
| 单条 400 | 按 `message` 修 `data` 字段（缺必填、枚举不在 `values`、`pattern`、`list` 空、约束） |
| 单条 422 `quarantined` | 冲突未过准入；按原因修正后重提 |
| 401 | 令牌过期 / 撤销，重签 `qtcloud-auth login` |
| `golden validate` 报本体不合规 | 先 `ontology validate --strict` 修本体（或改 `--ontology`） |
| 退出码 0 但报告列出不合规 | 不合规是事实报告；加 `--strict` 才非零 |

## 事实源

`docs/api-references/cli.md` 第 9、10、15 节；`src/cli/README.md`；黄金记录字段正本见 `docs/dev-guide/provider.md` 第 5.2 节。
