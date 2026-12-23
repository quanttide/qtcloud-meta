命令行工程指南（cli）

项 内容
端位 cli（命令名 `qtcloud-meta`，包名 `qtcloud-meta-cli`）
状态 已实现并发布 0.1.0-beta.2；四条分析命令与 `record create` 记录提交命令可用，本体文件写入与 `between` 拆分尚未实现
工程位置 `src/cli/`
事实源 `src/cli/src/` 源码与 `src/cli/Cargo.toml`；详细篇见 `src/cli/docs/`（现行细节篇，均标 `clarifying` 过程稿）
对应接口参考 [api-references/cli.md](../api-references/cli.md)

本文按同目录 `provider.md` 的形状写：给要改 qtcloud-meta CLI 的人看。包内 `src/cli/docs/dev-guide/` 有更细的实现篇（范式内、范式间、共用报告结构、子范畴定性），两者不矛盾时以源码为准。

—

1. 定位与边界

1.1 定位

· 系统的元认知工具：把「什么算一致」立成概念体系，拿命令行去照系统写下的资料。
· 四条分析子命令与一条记录提交子命令已实现：`paradigm within`（范式内）、`paradigm between`（范式间）、`property calibrate`（属性校准）、`ontology validate`（本体校验）、`record create`（记录提交到网关 `/records`）。
· 分析命令只出事实不做裁决：报告列事实与轨迹，判断由拿报告的一侧做；规则写死，不调 LLM。记录提交把本地 JSON 逐条送网关，本体与属性校验由服务端做。

1.2 边界

· 分析命令纯本地计算：只读本地 YAML 表与命令行给出的 YAML 文件，不请求 provider、不联网、不调 LLM。
· `record create` 只走网关 `POST <基址>/records`（基址 `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta`，与 lite 同一口径）；不直连对象存储、不在 CLI 里做签名；客户端只做 JSON 可解析与必需字段（`source_sys` / `source_id` / `data`）存在性检查。
· 分析命令不写任何表：只读、只出报告。本体文件写入（录入、审批、写回本体）只有方案，命令未实现。
· `between` 的拆分设计（`between unify` / `between interface`）未实施：`src/main.rs` 现在仍是一个 `between` 吃两个范式，对接型（函子校验）没有实现。
· 表是文件、快照保底：装载从当前目录向上最多 8 级找 `examples/<子目录>/`，找到读文件写路径进报告，找不到回落编译进二进制的快照并注明「内置快照」。

—

2. 工程结构

2.1 目录

```text
src/cli/
├── Cargo.toml / Cargo.lock / .gitignore
├── README.md / CHANGELOG.md / CONTRIBUTING.md
├── src/
│   ├── main.rs                 参数解析与退出码
│   ├── lib.rs                  库入口，导出 paradigm 与 record
│   ├── record.rs               记录提交：读 JSON、必需字段预检、POST /records、汇总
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
│   ├── ontology/customer.yaml  本体子集样例（provider 规格第 4 节）
│   ├── paradigm_within.rs      调用示例
│   └── paradigm_between.rs     调用示例
├── tests/
│   ├── ontology_cli.rs         本体校验命令进程级测试（退出码与输出）
│   └── record_cli.rs           记录提交命令进程级测试（本机假网关，禁真实网络）
├── scripts/
│   ├── validate-version.sh     对齐 tag 与 Cargo.toml 版本
│   └── validate-changelog.sh   查 CHANGELOG 条目
└── docs/                       现行详细文档组
```

2.2 模块职责

· `main.rs`：clap 解析 `paradigm` / `property` / `ontology` / `record` 及子命令，装 `Options`（或直接传文件列表），调各模块 `run()`，`finish` 把 `Result<(), String>` 转退出码。
· `lib.rs`：库入口，`pub mod paradigm; pub mod record;`；二进制与 `examples/` 共用这一层。
· `record.rs`：`run_create` 读入文件/目录（对象一条、数组拆多条、目录按文件名排序读 `.json`），只做 JSON 可解析与 `source_sys` / `source_id` / `data` 必需字段预检，逐条 `reqwest::blocking` POST `<基址>/records`，201 取 `object` 记成功、非 201 按 `error.{code,message}` 记失败；逐条打印并汇总，有失败退出 1。
· `paradigm/common.rs`：一份 `Report`（`trace` 过程维度 + `results` 结果维度 + `relations` / `conclusion` / `pending`），Markdown 与 JSON 两个出口共用；`find_table_file` 负责向上找表。
· `paradigm/within.rs`：读本体 YAML（`OntologyDef` / `ConceptDef` / `EdgeDef` / `AxiomDef`），转成 `lau-category-theory` 的 `FiniteCategory`，跑范式定律、结构公理、领域公理、复合与派生。
· `paradigm/between/common.rs` 与 `unify.rs`：固定五步「选定范式 → 映射翻译 → 冲突检查 → 规则缺失 → 输出结论」；缺规则生成 `change_request` 停在原地，不算错误。
· `paradigm/property.rs`：读标准属性表（`Standard` / `PropertyDef`），先标准自检，再逐文件逐键核对；标准外字段进待收录清单。
· `paradigm/ontology.rs`：按 `provider.md` 第 4 节的本体子集逐项核（实体「客户」、识别字段 required+unique、`on_conflict: quarantine`、属性 type/键子集、两条白名单约束）；不合规项列规则、字段、原因，合规时交代解析出的实体、识别字段、属性清单与约束；`relations` 不解析。

2.3 依赖

· `clap` 4（derive）：命令行。
· `lau-category-theory` 0.1.0：范式论底座（构造、恒等、复合、公理校验）。
· `serde` 1（derive）／`serde_json` 1／`serde_yml` 0.0：本体、表与报告的序列化；`serde_yaml` 已归档，用 `serde_yml`。
· `regex` 1：标准表的 `pattern` 校验。
· `reqwest` 0.12（`default-features = false`，开 `blocking` / `json` / `rustls-tls`）：记录提交的 HTTP 客户端；走 rustls，不依赖系统 OpenSSL，不引 OSS SDK。
· 包元数据：edition 2024，license CC-BY-4.0，repository/homepage `https://github.com/quanttide/qtcloud-meta`。

—

3. 一份快照的调用链

以 `qtcloud-meta paradigm within qtcloud-work-cli --format json` 为例，命令 → 解析 → 分析 → 输出：

1. 解析（`src/main.rs`）：`Cli::parse()` → `Commands::Paradigm` → `ParadigmCommands::Within`，装 `within::Options { format, out, strict }`。

2. 装载（`src/paradigm/within.rs`）：`load_ontology_ex` 向上找 `examples/paradigm/qtcloud-work-cli.yaml`；找不到查内置表 `ONTOLOGIES`（三份 `include_str!` 快照）；都没有则报「范式未注册」。随后 `validate_ontology` 查每条边的两端都在 `concepts` 里。

3. 构造（`build_category`）：概念 → 对象，边 → 态射（名字 `kind#from->to`）；复合表只建到长度 3（声明边两两相接，再在两端各接一条声明边）。

4. 分析（`build_report`）：范式定律（恒等律、结合律）、结构公理（只对 `Subsumption` / `Parthood` / `Causation` / `Opposition` 四类）、领域公理（`axioms:`，目前只支持 `cardinality` 的 `min: N`）、复合与派生；装配成一份 `Report`。

5. 输出（`common::render_markdown` 或 `render_json`）：Markdown 按 `results` 里的维度选版式（`calibrated` → 属性校准、`loaded` → 范式内、否则范式间）；JSON 是同一份 `Report` 的 `serde_json::to_string_pretty` 加换行。`--out` 给路径就写文件，否则打印到 stdout。

6. 退出（`main.rs` 的 `finish`）：`Ok(())` → 退出码 0；`Err(message)` → 向 stderr 打「错误：{message}」，退出码 1。`--strict` 且报告里有失败时，先输出报告再返回错误。

范式间与属性校准同一条链，差别只在装载与分析：

· `paradigm between`：`between::run` → `common::drive` 校验格式、经 `registered` 读两端本体（未注册写「未注册，停」报告并返回错误）→ `unify::run` 读映射表 `examples/between/<源>--<目标>.yaml` → `build_report` 五步装配 → `emit` 写 stdout 或 `--out`。缺规则是停机位：返回 `Ok(())`，报告 `pending` 写 `cr-map-<源名>-<目标名>`。
· `property calibrate`：`property::run` → `load_standard` 读 `examples/property/standard.yaml`（文件优先、快照保底）并 `standard_self_check` → 逐文件 `calibrate_text` / `walk` / `check_value` → `build_report` → 渲染输出 → `--strict` 判失败。
· `ontology validate`：`ontology::run` → 逐文件 `validate_text`（YAML → `Value`，按子集规则核 entity / attributes / identity / constraints）→ `build_report` 挂 `results.validated` → 渲染输出 → `--strict` 有不合规转非零。
· `record create`：`main.rs` 的 `Commands::Record` → `RecordCommands::Create` → `record::run_create(&files)`：`collect_records` 展开文件/目录并预检 → `base_url()` 取 `QTCLOUD_META_API_BASE_URL`（缺省默认基址）拼 `/records` → `reqwest::blocking::Client` 逐条 `submit_one` POST → 逐条打印「已提交 / 失败」→ 打印汇总行 → 有失败返回 `Err`，`finish` 打 stderr 并退出 1。进程级测试用本机 `TcpListener` 假网关，不碰真实网络。

—

4. 加一个子命令或一条分析规则

4.1 加一个子命令

1. 在 `src/main.rs` 的 `Commands` / `ParadigmCommands` / `PropertyCommands` / `OntologyCommands` / `RecordCommands` 里加 clap 变体与字段；选项沿用现有风格：`#[arg(long, default_value = "md")] format`、`#[arg(long)] out`、`#[arg(long)] strict`。动作词只用 REST 五词 `list` / `get` / `create` / `update` / `delete`，对象资源形态 `<资源> <动作> [定位]`；分析类命令保留原动词。
2. 在 `src/paradigm/` 下新建模块，实现 `pub fn run(..., &Options) -> Result<(), String>`；`Options` 与报告结构照现有模块放在自己文件里。资源类命令（如 `record`）不走范式报告，直接放 `src/<资源>.rs`。
3. 在 `src/paradigm/mod.rs` 加 `pub mod ...;`；如需外部调用再在 `lib.rs` 可达。
4. 报告走 `common::Report`；如果在 `results` 里加新维度，改 `common.rs` 的 `Results` 字段、`render_markdown` 的分派分支，并配一个版式函数。
5. 表放 `examples/<子目录>/`；要带内置快照就在模块里 `include_str!` 注册，读表复用 `common::find_table_file` 与 `between/common.rs::load_table` 的写法。
6. 在模块里补 `#[cfg(test)]` 测试，并同步 `src/cli/docs/` 与仓库 `docs/` 两份文档（本文件与 [api-references/cli.md](../api-references/cli.md)）。

4.2 加一条分析规则

· 范式内（`src/paradigm/within.rs`）：新结构公理种类改 `STRUCTURAL_KINDS`；新领域公理类型改 `check_axiom` 的分支与 `parse_min` 一类约束解析；新报告字段改本文件的结果结构体与 `build_report`，并改 `common.rs` 的 `render_within`。
· 范式间（`src/paradigm/between/`）：五步骨架、`Narration`、`assemble_report`、`change_request_id`、缺规则填表提示都在 `common.rs`；融合型自己的映射读取、冲突判定与结论在 `unify.rs`。将来加对接型照此分工多一个模块，共享层不动。映射表 schema 在 `unify.rs` 的 `BetweenDef` / `MappingDef` / `ConflictDef`。
· 属性校准（`src/paradigm/property.rs`）：标准自检项改 `standard_self_check`；单处值校验改 `check_value`（目前只实现 `type == "string"` 的 `enum` / `pattern` / `format: uuid`）；走查范围改 `walk`；标准表 schema 在 `Standard` / `PropertyDef`。
· 本体校验（`src/paradigm/ontology.rs`）：子集判据改 `validate_text` / `check_attribute` / `check_identity`（白名单、实体名、允许类型与属性键都是文件头常量）；校验结果结构在 `OntologyValidation` / `Violation` / `ValidatedInfo`。
· 四份报告共用的字段在 `src/paradigm/common.rs` 的 `Report` / `Step` / `Results`，改一处四个出口同步。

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

· 测试 35 条：单元 27（范式内 4、范式间 3、属性校准 9、本体校验 8、记录提交 3）＋进程级 8（本体校验 3、记录提交 5）；名单跑 `cargo test -- --list` 看。
· 发布门另加 `cargo publish --dry-run --locked`。
· 手动看报告：

```bash
cd src/cli
cargo run -- paradigm within qtcloud-work-cli [--format json] [--out <路径>] [--strict]
cargo run -- paradigm between qtcloud-code-cli qtcloud-work-cli
cargo run -- property calibrate your-table.yaml
cargo run -- ontology validate examples/ontology/customer.yaml [--format json] [--out <路径>] [--strict]
QTCLOUD_META_API_BASE_URL=http://127.0.0.1:8787 cargo run -- record create <记录.json|目录>
cargo run --example paradigm_within
cargo run --example paradigm_between
```

· 门禁在 `.github/workflows/release-cli.yml` 的 `quality-gates` 作业：`cargo fmt --check`、`cargo test --locked`、`cargo clippy --all-targets --locked -- -D warnings`、`cargo publish --dry-run --locked`。

—

6. 发布

· 推 tag `cli/v<版本>`（如 `cli/v0.1.0-beta.2`）触发 `release-cli` 流水线，五个作业依次：
  1. `check`：`scripts/validate-version.sh` 校验 tag 版本与 `Cargo.toml` 的 `version` 一致；`scripts/validate-changelog.sh` 要求 `CHANGELOG.md` 有 `## [<版本>]` 小节。
  2. `quality-gates`：上文四条（fmt、test、clippy、publish dry-run）。
  3. `build-binaries`：三平台矩阵构建——`x86_64-unknown-linux-gnu`、`aarch64-apple-darwin`、`x86_64-pc-windows-msvc`。
  4. `upload-release-assets`：附件名规整为 `qtcloud-meta-linux-x86_64`、`qtcloud-meta-macos-arm64`、`qtcloud-meta-windows-x86_64.exe`；建或复用 GitHub Release；版本含 `-alpha` / `-beta` / `-rc` 标 prerelease。
  5. `publish-crate`：发 crates.io（包名 `qtcloud-meta-cli`）；先查该版本是否已存在，已存在则跳过，否则 `cargo publish --locked`。
· 发版前对齐三样：`Cargo.toml` 的 `version` 与 tag 一致、`CHANGELOG.md` 有对应条目、工作区干净。
· crates.io 安装口径：`cargo install qtcloud-meta-cli`，装完得到 `qtcloud-meta` 命令。

—

7. 边界与不做的事

· 分析命令纯本地、不联网、不调 LLM；报告只出事实，不做裁决、不写表。
· `record create` 只做提交：不做本体/属性校验（服务端做）、不直写对象存储、不加 `--dry-run` 或自定义动词；一条失败不拦后续，汇总后任一条失败退出 1。
· 本体文件写入命令未实现（流程定义见 `src/cli/docs/user-guide/ontology.md` 与主文档用户指南）；分析命令不写任何表。
· 范式间只查表：映射表没有校验（`from` 不在源本体、`to` 不在目标本体都能通过），`between` 不跑 `within` 的任何检查；冲突类型只认 `true_conflict`，其它类型忽略、继续；翻完之后的结构校验（函子定律）未实现。
· 范式内公理类型只有 `cardinality` 的 `min: N`；结构公理只认四类规范关系；图性质（自环、互指、无边概念）不查。
· 属性校准只核 YAML（TOML 契约不在靶内），校准值校验只实现 `type: string`，其它 OpenAPI 类型不误报、按未实现处理；标准表自身被跳过（尺子不是测量对象）；标准外字段不算错，进待收录清单，`--strict` 只对失败生效。
· 本体校验按 provider 规格第 4 节的固定子集判，只认单一实体「客户」与两条白名单约束；`relations` 保留但不解析、不参与判定；文件读不到或 YAML 解析失败算命令错误，不合规是报告事实，`--strict` 才转非零。
· `src/cli/docs/` 内文档全部标 `clarifying`，按 `src/cli/CONTRIBUTING.md` 不是事实源；命令实现以 `src/cli` 代码为准。

—

8. 文档分工

· 命令面与报告字段：[api-references/cli.md](../api-references/cli.md)；用户用法：`src/cli/docs/user-guide/index.md`。
· 更细的实现篇：`src/cli/docs/dev-guide/index.md` 及 `paradigm/` 下五篇（为什么一个命令两个子命令、范式内实现、范式间实现与拆分、共用报告结构、融合型定性）。
· 端位表与发布口径：仓根 `README.md`、`CONTRIBUTING.md`。
· 主文档 `docs/` 是三层方案的事实源；命令实现以 `src/cli` 代码为准，文档跟代码同步改。
