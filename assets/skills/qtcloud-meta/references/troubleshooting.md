# 认证与错误处置

## 先分诊

1. **本地报错**（文件不可读、缺 `--domain` / `--entity`、格式不合法、`--domain` 与文件不一致、`ontology update` 本地本体校验不合规、只读命令参数非法、无令牌）：stderr `错误：…`，退出码 1，**没有发请求**——改参数、改本体或补令牌即可。
2. **服务端报错**：输出 `HTTP <状态码>：<code>：<message>`，stderr `错误：…`，退出码 1。按 code 处置（见下表）。
3. **校验报告列了不合规但退出码 0**：这是报告事实，不是命令错误；加 `--strict` 才会非零。`golden create` 例外：任一条提交失败就退出 1。

## 认证

| 项 | 值 |
|---|---|
| 网关基址 | `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta` |
| 凭据文件 | `QTCLOUD_CREDENTIALS`，默认 `~/.config/quanttide/credentials.json` |
| 身份云地址 | `QTCLOUD_AUTH_URL`，默认网关基址的 origin + `/qtcloud-auth`（即 `https://api.quanttide.com/qtcloud-auth`） |
| 凭据节键 | 身份云地址；节里 `token` 形如 `qtpat_…`，另有 `name` / `created_at` |

- 要令牌的命令：`ontology update`（`--dry-run` 不要）、`golden create`、`whoami`。其余命令（`ontology list/get`、`ontology validate`、`golden validate`（含 `--pending` 与 `--domain/--entity`）、`golden list/get/index`、`mapping get`、`quarantine list/get`、`paradigm`、`property`）不需要令牌。
- 取不到令牌：直接报错并指向 `qtcloud-auth login`，**不发请求、不自动登录**。登录后先用 `qtcloud-meta whoami` 验令牌与凭据节键。
- 换网关基址时会连带换凭据节键（因为键按身份云地址分节）；值不一致就取不到令牌。
- 不要把令牌打印、写进仓库或聊天；本技能不处理令牌签发。

## 服务端错误码

| 状态 / code | 含义 | 处置 |
|---|---|---|
| 400 `validation_failed` | 本体或数据没过校验；未落对象、未覆盖旧本体 | 按 `message` 改本体或数据；`ontology update` 与 `golden create` 都会逐条说明规则与原因 |
| 401 `authorization_required` | 没带令牌或令牌无效 | 确认凭据文件有对应节；`qtcloud-auth login` |
| 401 `token_revoked` | 令牌被撤销 | 重签 |
| 401 `token_expired` | 令牌过期 | 重签 |
| 422 `quarantined` | 冲突，进了隔离区 | `quarantine list` / `quarantine get <name>` 看原文，按 `message` 修正后重提；该条不算成功 |
| 404 `not_found` | 域、本体、实体、锚点、映射或隔离项不存在 | `ontology list` / `ontology list --domain` 核对域与 slug；隔离区用 `quarantine list` 核对名字 |
| 502 `auth_upstream_unavailable` | 身份云上游故障 | 稍后重试 |
| 其它非成功状态 | 按服务端错误体打印 | 查 `code` / `message`；没有响应体时如实转报 |

## 本地错误清单

| 场景 | 处置 |
|---|---|
| 缺 `--domain`（`ontology get`、`golden create`、只读命令） | 补 `--domain meta` / `--domain pay` 等，以 `ontology list` 为准 |
| 缺 `--entity`（`golden create`、`golden list/get/index`） | 补 `--entity <slug>`，可用 slug 看 `ontology list --domain <domain>` |
| 域 / slug / `--entity` 格式不合法 | 只能 `[a-z][a-z0-9-]*` |
| `ontology update` 缺 `domain` / 缺 `slug` | 本体顶层必须写 `domain` 与 `slug` |
| `--domain` 与文件内 `domain` 不一致 | 改文件或改命令行，保持一致；不发请求 |
| `ontology update` 本地校验不合规 | 报告列规则/字段/原因；未发请求未写入，改到合规重跑 |
| 想先预演本体写入 | `ontology update <文件> --dry-run`：不取令牌不发请求，通过打印 `预检通过（未写入）：…` |
| `golden validate --domain/--entity` 不成对或与 `--ontology` 同用 | 三者二选一：默认本体、`--ontology <文件>`、`--domain` + `--entity`（成对） |
| `golden list --limit` 非正整数 | 给正整数（截断条数） |
| `golden get <MDM_ID>` 格式不对 | 形如 `MDM-F-000001`（`^MDM-[A-Z]{1,2}-[0-9]{6}$`） |
| `mapping get` 参数非法 | `source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+` |
| `quarantine get` 名字非法 | 匹配 `^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$`，不含 `..` |
| 文件读不到 / 为空（`ontology update`） | 检查路径与内容；文件要非空 |
| 目录里没有 `.yaml`（`ontology validate`）或没有 `.json`（`golden validate` / `golden create`） | 传对文件或目录 |
| `golden validate` 报本体不合规 | 先 `ontology validate <本体.yaml>` 修本体，或换对 `--ontology` / `--domain --entity` |
| `golden validate` 默认模式报缺 `mdm_id` / `sources` / `updated_at` | 校待判数据要加 `--pending` |
| `golden validate` 报「没有可校验的黄金记录」 | 输入为空；待判数据用 `--pending` |
| `ontology validate` 等报告不合规但退出 0 | 加 `--strict` 才非零 |
| `--strict` 命中 | 报告先输出，再退出 1；按报告逐条修 |
| `--format` 不是 `md` / `json` | 只认这两种 |
| `--out` 写文件失败 | 检查路径权限 |

## 常见 400 速查（本体 / 数据）

- 顶层缺 `domain` / `slug` / `id_prefix` / `entity`，或格式不合法。
- `identity.by` 指向的属性没有同时 `required: true` 与 `unique: true`；`on_conflict` 不是 `quarantine`。
- 属性类型写成 `number` / `int` 等（只支持 `string` / `enum` / `list`）；金额口径用 `string` + `pattern` + 整数分。
- `enum` 没写 `values`，或记录值不在 `values`。
- `list` 记录值不是非空字符串数组；`list` 属性在本体里多写了 `values` / `pattern`。
- `pattern` 正则编译不过或值不匹配。
- `constraints` 语法不是两类通用写法，或指向不存在属性 / 非 enum 条件属性 / 不在 `values` 的取值。
- 待判数据 `source_sys` / `source_id` 含非法字符（只允许 `[A-Za-z0-9_-]+`）。
- 待判数据 `data` 缺必填、空字符串、缺识别字段。

## 环境与边界

- `QTCLOUD_META_API_BASE_URL` 可指向本地或测试网关；改它同时影响写口与读面请求地址及凭据节键。
- `QTCLOUD_CREDENTIALS` 可指向别的凭据文件；默认 `~/.config/quanttide/credentials.json`。
- 本技能只走 CLI：不直接读写对象存储、不手写 curl / REST 请求、不改服务端代码、不登记网关、不发版。
- 版本查询：`qtcloud-meta --version` 打印 `qtcloud-meta {版本}`（本技能口径为 `0.1.1-rc.1`）。
