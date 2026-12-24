命令行接口参考（cli）

项 内容
端位 cli（命令名 `qtcloud-meta`，包名 `qtcloud-meta-cli`）
状态 已实现并发布 0.1.1-beta.1（领域隔离：元云自己的域名是 `meta`，支付云是 `pay`）；四条分析/本体校验命令，外加本体写入/读列表/读原文 `ontology update` / `ontology list` / `ontology get`、黄金记录校验/提交/只读 `golden validate` / `golden create` / `golden list` / `golden get` / `golden index`、映射与隔离区只读 `mapping get` / `quarantine list` / `quarantine get`、`whoami` 账号查询与 `--version` 版本查询可用；提交后的校验、合并、进隔离与索引和服务端本体校验都在服务端完成
接口类型 本地命令行；分析与 `golden validate` 默认纯本地计算，`golden validate --domain/--entity` 只读向服务端取本体，`--pending` 校待判数据外壳；`golden create` 按域与实体 slug 逐条 `POST` 网关 `/domains/{domain}/golden/{slug}` 提交待判数据；`ontology update` 先在本地按本体子集校验（`--dry-run` 只预检不取令牌不发请求），再按文件内 `domain` + `slug` 把本体原文整份 `PUT` 到网关 `/domains/{domain}/ontology/{slug}`；只读命令 `ontology list` / `ontology get`、`golden list` / `golden get` / `golden index`、`mapping get`、`quarantine list` / `quarantine get` 查网关对应读口；`whoami` 只读查网关 `/me`；`--version` 打印包版本
事实源 `src/cli/src/main.rs`、`src/cli/src/{golden,golden_create,golden_read,mapping_read,quarantine_read,ontology_update,ontology_read,whoami}.rs` 与 `src/cli/src/paradigm/` 代码、`fixtures/conformance/` 共享夹具；详细篇见 `src/cli/docs/`（现行细节篇，均标 `clarifying` 过程稿）
对应开发指南 [dev-guide/cli.md](../dev-guide/cli.md)

本文按同目录 `provider.md` 的形状写：基础约定、子命令表、输入格式、报告字段、开关语义与错误表。包内 `src/cli/docs/api-references/index.md` 与 `src/cli/docs/user-guide/` 是现行用法篇；两边不一致时以 `src/cli/src/` 代码为准。

—

1. 定位与边界

· 纯本地计算：分析命令与 `golden validate`（不给 `--domain/--entity` 时）只读本地 YAML 表（或编译进二进制的内置快照）与命令行给出的文件，不请求 provider、不联网、不调 LLM；`golden validate --domain/--entity` 只读向服务端取本体当规则。
· 只出事实不做裁决：分析与校验命令不写任何表，只出报告；判断由拿报告的一侧做。
· 资源名只认本体、黄金记录这类原始建模资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`）；CRUD 动作词用 REST 五词 `list` / `get` / `create` / `update` / `delete`，非 CRUD 的处理保留原动词（`validate`、`within`、`between`、`calibrate`）。
· 黄金记录校验：`golden validate` 默认只读本地成型黄金记录 JSON 与本体，按 `docs/dev-guide/provider.md` 第 5.2 节与第 4 节逐条校验，不提交、不联网、不写对象存储；加 `--pending` 时改按待判数据外壳（`source_sys` / `source_id` / 可选 `synced_at` / `data`）与本体属性、约束逐条校，仍不提交。
· 黄金记录提交：`golden create` 读本地待判数据 JSON（`source_sys` / `source_id` / `data`），按 `--domain <domain>` 与 `--entity <slug>` 逐条 `POST <基址>/domains/{domain}/golden/{slug}` 带身份云令牌，逐条打印服务端结果（`mdm_id` + `created` / `merged`）并汇总。**提交后处理在服务端完成**：校验不过回 400，合并与进隔离（隔离区记录的来源与原因）由 provider 定义，客户端只转发与汇总。
· 资源只读：`golden list/get/index`、`mapping get`、`quarantine list/get` 走 provider 域段公开读口并原样打印返回体，只读免鉴权；补齐写口回读与隔离区查看。
· 账号查询：`whoami` 按量潮凭据惯例从共享凭据文件取令牌，只读 `GET <基址>/me` 打印账号 JSON；不做登录、不自动签发令牌。
· 本体写入：`ontology update <本体.yaml>` 读本地文件原文并先在本地按本体子集校验（不合规不发请求），再按文件内 `domain` + `slug` 整份 `PUT <基址>/domains/{domain}/ontology/{slug}` 带身份云令牌；合规 200 整份替换服务端本体，不合规 400 `validation_failed` 且不覆盖；`--dry-run` 只做本地校验与路由预演，不取令牌、不发请求。
· 已实现命令面：`paradigm within` / `paradigm between`、`property calibrate`、`ontology validate` / `update` / `list` / `get`、`golden validate` / `create` / `list` / `get` / `index`、`mapping get`、`quarantine list` / `get`、`whoami` 与 `--version`。
· 未实现（照实注明）：本体写入只有整份替换（没有逐条录入、差分更新与审批流，`--dry-run` 只做本地预检不出 diff）；`between` 拆成 `unify` / `interface` 两个子命令的设计；对接型（函子校验）；`between` 的结构校验。
· 表装载：从当前目录向上最多 8 级找 `examples/paradigm/`、`examples/between/`、`examples/property/`，找到读文件，找不到回落内置快照；给 `--examples-dir <目录>` 时只在指定目录下找（兼容 `<目录>/examples/...` 与 `<目录>/...` 两种写法），不再向上搜索；报告装载步注明来源（`文件 <路径>` 或 `内置快照（...未找到表目录）`）。

—

2. 基础约定

2.1 安装与执行

```bash
cargo install qtcloud-meta-cli
```

装完得到 `qtcloud-meta` 二进制（`[[bin]] name = "qtcloud-meta"`，入口 `src/main.rs`）。

从源码运行（在 `src/cli` 目录）：

```bash
cargo run -- paradigm within qtcloud-work-cli
```

2.2 调用形式

```bash
qtcloud-meta paradigm within  <范式>                 [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
qtcloud-meta paradigm between <源范式> <目标范式>     [--format md|json] [--out <路径>] [--examples-dir <目录>]
qtcloud-meta property calibrate <YAML文件...>        [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
qtcloud-meta ontology validate <本体文件...>         [--format md|json] [--out <路径>] [--strict]
qtcloud-meta ontology update   <本体文件> [--domain <domain>] [--dry-run]
qtcloud-meta ontology list     [--domain <domain>]
qtcloud-meta ontology get      <slug> --domain <domain>
qtcloud-meta golden validate <文件...> [--ontology <本体.yaml>] [--pending] [--domain <domain> --entity <slug>] [--format md|json] [--out <路径>] [--strict]
qtcloud-meta golden create <待判数据.json...> --entity <slug> --domain <domain>
qtcloud-meta golden list       --entity <slug> --domain <domain> [--limit <N>]
qtcloud-meta golden get        <MDM_ID> --entity <slug> --domain <domain>
qtcloud-meta golden index      --entity <slug> --domain <domain>
qtcloud-meta mapping get       <SOURCE_SYS> <SOURCE_ID> --domain <domain>
qtcloud-meta quarantine list   --domain <domain>
qtcloud-meta quarantine get    <NAME> --domain <domain>
qtcloud-meta whoami
qtcloud-meta --version
```

2.3 输出与退出码

· 标准输出：分析/校验命令成功时把报告打印到 stdout（Markdown 或 JSON）；`--out` 给路径时把报告文本写入文件、不打 stdout。`golden create` 逐条打印提交结果并打印汇总。`ontology update` 成功时打印 `已更新：{object}`，`--dry-run` 打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml`。`ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get` 原样打印服务端返回内容。`whoami` 成功时打印服务端返回的账号 JSON。`--version` 打印 `qtcloud-meta {版本}`。
· 错误输出：运行错误向 stderr 打一行「错误：{message}」。
· 退出码：`0` 成功；`1` 运行错误（含未注册范式、格式未知、读写失败、`--strict` 命中失败、`golden create` 缺 `--entity` / 缺 `--domain` 或任一条提交失败、`ontology update` 文件不可读/为空/缺 domain/缺 slug / 本地本体不合规 / `--domain` 与文件不一致或 HTTP 非成功状态、`golden validate` 待判数据或本体不合法/取本体失败、只读命令缺必填参数/参数非法或 HTTP 非成功状态、`whoami` 取令牌失败或 HTTP 非成功状态）；参数缺失或未知参数由 clap 自行报错退出（非 0）。
· JSON 出口是同一份报告数据的 `serde_json::to_string_pretty`，末尾补一个换行；与 Markdown 同源，不各算一遍。

2.4 输入与表位置

| 输入 | 文件名 / 位置 | 必填 | 说明 |
|:--|:--|:--|:--|
| 本体 | `examples/paradigm/<范式标识>.yaml` | 命令参数传标识 | 文件名取标识；标识未注册报错 |
| 映射表 | `examples/between/<源>--<目标>.yaml` | 否 | 键由源与目标拼出；没表不算错误，停在第 4 步 |
| 标准属性表 | `examples/property/standard.yaml` | 否 | 文件优先、快照保底；先自检再校准 |
| 校准目标 | 命令行列出的 YAML 文件（一个以上） | 是 | 逐键走查；标准表自身被跳过 |
| 本体子集 | 命令行列出的本体 YAML 或目录（如 `examples/ontology/` 下 `category.yaml`、`ontology.yaml`、`golden.yaml` 三份自举本体） | 是 | 按 provider 规格第 4 节逐项核；目录读其中全部 `.yaml` / `.yml`（按文件名排序） |
| 黄金记录 / 待判数据 | 命令行列出的 JSON 文件（对象或数组）或目录（读其中全部 `.json`） | 是 | `golden validate` 默认按成型黄金记录逐条校验，加 `--pending` 改按待判数据外壳（`source_sys`、`source_id`、可选 `synced_at`、`data`）与本体属性、约束校验，均不提交；默认本体 `examples/ontology/category.yaml`，可用 `--ontology` 或 `--domain` + `--entity` 换 / 从服务端取 |
| 待判数据提交 | 命令行列出的 JSON 文件（对象或数组）或目录（读其中全部 `.json`） | 是 | `golden create` 逐条提交；每条对象含 `source_sys`、`source_id`、`data`（服务端按本体校验与处理）；另需 `--entity <slug>` 与 `--domain <domain>`（如 `meta` / `pay`） |
| 本体写入 | 命令行列出的单个本体 YAML 文件 | 是 | `ontology update` 取文件内 `domain` 与 `slug` 字段，先在本地按本体子集完整校验，再原文整份 PUT `/domains/{domain}/ontology/{slug}`（`--domain` 可省，给了须与文件一致）；`--dry-run` 只预检不发请求 |
| 资源读取 | `ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get` | 域必填（`ontology list` 可选）；golden 子命令另需 `--entity` | 分别走 `/domains`、`/domains/{domain}/ontology`、`/domains/{domain}/ontology/{slug}`、`/domains/{domain}/golden/{slug}`（可 `?limit=`）、`/domains/{domain}/golden/{slug}/{mdm_id}`、`/domains/{domain}/golden/{slug}/index`、`/domains/{domain}/mapping/{source_sys}/{source_id}`、`/domains/{domain}/quarantine`、`/domains/{domain}/quarantine/{name}`；只读免鉴权，原样打印返回内容 |
| 凭据 | `QTCLOUD_CREDENTIALS` 或 `~/.config/quanttide/credentials.json` | 否（`whoami`、`golden create` 与 `ontology update` 需要对应节） | 键为网关基址去尾斜杠 + `/qtcloud-auth`，条目 `{token,name,created_at}`，`token` 形如 `qtpat_` |

内置快照：三份本体 `qtcloud-meta-cli-category`、`qtcloud-code-cli`、`qtcloud-work-cli`；三张映射表 `qtcloud-code-cli--qtcloud-work-cli`、`qtcloud-work-cli--qtcloud-meta-cli-category`、`qtcloud-meta-cli-category--qtcloud-code-cli`；一份标准表。`paradigm within/between` 与 `property calibrate` 支持 `--examples-dir <目录>`：只在该目录下找（目录本身或其下 `examples/`），不再向上搜索；找不到时报告注明「`--examples-dir` 下未找到表目录」并回落内置快照（未注册范式等仍报错）。

—

3. 子命令总览

| 命令 | 用途 | 必选参数 | 可选参数与默认 | 标准输出 | 退出码 |
|:--|:--|:--|:--|:--|:--|
| `paradigm within <范式>` | 范式内分析：装载 → 分析 → 报告 | 范式标识符 | `--format` 默认 `md`；`--out`；`--strict`；`--examples-dir` | 范式内报告（md/json） | 0；错误或 strict 失败 1 |
| `paradigm between <源> <目标>` | 范式间五步：选定 → 映射 → 冲突 → 缺失 → 结论 | 源范式、目标范式 | `--format` 默认 `md`；`--out`；`--examples-dir`；无 `--strict` | 范式间报告（md/json） | 0（含缺规则停机）；未注册或错误 1 |
| `property calibrate <FILE...>` | 属性校准：字段用法对标准属性表逐条核 | 至少一个 YAML 文件 | `--format` 默认 `md`；`--out`；`--strict`；`--examples-dir` | 属性校准报告（md/json） | 0；错误或 strict 失败 1 |
| `ontology validate <FILE...>` | 本体校验：按 provider 规格第 4 节的本体子集逐项核 | 至少一个本体 YAML 文件 | `--format` 默认 `md`；`--out`；`--strict` | 本体校验报告（md/json） | 0；错误或 strict 失败 1 |
| `ontology update <FILE>` | 本体写入：本地按本体子集校验后，按文件内 domain + slug 把本地本体 YAML 原文整份 `PUT` 到 provider `/domains/{domain}/ontology/{slug}` | 一个本体 YAML 文件 | `--domain` 可选（给了须与文件内一致）；`--dry-run`（只预检）；基址取环境变量 | `已更新：{object}` / `预检通过（未写入）：{object}` | 0；文件不可读/为空/缺 domain/缺 slug/本地本体不合规、`--domain` 不一致、无令牌或 HTTP 非成功 1 |
| `ontology list` | 本体列表：GET provider `/domains`（全部域）或 `/domains/{domain}/ontology`（该域） | 无 | `--domain`（不给列全部域，给了只列该域；基址取环境变量） | 服务端返回内容原文 | 0；域非法或 HTTP 非成功 1 |
| `ontology get <SLUG>` | 本体读取：GET provider `/domains/{domain}/ontology/{slug}` | slug、`--domain` | 无（基址取环境变量） | 本体 YAML 原文 | 0；缺 `--domain`、域或 slug 非法或 HTTP 非成功 1 |
| `golden validate <FILE...>` | 黄金记录 / 待判数据校验（不提交）：默认按第 5.2 节黄金记录字段，`--pending` 按待判数据外壳与本体属性、约束逐项核 | 至少一个 JSON 文件或目录 | `--ontology`（缺省 `examples/ontology/category.yaml`）；`--pending`；`--domain` + `--entity`（向服务端取本体，与 `--ontology` 二选一）；`--format` 默认 `md`；`--out`；`--strict` | 黄金记录或待判数据校验报告（md/json） | 0；错误或 strict 失败 1 |
| `golden create <FILE...> --entity <SLUG> --domain <DOMAIN>` | 黄金记录提交：待判数据按域与实体 slug 逐条 `POST` 到 provider `/domains/{domain}/golden/{slug}` | 至少一个待判数据 JSON 文件或目录；`--entity`；`--domain` | 两个都必填（基址取环境变量） | 逐条结果（`mdm_id` + `created`/`merged` 或错误）与汇总 | 0；缺 `--entity` / `--domain`、任一条失败或认证/网络错误 1 |
| `golden list --entity <SLUG> --domain <DOMAIN>` | 黄金记录列举：GET `/domains/{domain}/golden/{slug}` | `--entity`；`--domain` | `--limit <N>`（正整数截断条数） | 黄金记录 JSON 数组原文 | 0；缺/非法参数或 HTTP 非成功 1 |
| `golden get <MDM_ID> --entity <SLUG> --domain <DOMAIN>` | 黄金记录读取：GET `/domains/{domain}/golden/{slug}/{mdm_id}` | `mdm_id`；`--entity`；`--domain` | 无 | 单条黄金记录原文 | 0；mdm_id / 参数非法或 HTTP 非成功 1 |
| `golden index --entity <SLUG> --domain <DOMAIN>` | 倒排索引读取：GET `/domains/{domain}/golden/{slug}/index` | `--entity`；`--domain` | 无 | 索引 JSON 原文 | 0；缺/非法参数或 HTTP 非成功 1 |
| `mapping get <SOURCE_SYS> <SOURCE_ID> --domain <DOMAIN>` | 源 ID 映射读取：GET `/domains/{domain}/mapping/{source_sys}/{source_id}` | source_sys；source_id；`--domain` | 无 | 映射 JSON 原文 | 0；参数非法或 HTTP 非成功 1 |
| `quarantine list --domain <DOMAIN>` | 隔离区列举：GET `/domains/{domain}/quarantine` | `--domain` | 无 | 隔离区列表原文 | 0；缺/非法参数或 HTTP 非成功 1 |
| `quarantine get <NAME> --domain <DOMAIN>` | 隔离对象读取：GET `/domains/{domain}/quarantine/{name}` | name（`.json`）；`--domain` | 无 | 隔离对象原文 | 0；参数非法或 HTTP 非成功 1 |
| `whoami` | 账号查询：按凭据惯例取令牌查网关 `/me` | 无 | 无 | 账号 JSON | 0；取令牌失败或 HTTP 非成功 1 |
| `--version` | 版本查询：打印包版本 | 无 | 无 | `qtcloud-meta {版本}` | 0 |

—

4. `paradigm within`

4.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `paradigm` | 位置参数 | 是 | — | 范式标识符，读 `examples/paradigm/<标识>.yaml` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一组公理有失败即非零退出 |

4.2 行为

· 装载本体：向上找文件，找不到查内置表；未注册按错误返回，范式内没有停机位。边的两端必须在 `concepts` 里，缺失报错。
· 跑三组校验加复合与派生：范式定律（恒等律、结合律）、结构公理（只对 `Subsumption`、`Parthood`、`Causation`、`Opposition` 四类）、领域公理（`axioms:`，目前只支持 `cardinality` 的 `min: N`）、复合与派生关系。
· `--strict` 在报告输出之后判定：三组 `failed` 之和大于 0 即返回错误「严格模式：有 N 条公理失败」，退出码 1；报告内容不变。

4.3 报告结构

```text
# 范式分析报告：<本体 name>

数据源：<本体 source>
方法：lau-category-theory 0.1.0 的范式构造、恒等、复合与公理校验
本体表来源：<文件 路径 | 内置快照（当前目录向上未找到表目录）>

## 装载
- 对象 N 个：名1、名2、…
  - 名 = 中文标签（若有 zh）
- 态射 M 条 = 恒等 I 条 + 声明 D 条

## 分析
- 范式定律：共 2 条，通过 P，失败 F
  - 失败：…
- 结构公理：共 N 条，通过 P，失败 F
  - 原因：…（为 0 或失败时）
- 领域公理：共 N 条，通过 P，失败 F
  - 失败：<公理 id> — <原因>
  - 原因：本体没有写 axioms: 子句——这是规则空白，等你填
- 可复合的态射对：K 对
- 派生关系（复合得出且未声明）：D 条
  - 原因：…

## 关系清单
<from> -[<kind>]-> <to>
<from> -[<kind>]-> <to>（派生）

## 给后续分析的结论
1. …
```

JSON 字段：`category`（本体 `name`）、`source`（本体 `source`）、`trace`（两步：`装载`、`分析`，均 `Done`，装载步 `note` 写本体表来源）、`results.loaded`（`objects[{name,label}]`、`morphisms[{kind,from,to}]`、`counts{objects,declared,identities,total_morphisms}`）、`results.analyzed`（`groups[{label,total,passed,failed,failures,reason?}]`、`composable_pairs`、`derived[{kind,from,to}]`、`derived_reason?`）、`relations[{from,kind,to,derived}]`、`conclusion`（三条固定句）、`pending` 不出现。

—

5. `paradigm between`

5.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `from` | 位置参数 | 是 | — | 源范式标识符 |
| `to` | 位置参数 | 是 | — | 目标范式标识符 |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |

无 `--strict`：缺规则是「等人补」的停机位，不算失败。

5.2 五步

1. 选定范式：装两端本体，取源端概念名作本体承诺（未声明写「未声明」）；任一端未注册则写「未注册，停」报告并以错误退出（退出码 1）。
2. 映射翻译：读 `examples/between/<源>--<目标>.yaml`；没有表、或某条 `from` 的 `to` 为空，转第 4 步。
3. 冲突检查：查 `conflicts`，只认 `true_conflict`；命中则写「命中 true_conflict，按既往裁决处理：<resolution>」，否则写「无 true_conflict 记录，按主文档继续」。
4. 规则缺失：生成 change_request，编号 `cr-map-<源本体 name>-<目标本体 name>`；`pending` 写编号，报告点名该补的映射表文件（`examples/between/<键>.yaml`）；返回成功。
5. 输出结论：翻译清单逐条 `from → to`。

5.3 报告

走通：

```text
# 范式间报告：<源 name> → <目标 name>
- 1 选定范式：<源 name>，本体承诺 <概念名、概念名、…>
- 2 映射翻译：查到 N 条规则
- 3 冲突检查：无 true_conflict 记录，按主文档继续
- 5 输出结论：N 条断言翻到「<目标 name>」
- 结论：A → B；C → D；…
```

停机（缺规则）：

```text
# 范式间报告：<源 name> → <目标 name>
- 1 选定范式：<源 name>，本体承诺 …
- 2 映射翻译：<源> → <目标> 没有映射规则（或：断言『X』没有对应规则）
- 4 规则缺失：生成 change_request cr-map-<源 name>-<目标 name>；<填表提示>
- 挂起：cr-map-<源 name>-<目标 name> 等人类定义规则
```

未注册（先输出这份报告再以错误退出）：

```text
# 范式间报告：<源> → <目标>
- 1 选定范式：<标识> 未注册，停；把本体放进 examples/paradigm/<标识>.yaml 后复跑
```

Markdown 跳过 `Skipped` 的步，序号保留原五步编号。JSON 字段：`category`（「源 → 目标」）、`from` / `to`、`trace`（固定五步；走到 `Done`、没走到 `Skipped`、停机位 `Pending`）、`results.translation`（走通时有，`[{from,to}]`）、`conclusion` 与 `pending` 二选一不同时出现。

—

6. `property calibrate`

6.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 要校准的 YAML 文件，值名 `FILE` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一处属性校验失败即非零退出 |

6.2 四步

1. 装载：读标准属性表（文件优先、快照保底），来源写进报告。
2. 标准自检：不为空、属性名不重复、`category` 是英文机器名（`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`）、`type` 是 OpenAPI 数据类型（认 `string` / `number` / `integer` / `boolean` / `array` / `object`）、`pattern` 编译得过、`enum` 非空。自检不过拒绝校准。
3. 校准：逐文件逐键走查（嵌套键也走到，数组路径带 `[下标]`）；键名在标准属性表里即命中，按 `type` / `format` / `pattern` / `enum` 核值；标准外的键进待收录清单；标准表自身被跳过。
4. 结论与 `--strict`：失败逐条列出；`failed > 0` 时严格模式返回错误「严格模式：有 N 处属性校准失败」；待收录不转非零。

6.3 报告

```text
# 属性校准报告：<标准表 name>

- 装载：标准表来源：<文件 路径 | 内置快照（当前目录向上未找到表目录）>
- 标准自检：N 条属性：type 都是 OpenAPI 类型，pattern 编译得过，枚举非空
- 校准：N 个文件：命中 H 处，通过 P，失败 F，待收录 U 处

## 校准
- N 个文件，命中标准属性 H 处：通过 P，失败 F
  - 失败：<文件>::<路径>：<原因>
- 标准外字段 U 处（待收录）：
  - <文件>::<路径>
  …（最多列 50 条；超出写「……其余 N 处见 JSON 出口」）

## 结论
1. 命中标准属性 H 处：通过 P，失败 F；标准外字段 U 处。
2. 失败是目标与标准的偏差，逐条改目标或改标准，改哪边由标准的维护者定。
3. 标准外字段进待收录清单：要收进标准，补 examples/property/standard.yaml 后复跑即接上。
```

JSON 字段：`category`（标准表 `name`）、`source`（标准表 `version`）、`trace`（四步：`装载`、`标准自检`、`校准`、`结论`，均 `Done`）、`results.calibrated`（`files`、`hits`、`passed`、`failed`、`failures[{字符串}]`、`unknown[{file,path}]`）、`conclusion`。

—

7. `ontology validate`

7.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 要校验的本体 YAML 文件或目录（目录读其中全部 `.yaml` / `.yml`，按文件名排序），值名 `FILE` |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一本体不合规即非零退出 |

7.2 校验规则（判据正本：`docs/dev-guide/provider.md` 第 4 节）

1. `domain`：必填，须匹配 `[a-z][a-z0-9-]*`；缺失、非字符串或格式不对都算不合规。`domain` 与 `slug` 一起唯一定位一份本体（如 `meta/category`、`pay/order`）。
2. `slug`：必填，须匹配 `[a-z][a-z0-9-]*`；只在域内唯一（不同域可同名），缺失、非字符串或格式不对都算不合规。
3. `id_prefix`：必填，须匹配 `^MDM-[A-Z]{1,2}-$`（如 `MDM-F-` / `MDM-O-` / `MDM-G-`）；缺失、非字符串或格式不对都算不合规。
4. `entity`：必填非空字符串，不再硬编码为某一个实体；缺失、非字符串或空白都算不合规。
5. `identity.by`：必须存在且指向 `attributes` 中 `required: true` 且 `unique: true` 的字段；缺失、不在属性表、缺 required 或缺 unique 分别列项。
6. `identity.on_conflict`：本期仅支持 `quarantine`；缺失、非字符串或其它值都算不合规。
7. `attributes.*`：只支持 `type` 为 `string` / `enum` / `list`（本体只写 `type: list`，记录里须为非空字符串数组）；属性定义键只认 `type`、`required`、`unique`、`pattern`、`values`；`required` / `unique` 须为布尔值，`pattern` 须编译得过，`enum` 须声明非空字符串 `values`。
8. `constraints`：按通用语法解析两类——`<属性> 不可为空` 与 `<enum属性>=<取值> 时 <属性> 必填`；语法不合法、指向不存在的属性、条件属性不是 enum、取值不在 `values` 里都逐条报出。
9. `relations`：保留在 YAML 中，不解析、不参与判定。

· 不合规项逐条给规则、字段、原因；文件读不到或 YAML 解析失败算命令错误（退出码 1），不合规是报告事实，只有 `--strict` 才转非零。

7.3 报告

```text
# 本体校验报告：<文件路径 | N 个本体文件>

- 装载：读取 N 个本体文件
- 校验：逐项核 domain、slug、id_prefix、实体、识别字段、on_conflict、属性子集与通用约束

## 校验结果
- N 个文件：合规 P，不合规 F，不合规项 V 处

### <文件>：合规
- domain：meta
- slug：category
- 实体：范畴
- id_prefix：MDM-F-
- 识别字段：name（on_conflict: quarantine）
- 属性（6）：name（type=string，required，unique）；label（type=string，required）；grid（type=enum，values=statement、procedural、ungridded）；row（type=string）；col（type=string）；role（type=string）
- 约束（2）：grid=ungridded 时 role 必填；label 不可为空

### <文件>：不合规（1 处）
- …
- 不合规项：
  - [identity.by] identity.by：识别字段 name 未声明 unique: true

## 结论
1. …
```

JSON 字段：`category`（单文件为文件路径，多文件为「N 个本体文件」）、`trace`（三步：`装载`、`校验`、`结论`，均 `Done`）、`results.validated`（`files`、`passed`、`failed`、`violations`、`validations[{file,valid,domain,slug,entity,id_prefix,identity{by,on_conflict},attributes[{name,type?,required?,unique?,pattern?,values?}],constraints[...],violations[{rule,field,reason}]}]`）、`conclusion`。

—

8. `ontology update`

8.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `file` | 位置参数 | 是 | — | 要写入的本体 YAML 文件，读文件原文、本地校验后按文件内 `domain` + `slug` 整份 PUT `/domains/{domain}/ontology/{slug}`，值名 `FILE` |
| `--domain` | 值 | 否 | — | 可选域校验：给了须与文件内 `domain` 一致（如 `meta`）；不一致在本地报错、不发请求 |
| `--dry-run` | 开关 | 否 | 关 | 只做本地校验与路由预演，不取令牌、不发请求；通过时打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml` |

无 `--format` / `--out` / `--strict`：结果直接打印到 stdout 或报错到 stderr。

8.2 请求形态

1. 本地读文件原文并解析顶层 `domain` 与 `slug` 取路由；随后先按 `ontology validate` 同一套本体子集在本地完整校验（不合规在本地报错、不发请求，错误信息列 `规则 字段：原因`）。文件读不到、内容为空（去空白后为空）、缺 `domain`、缺 `slug`、domain / slug 不匹配 `[a-z][a-z0-9-]*`，或给了 `--domain` 且与文件内 `domain` 不一致，也都在本地报错，不发请求。
2. 给了 `--dry-run` 时到此为止：不取令牌、不发请求，打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml`，退出码 0。
3. 请求：`PUT <基址>/domains/{domain}/ontology/{slug}`（`domain` 取文件内 `domain`），`Content-Type: application/yaml`，请求体为文件原文（整份 YAML），请求头 `Authorization` 带 `Bearer <token>`。
4. 响应：合规 `200`，响应体 `{"object":"ontology/category.yaml"}`；不合规 `400`，错误体 `{"error":{"code":"validation_failed","message":"…"}}` 且不覆盖原本体；`401` / `502` 照身份云码表（401 `authorization_required` / `token_revoked` / `token_expired`，上游故障 502 `auth_upstream_unavailable`）。
5. 认证与基址与 `whoami`、`golden create` 完全一致：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌取共享凭据文件里键为 `<网关基址的 origin>/qtcloud-auth` 的那一节（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）。没有令牌直接报错并指去 `qtcloud-auth login`，不发任何请求、不自动登录。
6. 成功打印 `已更新：{object}`，退出码 0；失败返回错误 `HTTP <状态码>：<code>：<message>`，stderr 打「错误：…」，退出码 1。客户端已做本地子集校验，服务端仍按第 4 节子集再验一遍（双重保险，服务端为准）。

8.3 写入影响：整份替换服务端本体

`PUT /domains/{domain}/ontology/{slug}` 写入的是**整份替换**：服务端该域该 slug 对应本体（如 `meta/ontology/category.yaml`）被文件原文整体覆盖（不是字段级合并，也没有版本历史或回滚，要回滚只能再 PUT 一份旧原文；没有审批流）。服务端每次处理都重新读本体、不缓存，所以写入成功后下列行为立刻跟着变：

| 变的部分 | 跟着变的 | 说明 |
|:--|:--|:--|
| `domain` / `slug` / `id_prefix` / `entity` | 本体路由、MDM 编号前缀与实体口径 | `domain` 与 `slug` 一起决定对象键与 API 路由（`slug` 域内唯一），`id_prefix` 决定新取号前缀；写错会被服务端 400 拒收 |
| `attributes`（required / type / enum `values` / list / `pattern`）与通用 `constraints` | 后续 `POST /domains/{domain}/golden/{slug}` 与 `process` 消费 inbox 的属性校验 | 校验不过的提交回 400 `validation_failed`，inbox 对象进隔离区（带 `.error.json` 记规则与原因）；旧黄金记录保留原字段值，不因写入本体自动重洗 |
| `identity.by`（识别字段，自举本体为 `name`） | 识别、按识别字段判同/合并、`mapping` 反查与倒排索引 `{domain}/golden/{slug}/index.json` | 后续提交与消费按新识别字段判重与写索引；已有黄金记录、映射与索引不自动重算，换识别字段前先想好旧数据怎么归属（可能产生新 MDM 编号或隔离冲突） |
| `identity.on_conflict` | 冲突处理 | 本期只支持 `quarantine`；写成别的值会被服务端 400 拒收 |
| `entity` | 实体口径 | 必填非空字符串，不再硬编码；为空会被服务端 400 拒收 |
| `relations` | 不参与行为 | 保留在 YAML 中，不解析、不参与计算 |

· 客户端先按 `docs/dev-guide/provider.md` 第 4 节同一子集本地校验，服务端再按同一子集校验：合规才 200 并覆盖；不合规回 400 `validation_failed`，服务端本体保持原样（不会把处理函数读到无效本体而停摆）。
· 写入会盖掉服务端当前本体原文——PUT 前先确认手里这份就是要生效的那份整本；可先 `qtcloud-meta ontology update <本体.yaml> --dry-run` 或 `qtcloud-meta ontology validate <本体.yaml> --strict` 预检。

8.4 环境变量与退出码

| 环境变量 | 默认 | 说明 |
|:--|:--|:--|
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com/qtcloud-meta` | 网关基址；去尾斜杠后拼 `/domains/{domain}/ontology/{slug}`，同时决定凭据节键 |
| `QTCLOUD_CREDENTIALS` | `~/.config/quanttide/credentials.json` | 共享凭据文件路径（与 `whoami`、`golden create` 共用） |

| 退出码 | 含义 |
|:--|:--|
| `0` | 服务端校验通过并写入，打印 `已更新：{object}` |
| `1` | 取令牌失败（无文件 / 无该节 / 空令牌）、本地文件不可读或为空、缺 domain / 缺 slug / 域或 slug 非法、`--domain` 与文件不一致、网络错误、400 不合规、401/502 等非成功状态或响应体缺 `object`；stderr 打「错误：{message}」 |

8.5 示例

```bash
export QTCLOUD_META_API_BASE_URL=https://api.quanttide.com/qtcloud-meta
qtcloud-meta ontology update examples/ontology/category.yaml   # 因文件内 domain: meta，写向 meta 域；也可显式加 --domain meta
```

```text
已更新：meta/ontology/category.yaml
```

失败时：

```text
错误：HTTP 400：validation_failed：约束「role 不可重复」语法不合法
```

退出码 1，服务端原本体不被覆盖。

8.6 错误表

| 场景 | 错误信息（stderr 前缀「错误：」） | 退出码 |
|:--|:--|:--|
| 无令牌 / 无该节 / 凭据文件缺失 | 取令牌失败：<路径>：…，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录） | 1 |
| 本地文件读不到 | 读取 <路径> 失败：… | 1 |
| 本地文件为空 | 本体文件 <路径> 为空 | 1 |
| 本地文件缺 domain / domain 非法 | 缺少 domain：本体文件顶层需有 domain 字段 / domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| 本地文件缺 slug / slug 非法 | 缺少 slug：本体文件顶层需有 slug 字段 / slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `--domain` 与文件内 domain 不一致 | --domain 与文件内 domain 不一致：--domain=「…」，文件内 domain=「…」；不发请求 | 1 |
| 400 本体不合规（不覆盖） | HTTP 400：validation_failed：<message> | 1 |
| 401 / 502 等非成功状态 | HTTP <状态码>：<code>：<message> | 1 |
| 本地本体不合规（不发请求） | 本体不合规（N 处）：[规则] 字段：原因；… | 1 |
| 200 响应体缺 `object` | 响应体不是有效的写入结果（需要 object）：… | 1 |
| 网络失败 | 请求失败：… | 1 |
| 位置参数缺失或未知选项 | clap 报错（stderr 用法提示） | 非 0 |

8.7 `ontology list` 与 `ontology get`

| 命令 | 参数 | 请求 | 标准输出 | 退出码 |
|:--|:--|:--|:--|:--|
| `ontology list` | `--domain` 可选（不给列全部域，给了只列该域） | 不给域 `GET <基址>/domains`，给域 `GET <基址>/domains/{domain}/ontology`（只读、免鉴权） | 服务端返回内容原文 | 0；域非法、网络错误或 HTTP 非成功 1 |
| `ontology get <SLUG>` | `slug`（位置参数，必填）、`--domain`（必填） | 先校验域与 slug 匹配 `[a-z][a-z0-9-]*`（缺 `--domain` 本地报错并列出可用域 `meta`、`pay`），再 `GET <基址>/domains/{domain}/ontology/{slug}`（只读、免鉴权） | 本体 YAML 原文 | 0；缺 `--domain`、域或 slug 非法、网络错误或 HTTP 非成功 1 |

· 非成功状态按服务端错误体打印 `HTTP <状态码>：<code>：<message>`（取不到错误体则原样或「（无响应体）」），stderr 打「错误：…」，退出码 1；服务端返回空响应体也报错。
· 环境变量与 `ontology update` 共用 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）；读面不发 Bearer 令牌。

```bash
qtcloud-meta ontology list
qtcloud-meta ontology list --domain meta
qtcloud-meta ontology get category --domain meta
```

8.8 只读资源命令：`golden list/get/index`、`mapping get`、`quarantine list/get`

| 命令 | 参数 | 请求 | 标准输出 | 退出码 |
|:--|:--|:--|:--|:--|
| `golden list` | `--entity <slug>`（必填）、`--domain <domain>`（必填）、`--limit <N>`（可选，正整数） | 校验参数后 `GET <基址>/domains/{domain}/golden/{slug}`，有 `--limit` 时拼 `?limit=N`（只读、免鉴权） | 黄金记录 JSON 数组原文 | 0；缺/非法参数、网络或 HTTP 非成功 1 |
| `golden get <MDM_ID>` | `MDM_ID`（位置参数，形如 `MDM-F-000001`）、`--entity`（必填）、`--domain`（必填） | 先校参数，再 `GET <基址>/domains/{domain}/golden/{slug}/{mdm_id}`（只读、免鉴权） | 单条黄金记录原文 | 0；mdm_id 或参数非法、网络或 HTTP 非成功 1 |
| `golden index` | `--entity`（必填）、`--domain`（必填） | `GET <基址>/domains/{domain}/golden/{slug}/index`（只读、免鉴权） | 倒排索引 JSON 原文 | 0；缺/非法参数、网络或 HTTP 非成功 1 |
| `mapping get <SOURCE_SYS> <SOURCE_ID>` | 两个位置参数均只允许 `[A-Za-z0-9_-]+`；`--domain`（必填） | `GET <基址>/domains/{domain}/mapping/{source_sys}/{source_id}`（只读、免鉴权） | 映射 JSON 原文 | 0；参数非法、网络或 HTTP 非成功 1 |
| `quarantine list` | `--domain`（必填） | `GET <基址>/domains/{domain}/quarantine`（只读、免鉴权） | 隔离区列表原文 | 0；缺/非法参数、网络或 HTTP 非成功 1 |
| `quarantine get <NAME>` | `NAME`（位置参数，须匹配 `^[A-Za-z0-9_-][A-Za-z0-9._-]*\.json$`、禁止 `..`）、`--domain`（必填） | 先校参数，再 `GET <基址>/domains/{domain}/quarantine/{name}`（只读、免鉴权） | 隔离对象原文 | 0；参数非法、网络或 HTTP 非成功 1 |

· 这些命令只读不写，不发 Bearer 令牌；响应体原样打印（空响应体报错）。非成功状态按服务端错误体打印 `HTTP <状态码>：<code>：<message>`。
· 补齐写口回读：`golden create` 成功后可用 `golden get` / `golden list` / `golden index` 回读；422 进隔离后可用 `quarantine list/get` 查看。

—

9. `golden validate`

9.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 默认读成型黄金记录 JSON；加 `--pending` 读待判数据 JSON（对象或数组，或目录内全部 `.json` 按文件名排序），值名 `FILE` |
| `--ontology` | 路径 | 否 | `examples/ontology/category.yaml` | 校验依据的本体 YAML；装载同范式表：从当前目录向上找文件，找不到回落内置快照；与 `--domain/--entity` 二选一 |
| `--pending` | 开关 | 否 | 关 | 按待判数据外壳（`source_sys` / `source_id` / 可选 `synced_at` / `data`）与本体属性、约束校验 |
| `--domain` | 值 | 否 | — | 与 `--entity` 同给：从服务端只读 `GET /domains/{domain}/ontology/{entity}` 取本体当规则（仍免鉴权） |
| `--entity` | 值 | 否 | — | 与 `--domain` 同给：从服务端按域与实体 slug 取本体 |
| `--format` | 值 | 否 | `md` | 输出格式，只认 `md` 或 `json` |
| `--out` | 路径 | 否 | — | 输出文件路径，缺省打印到 stdout |
| `--strict` | 开关 | 否 | 关 | 严格模式：任一条不合规即非零退出（默认黄金记录，`--pending` 时待判数据） |

9.2 校验规则（判据正本：`docs/dev-guide/provider.md` 第 5.2 节黄金记录字段与第 4 节本体子集）

1. `mdm_id`：必填，形如 `MDM-<1–2位大写字母>-{6位数字}`（`^MDM-[A-Z]{1,2}-[0-9]{6}$`，默认前缀 `MDM-F-`）。
2. 属性字段：属性与 `mdm_id` / `sources` / `updated_at` 同层；按本体逐项核必填、类型（`string` / `enum` / `list`；`list` 须为非空字符串数组）、枚举 `values`、`pattern`、识别字段，以及按通用语法解析出的约束（`<属性> 不可为空` 与 `<enum属性>=<取值> 时 <属性> 必填`；空值含缺失、空白字符串与空数组）。
3. `sources[]`：必填且非空数组；每项是对象，`sys` / `id` 必填且只允许 `[A-Za-z0-9_-]+`，`synced_at` 必填且为 RFC3339 形。
4. `updated_at`：必填且为 RFC3339 形。
5. 本体来源：默认 `examples/ontology/category.yaml`（缺省只适用于 `meta/category`，报告结论会提示跨域用法）；可用 `--ontology <本体.yaml>` 指定（三份自举本体为 `category.yaml` / `ontology.yaml` / `golden.yaml`），或 `--domain <domain> --entity <slug>` 从服务端只读取本体（如 `pay` 域 `order`）；三者互斥/成对约束见上。本体先用 `ontology validate` 同口径自检，不合规直接报错。示例黄金记录见 `examples/golden/category.json`（取自标准范畴两套九宫格与未入格 5 条，默认本体下全合规）。
6. `--pending` 模式校待判数据：外壳 `source_sys` / `source_id` 必填且仅允许 `[A-Za-z0-9_-]+`，`synced_at` 可选且须为字符串，`data` 必填且须为属性对象；`data` 按本体属性核必填、类型（`string` / `enum` / `list`）、枚举、`pattern`、识别字段与通用约束（空值含缺失、空白字符串、空数组）。

· 不合规项逐条给规则、字段、原因；本命令不提交、不写对象存储（给 `--domain/--entity` 时只读向服务端取本体）；要提交待判数据用 `golden create`，校验、合并与进隔离在服务端完成。
· 待判数据校验与 provider 的校验判据一致（共享夹具 `fixtures/conformance/` 由 Go 与 Rust 两端测试同跑），用于提交前预检；最终验收仍以 `golden create` 的服务端返回为准。

9.3 报告

```text
# 黄金记录校验报告：<文件路径 | N 个黄金记录来源>
#（--pending 时标题为「待判数据校验报告」，副题与校验句换成待判数据口径）

- 装载：读取 N 条黄金记录；本体来源：<文件 路径 | 服务端 domain/ontology/slug | 内置快照>
- 校验：逐条核 mdm_id、本体属性（required/type/enum/pattern/通用约束）、sources[] 与 updated_at

## 校验结果
- N 条：合规 P，不合规 F，不合规项 V 处

### MDM-F-000001.json：合规
- mdm_id：MDM-F-000001

### demo.json：不合规（2 处）
- mdm_id：（未解析到）
- 不合规项：
  - [mdm_id] mdm_id：mdm_id 应形如 MDM-<1–2位大写字母>-{6位数字}，实为「MDM-F-123」
  - [required] sources：sources 必填且不能为空

## 结论
1. …
```

JSON 字段：`category`（单输入为文件路径；多输入默认「N 个黄金记录来源」，`--pending` 为「N 个待判数据来源」）、`trace`（三步：`装载`、`校验`、`结论`，均 `Done`）、`results.golden`（`ontology`、`pending`、`count`、`passed`、`failed`、`violations`、`validations[{file,valid,mdm_id?,violations[{rule,field,reason}]}]`；待判模式 `mdm_id` 不出现）、`conclusion`。

—

10. `golden create`

10.1 参数

| 参数 | 类型 | 必填 | 默认 | 说明 |
|:--|:--|:--|:--|:--|
| `files` | 位置参数（一个或多个） | 是 | — | 待判数据 JSON 文件（对象或数组）或目录（读目录内全部 `.json`，按文件名排序），值名 `FILE` |
| `--entity` | 值 | 是 | — | 实体本体 slug（须匹配 `[a-z][a-z0-9-]*`，如 `category` / `ontology` / `golden`）；与 `--domain` 一起决定路由 `/domains/{domain}/golden/{slug}` |
| `--domain` | 值 | 是 | — | 域（须匹配 `[a-z][a-z0-9-]*`，如 `meta` 元云自己、`pay` 支付云）；与 `--entity` 一起决定路由 `/domains/{domain}/golden/{slug}`；缺任一在本地报错并列出可用域/slug |

无 `--format` / `--out` / `--strict`：逐条结果与汇总直接打印到 stdout。

10.2 提交形态

1. 每条待判数据是一个 JSON 对象：`{"source_sys": "<来源系统>", "source_id": "<来源标识>", "data": {…}}`；`data` 是实体属性。
2. 请求：`POST <基址>/domains/{domain}/golden/{slug}`（`domain` 取 `--domain`，`slug` 取 `--entity`），`Content-Type: application/json`，请求体为该条待判数据原样 JSON，请求头 `Authorization` 带 `Bearer <token>`。不传 `--entity` 时直接在本地报错并列出可用 slug（`category`、`ontology`、`golden`）；不传 `--domain` 时本地报错并列出可用域（`meta`、`pay`）；都不发请求。
3. 响应：成功为 `201`，响应体 `{"mdm_id":"MDM-F-…","action":"created|merged"}`；校验不过 `400`，错误体 `{"error":{"code":"…","message":"…"}}`；`401` / `502` 照身份云码表。
4. 客户端不在本地做本体或属性校验，也不做合并判断：**提交后处理在服务端完成**——校验、合并（`created` / `merged`）、进隔离与索引都在 provider 处理；客户端只负责逐个提交、转报服务端结果并汇总。
5. 认证与基址与 `whoami` 完全一致：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌取共享凭据文件里键为 `<网关基址的 origin>/qtcloud-auth` 的那一节（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）。没有令牌直接报错并指去 `qtcloud-auth login`，不发任何请求、不自动登录。
6. 逐条打印：成功打 `{标签}：{mdm_id}：{created|merged}`；失败打 `{标签}：失败：HTTP <状态码>：<code>：<message>`（本地 JSON 解析失败、空数组、非对象、响应体缺字段也在这一行报出）。全部条目处理完后打一行汇总：`汇总：共 N 条，成功 S（created C，merged M），失败 F`。
7. 任何一条失败（含本地解析失败、网络失败、非成功状态或响应体缺 `mdm_id`/`action`）返回错误「有 F 条黄金记录提交失败」，退出码 1；其余条目仍继续逐条处理。

10.3 环境变量与退出码

| 环境变量 | 默认 | 说明 |
|:--|:--|:--|
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com/qtcloud-meta` | 网关基址；去尾斜杠后拼 `/domains/{domain}/golden/{slug}`，同时决定凭据节键 |
| `QTCLOUD_CREDENTIALS` | `~/.config/quanttide/credentials.json` | 共享凭据文件路径（与 `whoami` 共用） |

| 退出码 | 含义 |
|:--|:--|
| `0` | 所有条目提交成功（`created` / `merged`） |
| `1` | 缺 `--entity` / 缺 `--domain` / slug 或域非法、任一条失败、无令牌/无该节、网络错误、读文件失败或目录无 `.json`；stderr 打「错误：{message}」 |

10.4 示例

```bash
export QTCLOUD_META_API_BASE_URL=https://api.quanttide.com/qtcloud-meta
qtcloud-meta golden create ./pending/category.json --entity category --domain meta --domain meta
```

```text
./pending/category.json[0]：MDM-F-000001：created
./pending/category.json[1]：MDM-F-000002：merged
汇总：共 2 条，成功 2（created 1，merged 1），失败 0
```

失败时：

```text
./pending/category.json：失败：HTTP 400：VALIDATION_FAILED：缺少 source_sys
汇总：共 1 条，成功 0（created 0，merged 0），失败 1
```

stderr：`错误：有 1 条黄金记录提交失败`，退出码 1。

—

11. `whoami`

11.1 参数

无位置参数与开关：`qtcloud-meta whoami`。

11.2 行为
1. 网关基址取 `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta`（与 lite 同一口径）。
2. 取令牌：凭据文件 `QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`；按身份云地址分节，键 = 网关基址去尾斜杠 + `/qtcloud-auth`，条目 `{token,name,created_at}`，`token` 形如 `qtpat_`。只读账号查询，不自建登录、不自动签发令牌。
3. 没有凭据文件、没有该节或令牌为空：直接报错并说明先跑 `qtcloud-auth login` 签发令牌，不发送请求。
4. 有令牌：`GET <基址>/me`，请求头 `Authorization` 带 `Bearer <token>`，成功打印返回的账号 JSON；401/502 等非成功状态按服务端错误体 `{"error":{"code","message"}}` 打印 `HTTP <状态码>：<code>：<message>`（取不到错误体则原样或「（无响应体）」），退出码 1。

11.3 环境变量与退出码
| 环境变量 | 默认 | 说明 |
|:--|:--|:--|
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com/qtcloud-meta` | 网关基址；去尾斜杠后拼 `/me`，同时决定凭据节键 |
| `QTCLOUD_CREDENTIALS` | `~/.config/quanttide/credentials.json` | 共享凭据文件路径 |

| 退出码 | 含义 |
|:--|:--|
| `0` | 成功打印账号 JSON |
| `1` | 取令牌失败（无文件 / 无该节 / 空令牌）、网络错误、非成功 HTTP 状态（按错误体打印）或空响应体；stderr 打「错误：{message}」 |

11.4 示例
```bash
export QTCLOUD_META_API_BASE_URL=https://api.quanttide.com/qtcloud-meta
qtcloud-meta whoami
```

```json
{"sub":"u1","username":"alice","email":"alice@example.com"}
```

—

12. 输入文件格式
12.1 本体（`examples/paradigm/<标识>.yaml`）
```yaml
name: QtcloudMetaCliCategory        # 必填，进报告标题
source: "…数据来源"                 # 可选
version: "2.0"                      # 可选

concepts:                           # 概念 → 对象
  - { name: Report, label: { zh: 报告 } }

edges:                              # 边 → 态射（from/to 必须是 concepts 里的 name）
  - { from: Report, to: Step, kind: HasTrace }

axioms:                             # 可选，领域公理
  - id: ax-report-has-trace
    description: "报告必须有过程轨迹"
    type: cardinality               # 目前只支持这一种
    target: Report
    relation: HasTrace
    constraint: "min: 1"            # 只认 min: N
```

· `axioms` 缺省为空；未知公理类型或 `constraint` 不是 `min: N` 按错误返回。
· 结构公理只对关系种类 `Subsumption`、`Parthood`、`Causation`、`Opposition` 发布，其它种类不发布。

12.2 映射表（`examples/between/<源>--<目标>.yaml`）
```yaml
mappings:
  - { from: CodeConfig, to: Criterion }   # to 留空 = 断言没有对应规则
conflicts:
  - { type: true_conflict, resolution: "既往裁决内容" }
```

· 文件只放 `mappings` 与 `conflicts` 两张表；哪一对范式由文件名键 `<源>--<目标>` 决定，表里不写。
· 只认 `conflicts[].type == true_conflict`，其它类型忽略、继续；`resolution` 可缺省。
· 表里没有这个键：视为「没有规则」（停机），不是错误；解析失败才是错误。

12.3 标准属性表（`examples/property/standard.yaml`）
```yaml
name: qtcloud-property-standard
version: "1.0"
properties:
  - name: name
    category: identity        # 英文机器名，且属二十条标准属性之一
    status: confirmed         # confirmed / suspected，缺省按 suspected
    type: string              # OpenAPI 数据类型
    pattern: '^[a-z][a-z0-9]*(-[a-z0-9]+)*$'
    description: …
```

字段：`name`（必填，唯一）、`category`（必填，英文机器名）、`status`（`confirmed` / `suspected`）、`type`（必填，六种 OpenAPI 类型之一）、`format`（目前值校验只识别 `uuid`）、`pattern`（正则）、`enum`（非空字符串列表）、`description`。

12.4 校准目标
· 任意 YAML 文档（映射与序列都会被走查）；TOML 契约不在靶内。
· 只有键名与标准属性同名才算命中；嵌套键也走查（如 `label.zh` 里的 `zh` 若不是标准属性也进待收录）。
· 值校验目前只对 `type: string` 的属性做 `enum`、`pattern`、`format: uuid` 与「必须是字符串」检查；标准里出现其它 `type` 时按未实现处理，不误报。

12.5 本体子集（三份自举本体：`examples/ontology/category.yaml` / `ontology.yaml` / `golden.yaml`）
```yaml
# examples/ontology/category.yaml（范畴，domain: meta，slug: category）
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

· 三份自举本体的 `domain` 都是 `meta`（元云自己的域；支付云是 `pay`）。另外两份自举本体：`ontology.yaml`（本体，`slug: ontology`、`id_prefix: MDM-O-`）与 `golden.yaml`（黄金记录，`slug: golden`、`id_prefix: MDM-G-`）；三份的 `attributes` / `constraints` 属性用 `type: list` 声明。
· 字段与有效性判据在 `docs/dev-guide/provider.md` 第 4 节；`relations` 保留但不解析。
· 标准表已同步本体子集字段（`entity` / `identity` / `by` / `on_conflict` / `attributes` / `required` / `unique` / `pattern` / `values` / `relations` / `constraints`，归 `ontology` 组，共 20 条属性）。

—

13. 报告公共结构
五份报告共用 `Report`（JSON 顶层字段）：

| 字段 | 类型 | 说明 |
|:--|:--|:--|
| `category` | string | 报告标题：范式内是本体 `name`；范式间是「源 → 目标」；属性校准是标准表 `name`；本体校验是文件路径（多文件为「N 个本体文件」）；黄金记录/待判数据校验是文件路径（多输入默认「N 个黄金记录来源」，`--pending` 为「N 个待判数据来源」） |
| `from` / `to` | string | 仅范式间，可机读的源与目标名 |
| `source` | string | 范式内填本体 `source`；属性校准填标准表 `version`；其余不出现 |
| `trace` | array | 过程轨迹：`{name, status, note?}`；`status` 取 `Done` / `Skipped` / `Pending` |
| `results` | object | 六个可选字段：`loaded`（范式内）、`analyzed`（范式内）、`translation`（范式间）、`calibrated`（属性校准）、`validated`（本体校验）、`golden`（黄金记录 / 待判数据校验，含 `pending` 布尔区分模式） |
| `relations` | array | 关系清单：`{from, kind, to, derived}`；范式内填，其它为空 |
| `conclusion` | array | 结论句子列表 |
| `pending` | string | 范式间缺规则时的 change_request 编号；与 `conclusion` 不同时出现 |

Markdown 版式分派：`results.golden` 有值出黄金记录校验版（`pending: true` 时标题与摘要改待判数据口径，不列 `mdm_id` 行），否则 `results.validated` 有值出本体校验版，否则 `results.calibrated` 有值出属性校准版，否则 `results.loaded` 有值出范式内版，再否则出范式间版。

—

14. 开关语义
| 开关 | 适用 | 语义 |
|:--|:--|:--|
| `--format <md|json>` | 五条报告命令（`within` / `between` / `calibrate` / `ontology validate` / `golden validate`） | 默认 `md`；只认 `md` 或 `json`，其它值报错「未知输出格式 …，只支持 md 或 json」并退出 1 |
| `--out <路径>` | 五条报告命令 | 给路径则把报告文本写入文件、不打 stdout；写文件失败报「写入 <路径> 失败：…」并退出 1 |
| `--strict` | `within`、`calibrate`、`ontology validate`、`golden validate` | 报告照常输出；在返回前检查失败计数，`within` 看三组公理 `failed` 之和，`calibrate` 看 `calibrated.failed`，`ontology validate` 看 `validated.failed`，`golden validate` 看 `golden.failed`；大于 0 返回错误并退出 1。`between` 没有此开关，缺规则不算失败 |
| `--ontology <路径>` | `golden validate` | 指定校验依据的本体 YAML；缺省 `examples/ontology/category.yaml`（当前目录向上找文件，找不到回落内置快照）；与 `--domain/--entity` 只能二选一 |
| `--pending` | `golden validate` | 按待判数据外壳（`source_sys` / `source_id` / 可选 `synced_at` / `data`）与本体属性、约束校验，不校成型黄金记录；仍不提交 |
| `--domain` / `--entity` | `golden validate` | 两者必须同给，从服务端只读 `/domains/{domain}/ontology/{entity}` 取本体当规则；与 `--ontology` 二选一 |
| `--examples-dir <目录>` | `paradigm within`、`paradigm between`、`property calibrate` | 只在指定目录下找表（兼容 `<目录>/examples/...` 与 `<目录>/...`），不再向上搜索；找不到时报告注明并回落内置快照 |
| `--dry-run` | `ontology update` | 做完本地文件读取、domain/slug 与本体子集校验后停：不取令牌、不发请求，打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml` |
| `--limit <N>` | `golden list` | 正整数，拼成 `?limit=N` 截断条数 |
| 无开关 | `whoami` | 无位置参数、无开关；只读查网关 `/me` 打印账号 JSON |
| `--version` | 全局 | 打印 `qtcloud-meta {Cargo 包版本}`（如 `qtcloud-meta 0.1.1-beta.1`） |
| `--entity <slug>` | `golden create`、`golden list`、`golden get`、`golden index` | `golden create` 必填，与 `--domain` 一起决定 `POST /domains/{domain}/golden/{slug}` 路由；只读命令也必填，决定 GET 路径；不传在本地报错并列出可用 slug（`category`、`ontology`、`golden`） |
| `--domain <domain>` | `golden create`、`golden list/get/index`、`mapping get`、`quarantine list/get`、`ontology get` | 写口与所有读口必填（`ontology list` 可省）；不传在本地报错并列出可用域（`meta`、`pay`）；`golden create` 与 `--entity` 决定路由 |
| `--domain <domain>` | `ontology list` | 可选；不给时 GET `/domains` 列全部域，给了则 GET `/domains/{domain}/ontology` 只列该域本体 |
| `--domain <domain>` | `ontology update` | 可选；给了须与文件内 `domain` 一致，不一致在本地报错、不发请求；目标路径始终由文件内 `domain` + `slug` 定 |
| 无开关 | `ontology update` | 参数只有单个本体文件（另有可选 `--domain` / `--dry-run`）；先本地按本体子集校验，再按文件内 domain + slug 原文整份 PUT `/domains/{domain}/ontology/{slug}`，成功打印 `已更新：{object}` |
| 无开关 | 只读命令 | `ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get` 只读 GET 对应路径并原样打印返回内容；基址从环境变量取，免鉴权 |

· 格式校验位置：`between`、`calibrate`、`ontology validate`、`golden validate` 在装载前校验；`within` 在装载并装配报告之后按格式分支校验。
· `--out` 与 `--strict` 同时用：报告先写入文件，再以严格模式返回错误。

—

15. 错误与退出码
| 场景 | 错误信息（stderr 前缀「错误：」或报告内） | 退出码 |
|:--|:--|:--|
| 成功（含 `between` 缺规则停机） | 无错误 | 0 |
| 范式未注册（`within`） | 范式「<id>」未注册：examples/paradigm/<id>.yaml 不存在，内置表里也没有这一项 | 1 |
| 范式未注册（`between`） | 先输出「未注册，停」报告；范式「<id>」未注册，停 | 1 |
| 本体解析失败 / 边端点不在 concepts | 范式「<id>」的本体解析失败：… / 边 <kind> 的起点/终点 <name> 不在 concepts 里 | 1 |
| 映射表或本体文件解析失败 | 映射表解析失败：… / 标准表解析失败：… | 1 |
| 读取文件失败 | 读取 <路径> 失败：… / <路径> 解析失败：… | 1 |
| 输出格式未知 | 未知输出格式 <值>，只支持 md 或 json | 1 |
| 写 `--out` 失败 | 写入 <路径> 失败：… | 1 |
| 标准表自检失败 | 标准表没有属性 / 属性 <名> 重复 / category 不是英文机器名 / type 不是 OpenAPI 数据类型 / pattern 编译失败 / enum 是空的 | 1 |
| 未知公理类型或约束 | 未知的公理类型 <类型> / constraint 只支持 min: N，收到 …（进领域公理失败项） | 0（`within --strict` 时 1） |
| `within --strict` 有公理失败 | 严格模式：有 N 条公理失败 | 1 |
| `calibrate --strict` 有属性失败 | 严格模式：有 N 处属性校准失败 | 1 |
| `ontology validate --strict` 有本体不合规 | 严格模式：有 N 份本体不合规 | 1 |
| `ontology validate` 目录无 `.yaml` | 目录 <路径> 里没有 .yaml 文件 | 1 |
| `golden validate --strict` 有黄金记录不合规 | 严格模式：有 N 条黄金记录不合规 | 1 |
| `golden validate --pending --strict` 有待判数据不合规 | 严格模式：有 N 条待判数据不合规 | 1 |
| `golden validate` 本体不合规 | 本体不合规（N 处）：先跑 qtcloud-meta ontology validate <源> 检查 | 1 |
| `golden validate` 没有可校验的黄金记录 / 待判数据、目录无 .json | 没有可校验的黄金记录 / 没有可校验的待判数据 / 目录 <路径> 里没有 .json 文件 | 1 |
| `golden validate` `--ontology` 与 `--domain/--entity` 混用，或只给 `--domain` / 只给 `--entity` | --ontology 与 --domain/--entity 只能二选一 / --domain 与 --entity 必须同时给出 | 1 |
| `golden validate --domain/--entity` 取本体失败 | HTTP <状态码>：<code>：<message> 或 请求失败：… | 1 |
| `golden list/get/index` 缺 `--domain` / `--entity` 或值非法 | 缺少 --domain <domain>：… / 缺少 --entity <slug>：… / domain 格式不合法… / --entity 格式不合法… | 1 |
| `golden get` `mdm_id` 非法 | mdm_id 格式不合法（应形如 MDM-<1–2位大写字母>-{6位数字}），实为「…」 | 1 |
| `golden list --limit 0` | --limit 必须为正整数 | 1 |
| `mapping get` 参数非法 / `quarantine get` 名称非法 | source_sys / source_id 仅允许 [A-Za-z0-9_-]+ / 隔离对象名不合法（应以 .json 结尾且只含 [A-Za-z0-9._-]） | 1 |
| 只读资源命令 HTTP 非成功或空响应体 | HTTP <状态码>：<code>：<message> / 服务端返回空响应体 | 1 |
| `ontology update` `--dry-run` 预检通过 | stdout：预检通过（未写入）：{domain}/ontology/{slug}.yaml | 0 |
| `golden create` 缺 `--entity` | 缺少 --entity <slug>：指定实体本体 slug 后再提交（可用：category、ontology、golden） | 1 |
| `golden create` 缺 `--domain` | 缺少 --domain <domain>：指定域后再提交（可用：meta、pay） | 1 |
| `golden create` `--entity` 非法 | --entity 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `golden create` `--domain` 非法 | --domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `golden create` 无令牌 | 取令牌失败：<路径>：…，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录） | 1 |
| `golden create` 400（校验不过） | stdout：`<标签>：失败：HTTP 400：<code>：<message>`；stderr：`错误：有 F 条黄金记录提交失败` | 1 |
| `golden create` 401/502 等非成功状态 | stdout：`<标签>：失败：HTTP <状态码>：<code>：<message>`；stderr：`错误：有 F 条黄金记录提交失败` | 1 |
| `golden create` 本地 JSON 解析失败 / 空数组 / 非对象 | stdout：`<标签>：失败：JSON 解析失败：…` / `待提交数组为空` / `待判数据必须是 JSON 对象` | 1 |
| `golden create` 读文件失败 / 目录无 .json | 读取 <路径> 失败：… / 目录 <路径> 里没有 .json 文件 | 1 |
| `ontology update` 无令牌 | 取令牌失败：<路径>：…，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录） | 1 |
| `ontology update` 本地文件不可读 / 为空 / 缺 domain / domain 非法 / 缺 slug / slug 非法 | 读取 <路径> 失败：… / 本体文件 <路径> 为空 / 缺少 domain：本体文件顶层需有 domain 字段 / domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 / 缺少 slug：本体文件顶层需有 slug 字段 / slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `ontology update` 本地本体不合规（不发请求） | 本体不合规（N 处）：[规则] 字段：原因；… | 1 |
| `ontology update` `--domain` 与文件内 domain 不一致 | --domain 与文件内 domain 不一致：--domain=「…」，文件内 domain=「…」；不发请求 | 1 |
| `ontology list` / `get` HTTP 非成功或空响应体 | 错误：HTTP <状态码>：<code>：<message> / 服务端返回空响应体 | 1 |
| `ontology list` / `get` 域非法 | domain 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `ontology get` 缺 `--domain` | 缺少 --domain <domain>：指定域后再读取（可用：meta、pay） | 1 |
| `ontology get` slug 非法 | slug 格式不合法（应匹配 [a-z][a-z0-9-]*），实为「…」 | 1 |
| `ontology update` 400（本体不合规，未覆盖） | 错误：HTTP 400：validation_failed：<message> | 1 |
| `ontology update` 401/502 等非成功状态 | 错误：HTTP <状态码>：<code>：<message> | 1 |
| `whoami` 无令牌 | 取令牌失败：<路径>：…，先跑 qtcloud-auth login 登录身份云签发令牌（本命令不自动登录） | 1 |
| `whoami` 401/502 等非成功状态 | 错误：HTTP <状态码>：<code>：<message> | 1 |
| 位置参数缺失或未知选项 | clap 报错（stderr 用法提示） | 非 0 |

· 属性校准的校准失败是报告事实，不算命令错误；只有文件读不到、YAML 解析失败、标准自检不过或 `--strict` 命中才退出 1。
· 本体校验的不合规是报告事实，不算命令错误；只有文件读不到、YAML 解析失败或 `--strict` 命中才退出 1。
· 黄金记录与待判数据校验的不合规是报告事实，不算命令错误；只有本体不合规、文件读不到、目录无 `.json` 或 `--strict` 命中才退出 1。`golden validate` 默认只读本地；`--domain/--entity` 仅只读向服务端取本体，不写。
· `ontology update` 写入是整份替换（不合规 400 不覆盖）；客户端先按本体子集本地完整校验（不合规不发请求），再检文件可读、非空并从顶层取合法 domain 与 slug（`--domain` 给了须与文件内一致）；`--dry-run` 不取令牌不发请求；无令牌不发请求。`ontology list` / `ontology get`、`golden list/get/index`、`mapping get`、`quarantine list/get` 只读、免鉴权；先校域 / slug / 参数再发请求。
· `whoami` 只读查询，不自动登录；没有令牌不发请求，直接报错并指去 `qtcloud-auth login`。
· `golden create` 提交后由 provider 处理（校验、合并、进隔离、索引）；客户端默认不做本体校验、不做合并判断，逐条转报结果并在任一条失败时退出 1；无令牌时不发任何请求。需要提交前本地预检用 `golden validate --pending --domain/--entity`。
· 分析表默认向上找 `examples/...`，找到读文件、找不到回落内置快照；`--examples-dir` 给后只在指定目录找，报告与提示按指定目录口径写。

—

16. 示例（节选）
16.1 范式内（JSON 为节选）
```bash
qtcloud-meta paradigm within qtcloud-meta-cli-category --format json
```

```json
{
  "category": "QtcloudMetaCliCategory",
  "source": "src/cli/src/paradigm/{within.rs, common.rs, between/unify.rs, between/common.rs} 的模块结构",
  "trace": [
    { "name": "装载", "status": "Done", "note": "本体表来源：文件 <路径>/examples/paradigm/qtcloud-meta-cli-category.yaml" },
    { "name": "分析", "status": "Done" }
  ],
  "results": {
    "loaded": {
      "objects": [{ "name": "OntologyDef", "label": { "zh": "本体定义" } }],
      "morphisms": [{ "kind": "HasConcepts", "from": "OntologyDef", "to": "ConceptDef" }],
      "counts": { "objects": 16, "declared": 13, "identities": 16, "total_morphisms": 29 }
    },
    "analyzed": {
      "groups": [{ "label": "范式定律", "total": 2, "passed": 2, "failed": 0, "failures": [] }],
      "composable_pairs": 0,
      "derived": [],
      "derived_reason": "没有任何两条关系首尾相接（前一条的终点不是后一条的起点），结构上接不上——补配置也没用，要补能接上的关系"
    }
  },
  "relations": [{ "from": "OntologyDef", "kind": "HasConcepts", "to": "ConceptDef", "derived": false }],
  "conclusion": ["…"]
}
```

16.2 范式间（有表）
```bash
qtcloud-meta paradigm between qtcloud-code-cli qtcloud-work-cli
```

```text
# 范式间报告：QtcloudCodeCli → QtcloudWorkCli
- 1 选定范式：QtcloudCodeCli，本体承诺 ContractConfig、CodeConfig、…
- 2 映射翻译：查到 6 条规则
- 3 冲突检查：无 true_conflict 记录，按主文档继续
- 5 输出结论：6 条断言翻到「QtcloudWorkCli」
- 结论：ContractConfig → Artifact；CodeConfig → Criterion；AlignResult → Outcome；CodeEvidence → WorkRecord；CodeSymbolTable → Catalog；CodeSymbol → Entry
```

16.3 范式间（反向无表，停在第 4 步，退出码 0）
```bash
qtcloud-meta paradigm between qtcloud-work-cli qtcloud-code-cli
```

```text
# 范式间报告：QtcloudWorkCli → QtcloudCodeCli
- 1 选定范式：QtcloudWorkCli，本体承诺 Workspace、Workflow、…
- 2 映射翻译：QtcloudWorkCli → QtcloudCodeCli 没有映射规则
- 4 规则缺失：生成 change_request cr-map-QtcloudWorkCli-QtcloudCodeCli；…
- 挂起：cr-map-QtcloudWorkCli-QtcloudCodeCli 等人类定义规则
```

16.4 属性校准
```bash
qtcloud-meta property calibrate your-table.yaml --strict
```

```text
# 属性校准报告：qtcloud-property-standard

- 装载：标准表来源：文件 <路径>/examples/property/standard.yaml
- 标准自检：20 条属性：type 都是 OpenAPI 类型，pattern 编译得过，枚举非空
- 校准：1 个文件：命中 2 处，通过 1，失败 1，待收录 3 处

## 校准
- 1 个文件，命中标准属性 2 处：通过 1，失败 1
  - 失败：your-table.yaml::label：type 应为 string，实为对象
- 标准外字段 3 处（待收录）：
  - your-table.yaml::meta
  …

## 结论
1. 命中标准属性 2 处：通过 1，失败 1；标准外字段 3 处。
2. …
```

（`--strict` 且失败 1 处：报告先输出，stderr 打「错误：严格模式：有 1 处属性校准失败」，退出码 1。）

16.5 本体校验
```bash
qtcloud-meta ontology validate examples/ontology/category.yaml
```

```text
# 本体校验报告：examples/ontology/category.yaml

- 装载：读取 1 个本体文件
- 校验：逐项核 domain、slug、id_prefix、实体、识别字段、on_conflict、属性子集与通用约束

## 校验结果
- 1 个文件：合规 1，不合规 0，不合规项 0 处

### examples/ontology/category.yaml：合规
- domain：meta
- slug：category
- 实体：范畴
- id_prefix：MDM-F-
- 识别字段：name（on_conflict: quarantine）
- 属性（6）：name（type=string，required，unique）；label（type=string，required）；grid（type=enum，values=statement、procedural、ungridded）；row（type=string）；col（type=string）；role（type=string）
- 约束（2）：grid=ungridded 时 role 必填；label 不可为空

## 结论
1. 1 份本体全部合规：域、实体、识别字段、属性清单与约束都落在子集内。
2. 不合规项按规则、字段、原因逐条列在下面；改本体后复跑即接上。
3. relations 保留在 YAML 中，不解析、不参与判定。
```

不合规时多出「不合规项」清单，如：

```text
### demo.yaml：不合规（1 处）
- …
- 不合规项：
  - [identity.by] identity.by：识别字段 name 未声明 unique: true
```

（`--strict` 且不合规 1 份：报告先输出，stderr 打「错误：严格模式：有 1 份本体不合规」，退出码 1。）

16.6 黄金记录校验
```bash
qtcloud-meta golden validate ./MDM-F-000001.json --strict
```

```text
# 黄金记录校验报告：./MDM-F-000001.json

- 装载：读取 1 条黄金记录；本体来源：文件 <路径>/examples/ontology/category.yaml
- 校验：逐条核 mdm_id、本体属性（required/type/enum/pattern/通用约束）、sources[] 与 updated_at

## 校验结果
- 1 条：合规 1，不合规 0，不合规项 0 处

### ./MDM-F-000001.json：合规
- mdm_id：MDM-F-000001

## 结论
1. 1 条黄金记录全部合规：mdm_id、本体属性、sources[] 与 updated_at 都通过。
2. 不合规项按规则、字段、原因逐条列在下面；改黄金记录后复跑即接上。
3. 校验只读本地黄金记录，不提交、不写入对象存储；提交用 golden create，处理后由服务端完成。
4. 本体来源缺省是 examples/ontology/category.yaml（meta/category）；跨域校验用 --domain/--entity 从服务端取本体，或用 --ontology 指定。
```

不满意时逐条列不合规项，如：

```text
### demo.json：不合规（2 处）
- mdm_id：（未解析到）
- 不合规项：
  - [mdm_id] mdm_id：mdm_id 应形如 MDM-<1–2位大写字母>-{6位数字}，实为「MDM-F-123」
  - [required] sources：sources 必填且不能为空
```

（`--strict` 且不合规 1 条：报告先输出，stderr 打「错误：严格模式：有 1 条黄金记录不合规」，退出码 1。）

16.7 账号查询

```bash
qtcloud-meta whoami
```

```json
{"sub":"u1","username":"alice","email":"alice@example.com"}
```

16.8 黄金记录提交（`--entity` 指定实体 slug）

```bash
qtcloud-meta golden create ./pending/category.json --entity category --domain meta --domain meta
```

```text
./pending/category.json[0]：MDM-F-000001：created
./pending/category.json[1]：MDM-F-000002：merged
汇总：共 2 条，成功 2（created 1，merged 1），失败 0
```

16.9 本体写入

```bash
qtcloud-meta ontology update examples/ontology/category.yaml   # 因文件内 domain: meta，写向 meta 域；也可显式加 --domain meta
```

```text
已更新：meta/ontology/category.yaml
```

失败时 stderr：`错误：HTTP 400：validation_failed：约束「role 不可重复」语法不合法`，退出码 1，服务端原本体不被覆盖。

16.10 本体列表与读取

```bash
qtcloud-meta ontology list
qtcloud-meta ontology list --domain meta
qtcloud-meta ontology get category --domain meta
```

`ontology list` 不给 `--domain` 时 GET `/domains` 原样打印全部域；给 `--domain meta` 时 GET `/domains/meta/ontology` 只列该域本体；`ontology get category --domain meta` 原样打印 `meta/ontology/category.yaml` 的 YAML 原文。
