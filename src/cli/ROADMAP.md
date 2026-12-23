# ROADMAP — qtcloud-meta cli

当前版本 `0.1.0-beta.3`：四条分析/本体校验子命令 `paradigm within`、`paradigm between`、`property calibrate`、`ontology validate`，外加黄金记录校验 `golden validate` 与账号查询 `whoami`；校验与查询只读本地/网关返回事实、不做裁决、规则写死、不调 LLM，命令行不提供提交命令。工程与接口见 [开发指南](../docs/dev-guide/cli.md) 与 [接口参考](../docs/api-references/cli.md)。

版本取号规则：没有破坏性变更一律走 patch 号——同段内递增，不跳 minor；段间（`alpha` → `beta` → `rc` → 正式版）按仓根 `TODO.md` 的判据晋级。只有子命令名、参数或报告字段与旧版不兼容时才升 minor。

## 本版：`cli/v0.1.0-beta.3`（已完成，下线提交、补黄金记录校验与账号查询）

- [x] 下线提交那一整块：删掉 `record create` 子命令、`src/record.rs`、`record` 模块导出与 `tests/record_cli.rs`；资源名不再允许 `record` 与 `inbox`，只能操作原始建模里的资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`）。
- [x] 新增 `golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--format md|json] [--out <路径>] [--strict]`：读本地黄金记录 JSON（一条对象、数组或目录），按本体与 `docs/dev-guide/provider.md` 第 5.2 节逐项核 `mdm_id`（`MDM-C-{6位数字}`）、属性（required/类型 string|enum/枚举/pattern/两条白名单约束/识别字段）、`sources[]`（必填非空，`sys`/`id` 安全字符，`synced_at` RFC3339）、`updated_at`（RFC3339）；默认本体 `examples/ontology/customer.yaml`（向上找文件、回落内置快照），`--ontology` 可换；不合规逐条列规则+字段+原因，`--strict` 转非零退出；报告沿用 `Report` 结构并挂 `results.golden`，只读本地不作提交命令。
- [x] 新增 `whoami`：按量潮凭据惯例从凭据文件取令牌（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`，键 = 网关基址去尾斜杠 + `/qtcloud-auth`），GET `<基址>/me` 带 `Authorization: Bearer <token>` 打印账号 JSON；无令牌/无该节直接报错并指去 `qtcloud-auth login`（不自动登录）；401/502 照错误体打印并非零退出；基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）。
- [x] 测试：单元 7 条（黄金记录合规、mdm_id、属性违本体、白名单约束、sources/updated_at、数组/解析失败、报告 golden 维）＋账号查询单元 3 条；进程级 8 条（黄金记录 4：合规、违规+strict、`--ontology`、目录/数组；账号查询 4：Bearer 与 `/me`、无令牌不发请求、凭据缺失、401 错误体），禁真实网络。
- [x] 文档与版本：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 同步（写清不提供提交命令）；`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.3`，CHANGELOG 补 `## [0.1.0-beta.3] - 2026-12-24`。

## 上版：`cli/v0.1.0-beta.2`（已完成；提交块已在 beta.3 下线）

主数据线曾按 REST 风格加 `record create` 记录提交；beta.3 按新口径整套下线，命令行不再提供提交命令。

## 更早：`cli/v0.1.0-beta.1`（已完成，对齐主数据与配套本体主线）

- [x] 本体校验命令：`ontology validate <本体文件...>`，按 `docs/dev-guide/provider.md` 第 4 节的本体子集规则出报告；`relations` 保留但不解析；`results.validated` 维；样例 `examples/ontology/customer.yaml`。

## 之后：`cli/v0.1.0-beta.4`

- `paradigm between` 拆成 `unify` 与 `interface` 两个子命令（现行设计已定、未实现），旧子命令在本版仍可用。
- 对接型（函子校验）与 `between` 的结构校验：等字段口径定稿后再动。
- 公理校验扩到 `cardinality min: N` 之外、值校验扩到 `type: string` 之外：逐条按判据增补，不一次铺开。

## 不做的事

- 分析与校验纯本地只读计算、不请求 provider、不联网、不调 LLM、不写任何表；不提供提交或写入命令，不操作提交/投递类资源名。
- `whoami` 只做账号查询（读共享凭据、GET `/me`），不自建登录、不自动签发令牌。
- 不做裁决：判什么算对写在报告里，判断留给人。
- 不为了主数据线新增投递、合并、索引重建之类的命令——那在服务端。
- 不预埋未实现的子命令或空参数。

## 验收判据

- `cargo fmt --check` 空、`cargo clippy --all-targets --locked -- -D warnings` 通过、`cargo test --locked` 全绿。
- 真实数据跑一遍新子命令，贴出返回与退出码；`--strict` 能把失败转成非零。
- `Cargo.toml` 版本、CHANGELOG 小节、tag（`cli/v*`）三处同号；发布走 `release-cli.yml`。
