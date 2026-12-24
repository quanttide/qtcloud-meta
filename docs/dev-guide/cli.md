命令行工程指南（cli）

项 内容
端位 cli（命令名 `qtcloud-meta`，包名 `qtcloud-meta-cli`）
状态 已实现并发布 0.1.1-rc.1（领域隔离：元云自己的域名是 `meta`，支付云是 `pay`，路径一律带域段 `/domains/{domain}/…`）；四条分析/本体校验命令，外加 `ontology update` 本体写入（本地预检与 `--dry-run`）、`ontology list` / `ontology get`、`golden validate`（黄金记录与 `--pending` 待判数据）、`golden create`、`golden list` / `golden get` / `golden index`、`mapping get`、`quarantine list` / `quarantine get`、`whoami` 与 `--version`；三份自举本体（category / ontology / golden）内建快照，提交后处理与服务端本体校验都在服务端完成，本体写入只有整份替换（无审批流），`between` 拆分尚未实现；判据与 provider 共用 `fixtures/conformance/` 夹具
工程位置 `src/cli/`
事实源 `src/cli/src/` 源码与 `src/cli/Cargo.toml`；详细篇见 `src/cli/docs/`（现行细节篇，均标 `clarifying` 过程稿）
对应接口参考 [api-references/cli.md](../api-references/cli.md)

本文按同目录 `provider.md` 的形状写：给要改 qtcloud-meta CLI 的人看。包内 `src/cli/docs/dev-guide/` 有更细的实现篇（范式内、范式间、共用报告结构、子范畴定性），两者不矛盾时以源码为准。

—

1. 定位与边界

1.1 定位

· 系统的元认知工具：把「什么算一致」立成概念体系，拿命令行去照系统写下的资料。
· 分析/校验/数据/账号命令已实现：`paradigm within`（范式内）、`paradigm between`（范式间）、`property calibrate`（属性校准）、`ontology validate`（本体校验）、`ontology update`（本体写入）、`ontology list`（本体列表）、`ontology get`（本体读取）、`golden validate`（黄金记录/待判数据校验）、`golden create`（黄金记录提交）、`golden list` / `golden get` / `golden index`（黄金记录与索引读）、`mapping get`（映射读）、`quarantine list` / `quarantine get`（隔离区读）、`whoami`（qtcloud-auth 账号查询）与 `--version`（版本查询）。
· 只出事实不做裁决：分析/校验命令报告列事实与轨迹，判断由拿报告的一侧做；规则写死，不调 LLM。资源名只认本体、黄金记录这类原始建模资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`）；CRUD 动作词用 REST 五词，非 CRUD 保留原动词（`validate` 等）。

1.2 边界

· 分析与校验命令默认纯本地计算：只读本地 YAML/JSON 表与命令行给出的文件，不请求 provider、不联网、不调 LLM；`golden validate` 默认只读本地成型黄金记录，加 `--pending` 校待判数据外壳，给 `--domain/--entity` 时只读向服务端取本体；不提交、不写对象存储。
· `golden create <待判数据.json…> --entity <slug> --domain <domain>` 逐条 `POST <基址>/domains/{domain}/golden/{slug}` 提交待判数据（请求体 `{source_sys, source_id, data}`，`Authorization: *** 令牌），`--entity` 与 `--domain` 都必填：缺 `--entity` 在本地报错并列出可用 slug（`category`、`ontology`、`golden`），缺 `--domain` 本地报错并列出可用域（`meta`、`pay`），都不发请求；逐条打印 `mdm_id` + `created`/`merged` 或错误体并汇总；**提交后处理在服务端完成**（校验、合并、进隔离、索引都在 provider），客户端不做本体校验、不做合并判断、不直写对象存储；任何一条失败退出 1。
· `ontology update <本体.yaml> [--domain <domain>] [--dry-run]` 读本地本体 YAML 原文并从顶层 `domain` + `slug` 定目标路径，先在本地按本体子集完整校验（不合规本地报错、不发请求），再整份 `PUT <基址>/domains/{domain}/ontology/{slug}`（`Content-Type: application/yaml`，`Authorization` 带 `Bearer` 身份云令牌）；`--domain` 可省，给了且与文件内 `domain` 不一致在本地报错、不发请求；`--dry-run` 只做本地校验与路由预演，不取令牌、不发请求；合规 200 回 `{"object":"meta/ontology/category.yaml"}` 并打印 `已更新：{object}`，不合规 400 `validation_failed` 且不覆盖，失败按错误体返回 `HTTP 状态：code：message` 退出 1；写入是整份替换、服务端每次处理重读本体并再按同一子集校验，后续属性校验、识别字段与索引都跟着变。
· 只读命令 `ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get` 都走 provider 域段公开读口、只读免鉴权、原样打印返回内容；先校验域 / slug / `mdm_id` / source 标识 / 隔离对象名再发请求。
· `whoami`、`golden create` 与 `ontology update` 共用凭据读取与 HTTP 客户端：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌从共享凭据文件（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）按身份云地址键（网关基址去尾斜杠 + `/qtcloud-auth`）取；没有令牌直接报错并指去 `qtcloud-auth login`，不发请求、不自动登录。
· 分析/校验命令不写任何表：只读、只出报告。本体写入只有 `ontology update` 的整份替换（PUT 覆盖服务端原本体，无字段级合并、版本历史、回滚或审批流）；客户端不校本体，合规与否由服务端按第 4 节子集判。
· `between` 的拆分设计（`between unify` / `between interface`）未实施：`src/main.rs` 现在仍是一个 `between` 吃两个范式，对接型（函子校验）没有实现。
· 表是文件、快照保底：装载从当前目录向上最多 8 级找 `examples/<子目录>/`，找到读文件写路径进报告，找不到回落编译进二进制的快照并注明「内置快照」；`--examples-dir <目录>` 给后只在指定目录找（兼容 `<目录>/examples/...` 与 `<目录>/...`），不再向上搜索。

—

2. 工程结构

2.1 目录

```text
src/cli/
├── Cargo.toml / Cargo.lock / .gitignore
├── README.md / CHANGELOG.md / CONTRIBUTING.md
├── src/
│   ├── main.rs                 参数解析与退出码（含 --version）
│   ├── lib.rs                  库入口，导出 paradigm、golden、golden_create、golden_read、mapping_read、quarantine_read、ontology_update、ontology_read 与 whoami
│   ├── golden.rs               黄金记录/待判数据校验：读 JSON、按本体与规格第 5.2 节或待判外壳逐条核、报告
│   ├── golden_create.rs         黄金记录提交：读待判数据、按 --domain 与 --entity slug 逐条 POST /domains/{domain}/golden/{slug}、逐条转报与汇总
│   ├── golden_read.rs           黄金记录只读：golden list（?limit=）/ golden get / golden index
│   ├── mapping_read.rs          映射只读：mapping get <source_sys> <source_id>
│   ├── quarantine_read.rs       隔离区只读：quarantine list / quarantine get
│   ├── ontology_update.rs       本体写入：读本地本体原文并本地校验、PUT /domains/{domain}/ontology/{slug}（--dry-run 只预检）
│   ├── ontology_read.rs         本体读取：ontology list / ontology get，原样打印；提供共用只读 fetch_text
│   ├── whoami.rs               账号查询：读共享凭据取令牌、GET /me、打印账号 JSON（与提交、写入、只读命令共用 HTTP 客户端）
│   └── paradigm/
│       ├── mod.rs              导出 within / between / property / common
│       ├── common.rs           共用 Report / Step / Results / 渲染出口 / 向上找表
│       ├── within.rs           范式内：本体装载、构造、分析、报告
│       ├── property.rs         属性校准：标准表装载、自检、逐键核对、报告
│       ├── ontology.rs         本体校验：本体子集规则逐项核、报告
│       └── between/
│           ├── mod.rs          只做再导出（外部入口仍是 between::run）
│           ├── common.rs       五步骨架、change_request、三张表读取
│           └── unify.rs        融合型语义：映射、冲突、结论
├── examples/
│   ├── paradigm/*.yaml         本体正本（三份）
│   ├── between/*.yaml          映射表正本（三条走向）
│   ├── property/standard.yaml  标准属性表正本
│   ├── ontology/category.yaml  自举本体：范畴（domain: meta、slug: category、id_prefix: MDM-F-）
│   ├── ontology/ontology.yaml  自举本体：本体（domain: meta、slug: ontology、id_prefix: MDM-O-）
│   ├── ontology/golden.yaml    自举本体：黄金记录（domain: meta、slug: golden、id_prefix: MDM-G-）
│   ├── golden/category.json    范畴黄金记录示例（按自举本体校验）
│   ├── paradigm_within.rs      调用示例
│   └── paradigm_between.rs     调用示例
├── tests/
│   ├── ontology_cli.rs         本体校验命令进程级测试（退出码与输出）
│   ├── golden_cli.rs           黄金记录校验命令进程级测试（合规、违规、--strict、--ontology）
│   ├── golden_create_cli.rs    黄金记录提交命令进程级测试（本机假网关：201 汇总、400/401、无令牌、目录、基址）
│   ├── ontology_update_cli.rs  本体写入命令进程级测试（本机假网关：按 domain+slug 的 PUT 原文与 Bearer、200/400/401、无令牌、空/缺失/缺 domain/缺 slug/domain 不一致文件、基址）
│   ├── ontology_read_cli.rs    本体读取命令进程级测试（本机假网关：list 全量/按域、get 按域与 slug、原文输出、404、缺域、非法域或 slug）
│   ├── golden_pending_cli.rs   golden validate --pending / --domain --entity 进程级测试
│   ├── read_cli.rs             golden list/get/index、mapping get、quarantine list/get 与本地参数校验测试
│   ├── tables_cli.rs           --examples-dir 表目录参数测试
│   ├── version_cli.rs          --version 测试
│   ├── conformance_cli.rs      与 provider 共读 fixtures/conformance 的判据一致性测试
│   └── whoami_cli.rs           账号查询命令进程级测试（本机假网关，禁真实网络）
├── scripts/
│   ├── validate-version.sh     对齐 tag 与 Cargo.toml 版本
│   └── validate-changelog.sh   查 CHANGELOG 条目
└── docs/                       现行详细文档组
```

2.2 模块职责

· `main.rs`：clap 解析 `paradigm` / `property` / `ontology`（`validate` / `update` / `list` / `get`）/ `golden`（`create` / `validate` / `list` / `get` / `index`）/ `mapping`（`get`）/ `quarantine`（`list` / `get`）子命令与 `whoami`，装 `Options`（或直接传文件列表、`--entity`、`--domain`、`--dry-run`、`--pending` 等），调各模块 `run()`，`finish` 把 `Result<(), String>` 转退出码；`--version` 由 clap 打印包版本。
· `lib.rs`：库入口，导出 `paradigm`、`golden`、`golden_create`、`golden_read`、`mapping_read`、`quarantine_read`、`ontology_update`、`ontology_read` 与 `whoami`；二进制与 `examples/` 共用这一层。
· `golden.rs`：`run` 选本体（默认 `examples/ontology/category.yaml`、`--ontology` 文件、`--domain/--entity` 只读从服务端取，回落内建 category 快照；先按 `ontology::validate_text` 同口径自检），按 `pending` 分流派：默认校成型黄金记录（`mdm_id` / 属性 / `sources[]` / `updated_at`），`--pending` 校待判数据（外壳 `source_sys`/`source_id`/可选 `synced_at`/`data` + 本体属性与约束）；报告挂 `results.golden`（含 `pending` 标志），`--strict` 有不合规退出 1。
· `ontology_update.rs`：`run(file, domain, dry_run)` 读文件、取 domain/slug、本地按本体子集完整校验（不合规报错不发请求）；`--dry-run` 打印预检通过后直接返回（不取令牌、不发请求）；否则取令牌并原样 `PUT <基址>/domains/{domain}/ontology/{slug}`，成功解析 `{object}` 打印 `已更新：{object}`，非成功按错误体返回 `HTTP 状态：code：message` 退出 1。
· `golden_read.rs` / `mapping_read.rs` / `quarantine_read.rs`：分别封装 `GET /domains/{domain}/golden/{slug}[?limit=]`、`.../{mdm_id}`、`.../index`；`.../mapping/{source_sys}/{source_id}`；`.../quarantine`、`.../quarantine/{name}`，先本地校参数，再经 `ontology_read::fetch_text` 原样打印，错误体解析复用 `whoami::describe_error`。
· `golden_create.rs`：`run(files, entity, domain)` 先校验 `--entity` 与 `--domain`（缺 entity 报错并列出 `ontology::builtin_slugs()`；缺 domain 报错并列出 `ontology::known_domains()`；非法本地报错、不发请求），复用 `whoami` 的 `base_url` / `auth_issuer` / `token` / `http_client` / `describe_error`；读本地待判数据（对象一条、数组拆多条、目录按文件名排序读 `.json`），逐条 `POST <基址>/domains/{domain}/golden/{slug}` 带 Authorization，成功解析 201 `{mdm_id, action}`，非成功按错误体打印；逐条打印并汇总 `created` / `merged` / 失败，任何一条失败返回错误（退出码 1）；提交后的校验、合并、进隔离、索引全在服务端。
· `whoami.rs`：从共享凭据文件按身份云地址键取令牌，只读 `reqwest::blocking` GET `<基址>/me` 带 Bearer 打印账号 JSON，非成功按 `error.{code,message}` 打印并退出 1；无令牌或文件/该节缺失直接报错并指去 `qtcloud-auth login`，不发请求；`http_client()` 是 `ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get`、`golden create` 与 `ontology update` 共用的客户端构造。
· `paradigm/common.rs`：一份 `Report`（`trace` 过程维度 + `results` 结果维度 + `relations` / `conclusion` / `pending`），Markdown 与 JSON 两个出口共用；`find_table_file` 负责向上找表。
· `paradigm/within.rs`：读本体 YAML（`OntologyDef` / `ConceptDef` / `EdgeDef` / `AxiomDef`），转成 `lau-category-theory` 的 `FiniteCategory`，跑范式定律、结构公理、领域公理、复合与派生。
· `paradigm/between/common.rs` 与 `unify.rs`：固定五步「选定范式 → 映射翻译 → 冲突检查 → 规则缺失 → 输出结论」；缺规则生成 `change_request` 停在原地，不算错误。
· `paradigm/property.rs`：读标准属性表（`Standard` / `PropertyDef`），先标准自检，再逐文件逐键核对；标准外字段进待收录清单。
· `paradigm/ontology.rs`：按 `provider.md` 第 4 节的本体子集逐项核（顶层 domain 必填且 `[a-z][a-z0-9-]*`、slug 只校格式且只在域内唯一、id_prefix 格式、实体名必填非空且不再硬编码、识别字段 required+unique、`on_conflict: quarantine`、属性 type 含 `list` 与键子集、通用约束语法解析与属性/取值核对）；目录输入展开全部 `.yaml`/`.yml`；三份自举本体快照 `BUILTIN_ONTOLOGIES`（`domain` 均为 `meta`）与 `builtin_slugs()` / `builtin_ontology()`、`KNOWN_DOMAINS` / `known_domains()`（`meta`、`pay`）、`is_valid_domain()` / `is_valid_slug()` / `is_valid_id_prefix()` / `read_domain()` / `read_slug()` 供其他模块复用；不合规项列规则、字段、原因，合规时交代 domain、slug、实体、id_prefix、识别字段、属性清单与约束；`relations` 不解析。

2.3 依赖

· `clap` 4（derive）：命令行。
· `lau-category-theory` 0.1.0：范式论底座（构造、恒等、复合、公理校验）。
· `serde` 1（derive）／`serde_json` 1／`serde_yml` 0.0：本体、表与报告的序列化；`serde_yaml` 已归档，用 `serde_yml`。
· `regex` 1：标准表的 `pattern` 校验。
· `reqwest` 0.12（`default-features = false`，开 `blocking` / `json` / `rustls-tls`）：`whoami`、`golden create` 与 `ontology update` 共用的 HTTP 客户端；走 rustls，不依赖系统 OpenSSL，不引 OSS SDK。
· 包元数据：edition 2024，license CC-BY-4.0，repository/homepage `https://github.com/quanttide/qtcloud-meta`。

—

3. 一份快照的调用链

以 `qtcloud-meta paradigm within qtcloud-work-cli --format json` 为例，命令 → 解析 → 分析 → 输出：

1. 解析（`src/main.rs`）：`Cli::parse()` → `Commands::Paradigm` → `ParadigmCommands::Within`，装 `within::Options { format, out, strict }`。

2. 装载（`src/paradigm/within.rs`）：`load_ontology_ex` 向上找 `examples/paradigm/qtcloud-work-cli.yaml`；找不到查内置表 `ONTOLOGIES`（三份 `include_str!` 快照）；都没有则报「范式未注册」。随后 `validate_ontology` 查每条边的两端都在 `concepts` 里。

3. 构造（`build_category`）：概念 → 对象，边 → 态射（名字 `kind#from->to`）；复合表只建到长度 3（声明边两两相接，再在两端各接一条声明边）。

4. 分析（`build_report`）：范式定律（恒等律、结合律）、结构公理（只对 `Subsumption` / `Parthood` / `Causation` / `Opposition` 四类）、领域公理（`axioms:`，目前只支持 `cardinality` 的 `min: N`）、复合与派生；装配成一份 `Report`。

5. 输出（`common::render_markdown` 或 `render_json`）：Markdown 按 `results` 里的维度选版式（`golden` → 黄金记录校验、`validated` → 本体校验、`calibrated` → 属性校准、`loaded` → 范式内、否则范式间）；JSON 是同一份 `Report` 的 `serde_json::to_string_pretty` 加换行。`--out` 给路径就写文件，否则打印到 stdout。

6. 退出（`main.rs` 的 `finish`）：`Ok(())` → 退出码 0；`Err(message)` → 向 stderr 打「错误：{message}」，退出码 1。`--strict` 且报告里有失败时，先输出报告再返回错误。

范式间与属性校准同一条链，差别只在装载与分析：

· `paradigm between`：`between::run` → `common::drive` 校验格式、经 `registered` 读两端本体（未注册写「未注册，停」报告并返回错误）→ `unify::run` 读映射表 `examples/between/<源>--<目标>.yaml` → `build_report` 五步装配 → `emit` 写 stdout 或 `--out`。缺规则是停机位：返回 `Ok(())`，报告 `pending` 写 `cr-map-<源名>-<目标名>`。
· `property calibrate`：`property::run` → `load_standard` 读 `examples/property/standard.yaml`（文件优先、快照保底）并 `standard_self_check` → 逐文件 `calibrate_text` / `walk` / `check_value` → `build_report` → 渲染输出 → `--strict` 判失败。
· `ontology validate`：`ontology::run` → `collect_files` 展开文件/目录 → 逐份 `validate_text`（YAML → `Value`，按子集规则核 domain / slug / id_prefix / entity / attributes / identity / constraints）→ `build_report` 挂 `results.validated` → 渲染输出 → `--strict` 有不合规转非零。
· `ontology_update`：`ontology_update::run(&file, domain.as_deref(), dry_run)`：`read_ontology` 读原文 → `ontology::read_domain` / `read_slug` 取顶层 domain 与 slug → `--domain` 一致校验 → `ontology::validate_text` 本地完整校验（不合规报错，不发请求）→ `--dry-run` 打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml` 并返回 → 否则 `whoami::{base_url, auth_issuer, token}` 取基址与令牌 → 原样 `PUT <基址>/domains/{domain}/ontology/{slug}` 带 Bearer → 200 解析 `{object}` 打印 `已更新：{object}`，非成功按 `describe_error` 返回 `Err`。
· 只读资源：`ontology_read::{list,get}`、`golden_read::{list,get,index}`、`mapping_read::get`、`quarantine_read::{list,get}` 先本地校域 / slug / `mdm_id` / source / 隔离对象名，再经 `ontology_read::fetch_text` GET 对应域段路径并原样打印；非成功按 `describe_error` 返回 `Err`。
· `golden validate`：`golden::run(&files, &options)`：`load_rules` 按 `--ontology` / `--domain`+`--entity` / 缺省本地文件选本体并 `ontology::validate_text` 自检 → `collect_validations(..., pending)` 展开文件/目录 → `pending` 时 `validate_pending_value` 校外壳与 `validate_attributes`，否则 `validate_value` 校黄金记录 → `build_report` / `build_pending_report` 挂 `results.golden`（含 `pending`）→ 渲染输出 → `--strict` 有不合规转非零。
· `golden create`：`main.rs` 的 `Commands::Golden` → `GoldenCommands::Create { files, entity, domain }` → `golden_create::run(&files, entity.as_deref(), domain.as_deref())`：先校验 `--entity` 与 `--domain`（缺 entity 报错并列出可用 slug；缺 domain 报错并列出可用域；非法本地报错）→ 复用 `whoami::{base_url, auth_issuer, token, http_client}` 取基址、凭据节与令牌（无令牌直接报错、不发请求）→ `collect_submissions` 展开文件/目录 → 逐条 `POST <基址>/domains/{domain}/golden/{slug}` 带 Bearer → 成功解析 201 `{mdm_id, action}`，非成功按 `describe_error` 打印，本地解析失败也算失败项 → 逐条打印并汇总 → 失败数 > 0 返回 `Err`，退出码 1。
· `whoami`：`main.rs` 的 `Commands::Whoami` → `whoami::run()`：`base_url()` 取 `QTCLOUD_META_API_BASE_URL`，`auth_issuer` 拼凭据节键，`token()` 读凭据文件（缺文件/缺节直接报错并指去 `qtcloud-auth login`），`http_client()` 建客户端，GET `<基址>/me` 带 Bearer，成功打印响应体、非成功按 `describe_error` 打印并返回 `Err`。进程级测试用本机 `TcpListener` 假网关，不碰真实网络；`golden create` 与 `ontology update` 的进程级测试同款假网关。

—

4. 加一个子命令或一条分析规则

4.1 加一个子命令

1. 在 `src/main.rs` 的 `Commands` / `ParadigmCommands` / `PropertyCommands` / `OntologyCommands` / `GoldenCommands` 里加 clap 变体与字段；选项沿用现有风格：`#[arg(long, default_value = "md")] format`、`#[arg(long)] out`、`#[arg(long)] strict`。对象资源形态 `<资源> <动作> [定位]`，资源名只用原始建模里的资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`），动作是非 CRUD 的 `validate` 时与 `ontology validate` 同口径；分析类命令保留原动词。
2. 在 `src/paradigm/` 下新建模块，实现 `pub fn run(..., &Options) -> Result<(), String>`；`Options` 与报告结构照现有模块放在自己文件里。资源类命令（如 `golden`）与 `whoami` 放 `src/<资源>.rs`，报告仍走 `common::Report`。
3. 在 `src/paradigm/mod.rs` 加 `pub mod ...;`；如需外部调用再在 `lib.rs` 可达。
4. 报告走 `common::Report`；如果在 `results` 里加新维度，改 `common.rs` 的 `Results` 字段、`render_markdown` 的分派分支，并配一个版式函数（如 `golden` 维配 `render_golden`）。
5. 表放 `examples/<子目录>/`；要带内置快照就在模块里 `include_str!` 注册，读表复用 `common::find_table_file` 与 `between/common.rs::load_table` 的写法。
6. 在模块里补 `#[cfg(test)]` 测试，并同步 `src/cli/docs/` 与仓库 `docs/` 两份文档（本文件与 [api-references/cli.md](../api-references/cli.md)）。

4.2 加一条分析规则

· 范式内（`src/paradigm/within.rs`）：新结构公理种类改 `STRUCTURAL_KINDS`；新领域公理类型改 `check_axiom` 的分支与 `parse_min` 一类约束解析；新报告字段改本文件的结果结构体与 `build_report`，并改 `common.rs` 的 `render_within`。
· 范式间（`src/paradigm/between/`）：五步骨架、`Narration`、`assemble_report`、`change_request_id`、缺规则填表提示都在 `common.rs`；融合型自己的映射读取、冲突判定与结论在 `unify.rs`。将来加对接型照此分工多一个模块，共享层不动。映射表 schema 在 `unify.rs` 的 `BetweenDef` / `MappingDef` / `ConflictDef`。
· 属性校准（`src/paradigm/property.rs`）：标准自检项改 `standard_self_check`；单处值校验改 `check_value`（目前只实现 `type == "string"` 的 `enum` / `pattern` / `format: uuid`）；走查范围改 `walk`；标准表 schema 在 `Standard` / `PropertyDef`。
· 本体校验（`src/paradigm/ontology.rs`）：子集判据改 `validate_text` / `check_scalar_field` / `check_attribute` / `check_identity` / `parse_constraint` / `constraint_problems`（允许类型含 list 与属性键是文件头常量，domain / slug / id_prefix 正则、`KNOWN_DOMAINS` 与三份内建快照也在文件头；约束按通用语法解析并核对属性与取值）；校验结果结构在 `OntologyValidation` / `Violation` / `ValidatedInfo`。获客/路由规则在 `is_valid_domain` / `is_valid_slug` / `read_domain` / `read_slug` / `known_domains`。
· 黄金记录校验（`src/golden.rs`）：规则来自 `rules_from_ontology`（复用本体校验结果）；字段判据改 `validate_mdm_id` / `validate_attributes`（含 list 字符串数组与非空元素）/ `validate_sources` / `is_rfc3339` / `is_empty_value`；结果结构在 `GoldenValidation` / `GoldenValidatedInfo`（报告挂 `results.golden`，渲染在 `common.rs::render_golden`）。
· 黄金记录提交（`src/golden_create.rs`）：输入展开改 `collect_submissions` / `expand_text`；响应解析改 `parse_accepted`（`{mdm_id, action}`）；`--entity` / `--domain` 校验与路由在 `run`（缺省报错分别列出 `builtin_slugs()` / `known_domains()`），凭据、基址、客户端与错误体解析复用 `whoami.rs`，不要另写一份。
· 本体写入（`src/ontology_update.rs`）：本地读取改 `read_ontology`（不可读/为空本地报错）；`ontology::read_domain` / `read_slug` 取 domain 与 slug 并拼 `/domains/{domain}/ontology/{slug}`；响应解析改 `parse_updated`（`{object}`）；单次 PUT、打印 `已更新：{object}` 与错误返回在 `run`，凭据、基址、客户端与错误体解析复用 `whoami.rs`，不要另写一份。
· 本体读取（`src/ontology_read.rs`）：`list(domain)` / `get(slug, domain)` 走同一 `fetch_and_print`，只读免鉴权；domain / slug 合法性与错误体解析复用 `ontology.rs` / `whoami.rs`，不要另写一份。
· 五份报告共用的字段在 `src/paradigm/common.rs` 的 `Report` / `Step` / `Results`，改一处五个出口同步。

—

5. 测试与验收

本地四条（与发布门禁逐字一致）：

```bash
cd src/cli
cargo build --locked
cargo test --locked
cargo clippy --all-targets --locked -- -D warnings
cargo fmt --check
```

· 测试 100 条：单元 45（范式内 4、范式间 3、属性校准 9、本体校验 13、黄金记录校验 9、黄金记录提交 2、本体写入 2、账号查询 3）＋进程/集成 55（本体校验 5、本体读取 7、黄金记录校验 5、黄金记录提交 8、待判校验 4、本体写入 13、只读资源 5、表目录 2、版本 1、一致性夹具 1、账号查询 4）；名单跑 `cargo test -- --list` 看。
· 发布门另加 `cargo publish --dry-run --locked`。
· 手动看报告：

```bash
cd src/cli
cargo run -- paradigm within qtcloud-work-cli [--format json] [--out <路径>] [--strict]
cargo run -- paradigm between qtcloud-code-cli qtcloud-work-cli
cargo run -- property calibrate your-table.yaml
cargo run -- ontology validate examples/ontology [--format json] [--out <路径>] [--strict]
cargo run -- golden validate examples/golden/category.json [--ontology examples/ontology/category.yaml] [--format json] [--out <路径>] [--strict]
cargo run -- golden validate ./pending.json --pending --domain meta --entity category [--format json] [--strict]
cargo run -- paradigm within qtcloud-work-cli --examples-dir examples
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- ontology list
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- ontology list --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- ontology get category --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- golden list --entity category --domain meta --limit 2
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- golden get MDM-F-000001 --entity category --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- golden index --entity category --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- mapping get gallery Report --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- quarantine list --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 QTCLOUD_CREDENTIALS=./creds.json cargo run -- golden create ./pending/category.json --entity category --domain meta
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 QTCLOUD_CREDENTIALS=./creds.json cargo run -- ontology update examples/ontology/category.yaml
cargo run -- ontology update examples/ontology/category.yaml --dry-run
cargo run -- --version
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 QTCLOUD_CREDENTIALS=./creds.json cargo run -- whoami
cargo run --example paradigm_within
cargo run --example paradigm_between
```

· 门禁在 `.github/workflows/release-cli.yml` 的 `quality-gates` 作业：`cargo fmt --check`、`cargo test --locked`、`cargo clippy --all-targets --locked -- -D warnings`、`cargo publish --dry-run --locked`。

—

6. 发布

· 推 tag `cli/v<版本>`（如 `cli/v0.1.0-beta.3`）触发 `release-cli` 流水线，五个作业依次：
  1. `check`：`scripts/validate-version.sh` 校验 tag 版本与 `Cargo.toml` 的 `version` 一致；`scripts/validate-changelog.sh` 要求 `CHANGELOG.md` 有 `## [<版本>]` 小节。
  2. `quality-gates`：上文四条（fmt、test、clippy、publish dry-run）。
  3. `build-binaries`：两平台矩阵构建——`x86_64-unknown-linux-gnu`、`x86_64-pc-windows-msvc`（macOS 不造二进制：`macos-latest` 常排队后被取消会拖红发布链，macOS 用户用 `cargo install qtcloud-meta-cli`）。
  4. `upload-release-assets`：附件名规整为 `qtcloud-meta-linux-x86_64`、`qtcloud-meta-windows-x86_64.exe`；建或复用 GitHub Release；版本含 `-alpha` / `-beta` / `-rc` 标 prerelease（`if: always() && check 成功`，个别构建异常不拖累已成功产物上传）。
  5. `publish-crate`：发 crates.io（包名 `qtcloud-meta-cli`）；先查该版本是否已存在，已存在则跳过，否则 `cargo publish --locked`。
· 发版前对齐三样：`Cargo.toml` 的 `version` 与 tag 一致、`CHANGELOG.md` 有对应条目、工作区干净。
· crates.io 安装口径：`cargo install qtcloud-meta-cli`，装完得到 `qtcloud-meta` 命令。
· 一次 `git push` 超过 3 个标签时 GitHub Actions 不触发 workflow（多端位同号标签要逐个或分次 push），见 `CONTRIBUTING.md`。

—

7. 边界与不做的事

· 分析命令与 `golden validate` 纯本地、不联网、不调 LLM；报告只出事实，不做裁决、不写表。
· `golden create` 只把待判数据按 `--domain` 与 `--entity` slug 提交到 provider `/domains/{domain}/golden/{slug}`：提交后的校验、合并、进隔离与索引在服务端完成，客户端不直写对象存储、默认不做本体校验/合并判断、不操作非原始建模资源名；缺 `--entity` / `--domain` 或没有令牌不发请求、不自动登录。需要提交前本地预检用 `golden validate --pending --domain/--entity`。`ontology update` 先在本地按本体子集完整校验再整份原文 PUT `/domains/{domain}/ontology/{slug}`（`--dry-run` 只预检）；`ontology list/get`、`golden list/get/index`、`mapping get`、`quarantine list/get` 只读对应 GET 路径；`golden validate` 默认只读本地黄金记录与本体，`--pending` 校待判数据，`--domain/--entity` 只读向服务端取本体；`whoami` 只读查 `/me`，不自动登录、不签发令牌。
· 本体写入只有 `ontology update`：整份 PUT 按 domain + slug 覆盖服务端对应本体（如 `meta/ontology/category.yaml`，不合规 400 不覆盖），客户端先本地同口径校验，无字段级合并/版本历史/回滚/审批流；分析命令不写任何表。
· 范式间只查表：映射表没有校验（`from` 不在源本体、`to` 不在目标本体都能通过），`between` 不跑 `within` 的任何检查；冲突类型只认 `true_conflict`，其它类型忽略、继续；翻完之后的结构校验（函子定律）未实现。
· 范式内公理类型只有 `cardinality` 的 `min: N`；结构公理只认四类规范关系；图性质（自环、互指、无边概念）不查。
· 属性校准只核 YAML（TOML 契约不在靶内），校准值校验只实现 `type: string`，其它 OpenAPI 类型不误报、按未实现处理；标准表自身被跳过（尺子不是测量对象）；标准外字段不算错，进待收录清单，`--strict` 只对失败生效。
· 本体校验按 provider 规格第 4 节的固定子集判：顶层 domain（`[a-z][a-z0-9-]*`，必填；`domain` 与 `slug` 一起唯一定位一份本体，`slug` 只在域内唯一）、slug（`[a-z][a-z0-9-]*`）与 id_prefix（`^MDM-[A-Z]{1,2}-$`）必填并按格式核，实体名不再硬编码（必填非空字符串），属性类型含 `list`（本体只写 `type: list`），约束按通用语法解析并核对属性与枚举取值（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`）；`relations` 保留但不解析、不参与判定；输入支持多份文件或目录（`.yaml`/`.yml`）；文件读不到或 YAML 解析失败算命令错误，不合规是报告事实，`--strict` 才转非零。
· 黄金记录校验按 provider 规格第 5.2 节黄金记录字段（`mdm_id`、属性同层、`sources[]`、`updated_at`）与第 4 节本体子集判，属性类型 `list` 须为非空字符串数组，约束空值含缺失/空白字符串/空数组；只读本地，不提交；不合规是报告事实，`--strict` 才转非零。黄金记录提交 `golden create` 按 `--domain` 与 `--entity` slug 逐条 POST `/domains/{domain}/golden/{slug}`，缺 `--entity` 本地报错并列出 `category`、`ontology`、`golden`，缺 `--domain` 本地报错并列出 `meta`、`pay`，服务端处理结果回 `created`/`merged` 或错误体，任一条失败退出 1。
· `src/cli/docs/` 内文档全部标 `clarifying`，按 `src/cli/CONTRIBUTING.md` 不是事实源；命令实现以 `src/cli` 代码为准。

—

8. 文档分工

· 命令面与报告字段：[api-references/cli.md](../api-references/cli.md)；用户用法：`src/cli/docs/user-guide/index.md`。
· 更细的实现篇：`src/cli/docs/dev-guide/index.md` 及 `paradigm/` 下五篇（为什么一个命令两个子命令、范式内实现、范式间实现与拆分、共用报告结构、融合型定性）。
· 端位表与发布口径：仓根 `README.md`、`CONTRIBUTING.md`。
· 主文档 `docs/` 是三层方案的事实源；命令实现以 `src/cli` 代码为准，文档跟代码同步改。
