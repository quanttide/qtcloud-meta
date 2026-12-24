---
name: qtcloud-meta
description: 量潮元云命令行 qtcloud-meta 的配套技能：查询域与本体、校验与写入本体、校验与提交黄金记录、出范式内/范式间/属性校准报告。当用户提到 qtcloud-meta、量潮元云、本体、黄金记录、待判数据、提交事实、属性校准、范式分析，或要查/改/校验元云里的定义时使用。
---

# qtcloud-meta（量潮元云命令行）

元云是事实准入层，本体是尺子，黄金记录是过了尺子的事实。这个技能只走 `qtcloud-meta` 命令行的用户面：查、校、改本体，校验与提交待判数据，出分析报告。

## When to Use

- 查元云里有哪些域、哪些本体、某份本体原文：`ontology list` / `ontology get`
- 校验、起草或修改一份本体：`ontology validate` / `ontology update`
- 校验已有黄金记录、提交待判数据：`golden validate` / `golden create`
- 出范式内、范式间、属性校准报告：`paradigm within` / `paradigm between` / `property calibrate`
- 查当前账号：`whoami`

## 先记住五条口径

1. **事实准入层，不是推理引擎**：提交成功不等于事实成立——校验不过 400 `validation_failed` 不落对象，冲突进隔离区 422 `quarantined`；进隔离区的记录当「没过关」看。
2. **本体是尺子**：一份本体声明实体、识别字段、锚点前缀、属性与约束，服务端按它校验后续提交。改本体＝改准入门槛：立即生效、无版本历史、无回滚，旧黄金记录不自动重算。
3. **领域（domain）隔离**：`domain` + `slug` 唯一定位一份本体，`slug` 只在域内唯一。现有两域：`meta`（元云自己：`category`、`ontology`、`golden`）与 `pay`（支付云：`account`、`channel`、`coupon`、`order`、`pricing-rule`、`product`、`term`、`transaction`、`voucher`）。域与本体清单以 `qtcloud-meta ontology list` 的实时输出为准。
4. **写要认人，读公开**：`ontology list` / `ontology get`、所有 `validate`、范式与属性报告都不要令牌（本地报告命令也不联网）；`ontology update`、`golden create`、`whoami` 要身份云令牌。
5. **只出事实，不做裁决**：校验与分析报告只列事实与缺口；改哪边、口径怎么收敛由人决定，不替用户改。

## 边界（不做）

- 不直接读写对象存储、不手写 curl / REST 请求——一律走 CLI。
- 不碰发布、版本号、路线图、网关登记与部署（那是维护者的事）。
- 不替用户登录或签发令牌：没有令牌直接报错，指去 `qtcloud-auth login`。
- 不替用户裁决事实，不编造域、本体或字段；缺信息先问。

## 命令总览

```bash
qtcloud-meta whoami

qtcloud-meta ontology list [--domain <domain>]
qtcloud-meta ontology get <slug> --domain <domain>
qtcloud-meta ontology validate <本体.yaml|目录...> [--format md|json] [--out <路径>] [--strict]
qtcloud-meta ontology update <本体.yaml> [--domain <domain>]

qtcloud-meta golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--format md|json] [--out <路径>] [--strict]
qtcloud-meta golden create <待判数据.json...> --entity <slug> --domain <domain>

qtcloud-meta paradigm within <范式> [--format md|json] [--out <路径>] [--strict]
qtcloud-meta paradigm between <源范式> <目标范式> [--format md|json] [--out <路径>]
qtcloud-meta property calibrate <YAML文件...> [--format md|json] [--out <路径>] [--strict]
```

- 安装：`cargo install qtcloud-meta-cli`，装完得到 `qtcloud-meta`。
- 没有 `--version`；看用法用 `qtcloud-meta --help` 或 `qtcloud-meta <命令> --help`。
- 退出码：0 成功；1 运行错误（含 `--strict` 命中，报告仍先输出）。错误向 stderr 打一行 `错误：…`。

## 认证与基址

| 环境变量 | 默认 | 说明 |
|---|---|---|
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com/qtcloud-meta` | 网关基址 |
| `QTCLOUD_CREDENTIALS` | `~/.config/quanttide/credentials.json` | 共享凭据文件 |
| `QTCLOUD_AUTH_URL` | 网关基址的 origin + `/qtcloud-auth`（默认 `https://api.quanttide.com/qtcloud-auth`） | 身份云地址，决定凭据节键 |

- 凭据文件按身份云地址分节，节里 `token` 形如 `qtpat_…`，另有 `name` / `created_at`。
- 取不到令牌：报错并指向 `qtcloud-auth login`，**不发请求、不自动登录**。先跑 `qtcloud-meta whoami` 验令牌。
- 401：`authorization_required` / `token_revoked` / `token_expired`（重签令牌）；502：`auth_upstream_unavailable`（身份云上游故障，稍后重试）。

## 主流程 A：改一份本体

1. **先看现状**：`ontology list --domain <domain>` 找 slug；`ontology get <slug> --domain <domain>` 把服务端原文拉下来当底稿（改就改这份，别凭记忆重写）。这是读正本的唯一方式。
2. **起草 / 修改 YAML**：顶层 `domain`、`slug`、`entity`、`identity`、`id_prefix`、`attributes`、`constraints` 缺一不可；写法与硬限制见 `references/ontology.md`。
3. **本地校验**：`ontology validate <文件> --strict`（可一次传多份或目录）；改到全部合规再写。
4. **备份旧原文**：第 1 步拉下来的原文留一份在本地。写入是整份替换，没有历史与回滚；回滚只能拿旧原文件再 `ontology update` 一次。
5. **写入**：`ontology update <文件>`（目标路径由文件内 `domain` + `slug` 决定；`--domain` 可省，给了须与文件内一致）。成功打印 `已更新：<domain>/ontology/<slug>.yaml`；服务端不合规回 400 `validation_failed` 且不覆盖旧本体。
6. **读回核对**：`ontology get <slug> --domain <domain>` 与本地文件逐字比对（去首尾空白）。

## 主流程 B：提交待判数据成黄金记录

1. **确认尺子**：`ontology get <slug> --domain <domain>` 读该本体——`identity.by`（识别字段）、`attributes` 的必填 / 类型 / 枚举 / pattern / 约束都在里面。
2. **写待判数据 JSON**：每条 `{"source_sys": "...", "source_id": "...", "data": { ... }}`；`source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+`（中文、空格、`·` 会整批 400）；`data` 按本体属性写。字段见 `references/golden.md`。
3. **提交**：`golden create <文件> --entity <slug> --domain <domain>`（`--entity`、`--domain` 都必填；可传多文件或目录，逐条提交）。逐条输出 `mdm_id` + `created|merged`，末行汇总；**任一条失败退出 1，其余条目仍继续处理**。
4. **按结果处置**：201 `created` / `merged` 即成功；400 `validation_failed` 按 `message` 改数据重提（不落对象）；422 `quarantined` 是该条没过准入、进了隔离区，按原因修正后重提；401 / 502 走认证处置。
5. **核对**：把返回的 `mdm_id` 与提交记录对上。CLI 没有列黄金记录的读命令；要读回别手写 REST 或直连存储，把需求交回用户或维护者。

> `golden validate` 校的是**已成型的黄金记录**（带 `mdm_id` / `sources` / `updated_at`），不是待判数据；别拿它校准备提交的 JSON。待判数据按本体字段核对，最终校验在 `golden create` 的服务端。

## 分析报告（三条纯本地命令）

- `paradigm within <范式>`：范式表立不立得住（装载、定律、结构公理、领域公理、复合与派生）；`--strict` 有公理失败即非零。
- `paradigm between <源> <目标>`：两范式之间怎么翻；缺映射表停在第 4 步生成 change_request（不是错误，退出 0）；无 `--strict`。
- `property calibrate <YAML...>`：字段对标准属性表逐条核，标准外的字段进待收录清单；`--strict` 有失败即非零。
- 三条默认从当前目录向上找 `examples/` 表，找不到回落内置快照（报告装载步写明来源是文件还是快照）；`--format json` / `--out` 通用。详见 `references/analysis.md`。

## 硬限制（最常吃 400 的几条）

- 顶层：`domain`、`slug` 匹配 `[a-z][a-z0-9-]*`；`id_prefix` 匹配 `^MDM-[A-Z]{1,2}-$`；`entity` 非空。
- `identity.by` 必须是 `attributes` 里 `required: true` 且 `unique: true` 的字段；`identity.on_conflict` 只认 `quarantine`。
- 属性类型只有 `string` / `enum` / `list`，**没有 number**：金额用整数分 + `type: string` + `pattern: "^[0-9]+$"`（字段名带 `_cents`）。
- `list` 在本体里只写 `type: list`，记录里的值须为非空字符串数组。
- 约束只认两种语法：`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`；语法不合法、指向不存在的属性、条件属性不是 enum、取值不在 `values` 都 400。
- `mdm_id` 形如 `MDM-<1–2位大写字母>-<6位数字>`；`sources[]` 的 `sys` / `id` 只允许 `[A-Za-z0-9_-]+`，`synced_at` 与 `updated_at` 是 RFC3339。
- `golden create` 缺 `--entity` / `--domain` 或格式非法、`ontology get` 缺 `--domain`、`ontology list` / `get` 域或 slug 非法——都在本地报错、不发请求。

## 收尾自答

- 写的本体过了 `ontology validate --strict` 吗？写后 `ontology get` 与本地文件逐字一致吗？旧原文备份了吗？
- 提交结果逐条对上了吗（`created` / `merged` / 失败原因）？失败条目改完重提了吗？
- 报告只出事实、没有替用户下结论吗？

## 事实源

- 命令、字段、报告、错误码以 `docs/api-references/cli.md` 与 `src/cli/README.md` 为准；本技能按 CLI `0.1.1`（当前 `0.1.1-beta.1`，领域隔离）写，现场以 `qtcloud-meta <命令> --help` 为准。
- 深入写法：`references/ontology.md`（本体规范与改本体）、`references/golden.md`（待判数据与黄金记录）、`references/analysis.md`（分析报告）、`references/troubleshooting.md`（认证与错误处置）。
