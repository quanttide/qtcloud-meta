# ROADMAP — qtcloud-meta cli

当前版本 `0.1.0-beta.2`：四条分析子命令 `paradigm within`、`paradigm between`、`property calibrate`、`ontology validate`，外加 REST 风格记录提交 `record create`；分析与校验纯本地只读计算、只出报告不做裁决、规则写死、不调 LLM，记录提交经网关 `/records` 送服务端校验。工程与接口见 [开发指南](../docs/dev-guide/cli.md) 与 [接口参考](../docs/api-references/cli.md)。

版本取号规则：没有破坏性变更一律走 patch 号——同段内递增，不跳 minor；段间（`alpha` → `beta` → `rc` → 正式版）按仓根 `TODO.md` 的判据晋级。只有子命令名、参数或报告字段与旧版不兼容时才升 minor。

## 本版：`cli/v0.1.0-beta.2`（已完成，记录提交走 REST）

- [x] 新增资源 `record` 与 `create` 动作：`qtcloud-meta record create <文件...>`，动作词只用 REST 五词，对象资源形态 `<资源> <动作> [定位]`；既有三条分析/校验命令保留原动词不动。
- [x] 读本地 JSON（一条记录一个对象、数组或目录内 `.json`），逐条 `POST <基址>/records`（基址取 `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta`）；逐条打印已提交／失败（带服务端错误）并汇总，任一条失败退出码 1。
- [x] 客户端只做 JSON 可解析与必需字段（`source_sys` / `source_id` / `data`）存在性预检，不做本体/属性校验（服务端做）；不加 `--dry-run`、不增自定义动词。
- [x] 依赖只加 `reqwest`（rustls，blocking + json）；不引 OSS SDK、不在 CLI 做签名。
- [x] 测试：单元 3 条 + 进程级 5 条（本机 `TcpListener` 假网关，禁真实网络），三绿；`--help` 收录 `record create`。
- [x] 文档与版本：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 同步；`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.2`，CHANGELOG 补 `## [0.1.0-beta.2] - 2026-12-24`。

## 上版：`cli/v0.1.0-beta.1`（已完成，对齐主数据与配套本体主线）

现行主线是主数据加配套本体，命令行侧补的是「拿本体照资料」的那一段，不新增联网能力。

- [x] 本体校验命令：`ontology validate <本体文件...> [--format md|json] [--out <路径>] [--strict]`，对一份或多份本体文件（`ontology/customer.yaml` 口径）按 `docs/dev-guide/provider.md` 第 4 节的子集规则出报告——实体「客户」、识别字段须指向 required+unique 属性、`on_conflict` 仅 `quarantine`、属性 type 仅 `string`/`enum` 与 `required`/`unique`/`pattern`/`values`、两条白名单约束逐条判；不合规项列规则、字段与原因，合规时交代解析出的实体、识别字段、属性清单与约束；`relations` 保留但不解析。
- [x] 标准表随本体口径同步：`examples/property/standard.yaml` 补本体子集字段 11 条（归 `ontology` 组，共 20 条属性），标准自检通过。
- [x] 沿用现有报告形状与开关（`--format` / `--out` / `--strict`），报告结构 `Results` 增校验维 `validated`，不新立第二套输出格式；`--strict` 与 `property calibrate` 同口径，有不合规转非零。
- [x] 命令名与参数定死：`ontology validate`，此后改名算破坏性变更。
- [x] 样例 `examples/ontology/customer.yaml`、单元测试 8 条与进程级测试 3 条，`cargo fmt --check` / `cargo test --locked` / `cargo clippy --all-targets --locked -- -D warnings` 三绿。

## 之后：`cli/v0.1.0-beta.3`

- `paradigm between` 拆成 `unify` 与 `interface` 两个子命令（现行设计已定、未实现），旧子命令在本版仍可用。
- 对接型（函子校验）与 `between` 的结构校验：等字段口径定稿后再动。
- 公理校验扩到 `cardinality min: N` 之外、值校验扩到 `type: string` 之外：逐条按判据增补，不一次铺开。

## 不做的事

- 分析与校验纯本地只读计算、不请求 provider、不联网、不调 LLM、不写任何表；记录提交只走网关 `/records`，不直写对象存储。
- 不做裁决：判什么算对写在报告里，判断留给人。
- 不为了主数据线新增投递、合并、索引重建之类的命令——那在服务端；记录提交只做提交，校验在服务端。
- 不预埋未实现的子命令或空参数。

## 验收判据

- `cargo fmt --check` 空、`cargo clippy --all-targets --locked -- -D warnings` 通过、`cargo test --locked` 全绿。
- 真实数据跑一遍新子命令，贴出返回与退出码；`--strict` 能把失败转成非零。
- `Cargo.toml` 版本、CHANGELOG 小节、tag（`cli/v*`）三处同号；发布走 `release-cli.yml`。
