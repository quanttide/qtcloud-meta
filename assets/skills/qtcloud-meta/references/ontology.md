# 本体：查、校、写

本体（`ontology`）是元云的尺子：一份 YAML 声明实体、识别字段、锚点前缀、属性与约束。`domain` + `slug` 唯一定位一份本体；`slug` 只在域内唯一。

## 四条命令

```bash
qtcloud-meta ontology list [--domain <domain>]
qtcloud-meta ontology get <slug> --domain <domain>
qtcloud-meta ontology validate <本体.yaml|目录...> [--format md|json] [--out <路径>] [--strict]
qtcloud-meta ontology update <本体.yaml> [--domain <domain>] [--dry-run]
```

| 命令 | 要不要令牌 | 联不联网 | 说明 |
|---|---|---|---|
| `ontology list` | 不要 | 联网（只读） | 不给 `--domain` 列全部域，给 `--domain` 列该域本体 |
| `ontology get` | 不要 | 联网（只读） | `--domain` 必填；打印本体 YAML 原文 |
| `ontology validate` | 不要 | 不联网 | 按本体子集逐项核本地文件或目录（目录读全部 `.yaml` / `.yml`，按文件名排序） |
| `ontology update` | **要**（身份云令牌；`--dry-run` 不要） | 联网（写；`--dry-run` 不联网） | 读文件原文，先在本地按本体子集完整校验，再按文件内 `domain` + `slug` 整份 `PUT` 到服务端 |

### list / get 的输出

`ontology list` 返回 JSON 数组，形如：

```json
[{"domain":"meta","ontologies":["category","golden","ontology"]},
 {"domain":"pay","ontologies":["account","channel","coupon","order","pricing-rule","product","term","transaction","voucher"]}]
```

`ontology list --domain meta` 返回该域每份本体的 slug、实体与对象键：

```json
[{"slug":"category","entity":"范畴","object":"meta/ontology/category.yaml"}, ...]
```

`ontology get category --domain meta` 打印 `category` 本体的 YAML 原文。域或本体不存在按服务端错误打印 `HTTP 404：not_found：…`，退出码 1。读面不发 Bearer。

## 本体 YAML 写法

元云自己的 `meta` 域三份自举本体（`category` / `ontology` / `golden`）可直接用 `ontology get` 读出来当参照。`category` 全文如下：

```yaml
domain: meta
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

## 本体子集（服务端与 `ontology validate` 同一套判据）

1. **`domain`**：必填，匹配 `[a-z][a-z0-9-]*`；与 `slug` 一起唯一定位一份本体（如 `meta/category`、`pay/order`）。不同域可同名。
2. **`slug`**：必填，匹配 `[a-z][a-z0-9-]*`；域内唯一。
3. **`id_prefix`**：必填，匹配 `^MDM-[A-Z]{1,2}-$`（如 `MDM-F-` / `MDM-O-` / `MDM-G-`）；决定新取号前缀。
4. **`entity`**：必填非空字符串（如 `范畴`、`订单`）。
5. **`identity.by`**：必须存在，且指向 `attributes` 里同时 `required: true` 与 `unique: true` 的字段（如 `name`）。
6. **`identity.on_conflict`**：只支持 `quarantine`。
7. **`attributes.*`**：属性定义只认 `type`、`required`、`unique`、`pattern`、`values` 五个键。
   - `type` 只允许 `string` / `enum` / `list`（**没有 number**）。
   - `required` / `unique` 是布尔值。
   - `pattern` 必须能编译成正则。
   - `enum` 必须有非空字符串数组 `values`。
   - `list` 只写 `type: list`，不得带 `values` / `pattern`；记录里的值须为非空字符串数组。
8. **`constraints`**：只认两类语法——
   - `<属性> 不可为空`（list 指数组非空）
   - `<enum属性>=<取值> 时 <属性> 必填`（条件属性须为 enum，取值须在其 `values` 内）
   - 语法不合法、指向不存在的属性、条件属性不是 enum、取值不在 `values` 里，逐条报错。
9. **`relations`**：保留在 YAML 里，不解析、不参与判定。

常见建模口径：

- 金额用整数分：字段名带 `_cents`，`type: string` + `pattern: "^[0-9]+$"`（没有 number 类型）。
- `source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+`；标识用 `<kind>-<value>` 这类 ASCII 形状。
- 允许多个来源的清单用 `type: list`。

## `ontology validate` 报告与退出码

- 逐文件给合规与否、解析出的 `domain` / `slug` / `entity` / `id_prefix` / 识别字段 / 属性 / 约束；不合规项逐条列「规则、字段、原因」。
- 不合规是**报告事实**，默认退出码 0；加 `--strict` 才转退出码 1（报告仍先输出）。
- 文件读不到、YAML 解析失败、目录里没有 `.yaml`：命令错误，退出码 1。
- `--format json` 输出同源 JSON（`results.validated` 等）；`--out <路径>` 写文件、不打 stdout。

## `ontology update`：本地校验 + 整份替换

- 本地先检查：文件可读、非空、顶层有合法 `domain` 与 `slug`、给了 `--domain` 时与文件内一致，再按上述本体子集完整校验；不合规逐条列规则/字段/原因、**不发请求**（跟 `ontology validate` 同一套判据与报告）。
- `--dry-run`：只做本地校验与路由预演，不取令牌、不发请求；通过时打印 `预检通过（未写入）：<domain>/ontology/<slug>.yaml`（不打印 diff）。
- 正式写入：请求把整份 YAML 原文写到该域该 slug 的本体位置；成功 200 打印 `已更新：<domain>/ontology/<slug>.yaml`；服务端仍按同口径验收，不合规 400 `validation_failed`，**不覆盖已有本体**；401 / 502 走身份云码表；没有令牌不发请求。
- 目标是 `domain` + `slug`：`--domain` 可省；给了且与文件内不一致，本地报错、不发请求。

### 写入会立刻改变什么

| 改的部分 | 跟着变的 | 说明 |
|---|---|---|
| `attributes` 与 `constraints` | 后续提交的属性校验 | 不合规的提交回 400；旧黄金记录不自动重算 |
| `identity.by` | 识别、判同/合并、映射与倒排索引 | 换识别字段前先想好旧数据归属；已有记录不自动重算 |
| `identity.on_conflict` | 冲突处理 | 只支持 `quarantine` |
| `id_prefix` | 新取号前缀 | 只影响之后新建的锚点 |
| `entity` | 实体口径 | 必填非空 |
| `relations` | 不影响行为 | 不解析 |

**没有版本历史、没有审批流、没有回滚**：要回滚只能再 `ontology update` 一份旧原文。写入前把当前原文备份，并先 `ontology validate <文件> --strict` 与 `ontology update <文件> --dry-run`。

## 加一个新实体或新域

- 加实体＝加一份本体：写好 YAML → `ontology validate --strict` → `ontology update`。不改服务端代码。
- 域由已存在的本体目录判定；写入该域第一份本体后，它就会出现在 `ontology list` 的域清单里。
- 录入另一朵云（如 `pay`）时：每个实体一份本体，枚举与系统级规则可单独归一份「术语」本体（`term`）承载；先全部 `ontology validate`，再逐份 `ontology update`，然后把术语清单当待判数据用 `golden create --entity term --domain pay` 提交（见 `golden.md`）。本体正本也要落仓（由维护者决定放哪），只写桶不落仓等于没有源。

## 常见错误

| 场景 | 处置 |
|---|---|
| 缺 `--domain`（`ontology get`） | 补 `--domain meta` 或 `--domain pay` |
| 域或 slug 格式不合法 | 只能 `[a-z][a-z0-9-]*` |
| `--domain` 与文件内 `domain` 不一致 | 改文件或改命令行，保持一致 |
| update 本地校验不合规 | 报告列规则/字段/原因，未发请求、未写入；改到合规重跑，或先 `ontology validate <文件> --strict` |
| 想先看会不会通过 | `ontology update <文件> --dry-run`：只预检不取令牌不发请求 |
| 400 `validation_failed`（update） | 按 `message` 修本体；旧本体未被覆盖 |
| `ontology validate` 报不合规但退出 0 | 不合规是报告事实；加 `--strict` 才非零 |
| 401 `token_expired` / `token_revoked` / `authorization_required` | 重签令牌（`qtcloud-auth login`） |
| 502 `auth_upstream_unavailable` | 身份云上游故障，稍后重试 |

## 事实源

`docs/api-references/cli.md` 第 7、8 节；`docs/dev-guide/provider.md` 第 4 节为本体子集正本；现场以 `qtcloud-meta ontology <子命令> --help` 为准。
