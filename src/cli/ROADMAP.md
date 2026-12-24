# ROADMAP — qtcloud-meta cli

当前版本 `0.1.1`，接口形状已冻结（领域隔离：元云自己的域名是 `meta`，支付云是 `pay`；路径全部带域段 `/domains/{domain}/…`）：四条分析/本体校验子命令 `paradigm within`、`paradigm between`、`property calibrate`、`ontology validate`，外加本体写入 `ontology update`（本地预检与 `--dry-run`）、本体读取 `ontology list` / `ontology get`、黄金记录/待判校验 `golden validate`（`--pending`、`--domain/--entity`）、黄金记录提交 `golden create`、只读 `golden list/get/index`、`mapping get`、`quarantine list/get`、账号查询 `whoami` 与 `--version`；校验与账号查询只读本地/网关返回事实、不做裁决、规则写死、不调 LLM，提交命令只把待判数据送到 provider，本体写入先在本地同口径校验再整份送到 provider，校验、合并、进隔离、索引与本体生效都由服务端完成。工程与接口见 [开发指南](../docs/dev-guide/cli.md) 与 [接口参考](../docs/api-references/cli.md)。

版本取号规则：没有破坏性变更一律走 patch 号——同段内递增，不跳 minor；段间（`alpha` → `beta` → `rc` → 正式版）按仓根 `TODO.md` 的判据晋级。只有子命令名、参数或报告字段与旧版不兼容时才升 minor。

## 本版：`cli/v0.1.1`（领域隔离，正式版）

- [x] 正式版发布：`Cargo.toml` / `Cargo.lock` → `0.1.1`；CHANGELOG 新增 `## [0.1.1] - 2026-12-24`（与 tag `cli/v0.1.1` 三处同号）；`validate-version.sh` / `validate-changelog.sh` 均过
- [x] 发布验证：`cli/v0.1.1` 推 tag 后 `release-cli` 流水线绿、crates.io `0.1.1` 存在、GitHub Release 含 linux/windows 两平台资产
- [x] 文档状态标注同步到 `0.1.1`
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`cli/v0.1.1-rc.1`：领域隔离，rc 段）

- [x] 接口形状冻结：命令面、子命令参数与报告字段自 rc.1 起冻结（含 beta.1 新增 `--version`、`golden validate --pending/--domain/--entity`、只读命令 `golden list/get/index` / `mapping get` / `quarantine list/get`、`--examples-dir`、`ontology update --dry-run`）；此后只收缺陷与文档
- [x] 版本与文档：`Cargo.toml` / `Cargo.lock` → `0.1.1-rc.1`；CHANGELOG 新增 `## [0.1.1-rc.1] - 2026-12-24`；README、开发指南、接口参考、总览与用户指南状态标注同步
- [x] 发布验证：`cli/v0.1.1-rc.1` 推 tag 后 `release-cli` 流水线绿、crates.io `0.1.1-rc.1` 存在、GitHub Release（prerelease）含 linux/windows 两平台资产

## 已完成（`cli/v0.1.1-beta.1`：领域隔离，beta 段补齐缺陷）

- [x] 段间晋级：alpha 段判据达成（域形状落地、测试全绿；两域迁移完成且读回与迁移前一致；网关新路由登记生效，见仓根 `TODO.md`），`Cargo.toml` / `Cargo.lock` → `0.1.1-beta.1`；版本号与其余四端位同号
- [x] beta 段补齐用户技能反推的缺陷：`--version`、待判校验与 `--pending`、`golden validate --domain/--entity`、只读命令（`golden list/get/index`、`mapping get`、`quarantine list/get`）、`--examples-dir`、`ontology update` 本地校验与 `--dry-run`、共享一致性夹具；详见下方「下一版」已知缺陷列表
- [x] CHANGELOG 补 `0.1.1-beta.1` 小节（Added / Changed）；README、开发指南、接口参考、总览与用户指南同步
- [x] beta 验证一轮：`cli/v0.1.1-beta.1` 已推 tag、发 crates.io 与 GitHub Release（linux/windows 资产补传）；crates.io 实际安装可用，线上只读命令与 `golden validate --pending --domain/--entity` 回读通过；期间发现网关丢 `limit` query（平台仓修）与 release-cli macOS runner 取消致资产上传跳过（改为 linux/windows 两平台矩阵）

## 已完成（`cli/v0.1.1-alpha.1`：领域隔离）

- [x] `ontology validate` 校顶层 `domain`：缺 `domain` 或格式不合 `[a-z][a-z0-9-]*` 即不合规；`slug` 退成域内唯一；报告与 JSON 增加 `domain`
- [x] 三份自举本体与 `examples/ontology/*.yaml` 加上 `domain: meta`（元云自己的域名是 `meta`，支付云是 `pay`）；测试夹具同步
- [x] 命令面加 `--domain`：`ontology list [--domain]`（不给列全部域 GET `/domains`，给了只列该域 GET `/domains/{domain}/ontology`）；`ontology get <slug> --domain`（必填，GET `/domains/{domain}/ontology/{slug}`）；`ontology update <本体.yaml> [--domain]`（以文件内 domain + slug 定目标路径，`--domain` 与文件不一致本地报错不发请求）；`golden create --entity --domain`（两个都必填，缺任一本地报错并列出可用域/slug，POST `/domains/{domain}/golden/{slug}`）
- [x] 测试：本机假网关覆盖 `--domain` 新路径、domain 缺失/格式错校验、`--domain` 与文件不一致不发请求、写命令缺 `--domain` 报错；既有测试全部更新后继续绿（共 85 条）
- [x] 文档与版本：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 路径示例全部带域并写清 `meta` / `pay`；`Cargo.toml` / `Cargo.lock` → `0.1.1-alpha.1`；CHANGELOG 新增 `## [0.1.1-alpha.1] - 2026-12-24`（破坏性：写命令新增必填 `--domain`，路径全变）

## 上版：`cli/v0.1.0`（正式版，已发）

- [x] 正式版发布：`Cargo.toml` / `Cargo.lock` → `0.1.0`，CHANGELOG 新增 `## [0.1.0] - 2026-12-24`（与 tag `cli/v0.1.0` 三处同号）；`validate-version.sh` / `validate-changelog.sh` 均过
- [x] 交付能力复核：`ontology validate` / `ontology list` / `ontology get` / `ontology update`、`golden validate` / `golden create`、`whoami`、`paradigm`（`within` / `between`）、`property calibrate`；对应 provider 契约（三份核心本体、按实体 slug 分片、读面公开与两条写口、约束语法白名单与 `list` 类型、`^MDM-[A-Z]{1,2}-\d{6}$`）
- [x] 文档状态标注同步：`docs/dev-guide/cli.md`、`docs/api-references/cli.md`、`src/cli/README.md` 当前版本改为 `0.1.0`；0.1.0 线内接口形状冻结；下一版 0.1.1 线承载领域（domain）隔离——属破坏性改动，见下

## 已完成（`cli/v0.1.0-rc.1`：接口形状冻结）

- [x] 接口形状冻结：子命令名、参数与报告字段全部冻结——本体按实体 slug 分片，写口 `POST /golden/{slug}` 与 `PUT /ontology/{slug}`，本体子集含 `slug` / `id_prefix` / `list` / 两类通用约束语法，`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`；此后只接受缺陷修复与文档改动
- [x] 版本与文档：`Cargo.toml` / `Cargo.lock` → `0.1.0-rc.1`，CHANGELOG 新增 `## [0.1.0-rc.1] - 2026-12-24`（与 tag `cli/v0.1.0-rc.1` 三处同号）；`docs/dev-guide/cli.md`、`docs/api-references/cli.md`、`src/cli/README.md` 状态标注同步；`validate-version.sh` / `validate-changelog.sh` 均过
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`cli/v0.1.1`：领域隔离，用户技能反推缺陷收口）

- [x] 版本线：`0.1.1-alpha.1` → `0.1.1-beta.1` → `0.1.1-rc.1` → `0.1.1`；命令面与报告字段自 `0.1.1-rc.1` 起冻结
- 缺陷清单（从用户技能 `assets/skills/qtcloud-meta` 的绕法反推；rc 段可修项已在 beta.1 收口，未完成项排下一版）：
  - [x] 版本不可查：没有 `--version`，也没有 `version` 子命令，技能只能写死版本并让用户以 `--help` 为准；已补 clap `--version` 输出版本，加 `tests/version_cli.rs`。
  - [x] `golden validate` 只校成型黄金记录，不校待判数据（技能只能写「别拿它校待判数据」）：已补 `--pending` 待判模式，本地按本体校外壳、必填、类型、枚举、`pattern`、`list`、约束（报告切待判口径，`results.golden.pending`）；`golden create` 仍以服务端验收为准，提交前预检用 `golden validate --pending --domain/--entity`。
  - [x] `golden validate` 本体来源暗坑：默认 `examples/ontology/category.yaml`，找不到就静默回落内置快照；已补 `--domain` + `--entity` 只读向 provider 取本体（与 `--ontology` 二选一，必须成对给），并在结论明示缺省只适用于 `meta/category`。
  - [x] 写成功读不回／隔离不可见：provider 已有域段读口 `GET /domains/{domain}/golden/{slug}`（含 `?limit=`）、`/golden/{slug}/{mdm_id}`、`/golden/{slug}/index`、`/mapping/{source_sys}/{source_id}`、`/quarantine`、`/quarantine/{name}`，CLI 原一个都没封装；已补 `golden list/get/index`、`mapping get`、`quarantine list/get` 只读命令（参数本地校验，返回体原样打印，不动 provider）。
  - [x] 待判数据外壳不预检：已并入 `golden validate --pending`：`source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+`、可选 `synced_at` 须为字符串、`data` 须为属性对象，并逐属性校必填/类型/枚举/pattern/list/约束。
  - [x] 分析表装载无显式参数：已给 `paradigm within/between` 与 `property calibrate` 增 `--examples-dir <目录>`（兼容 examples 目录或其上级，给后不向上搜索），回落时报告注明「`--examples-dir` 下未找到表目录」。
  - [x] 判据双实现漂移风险：已建 `fixtures/conformance/` 共享夹具（本体 + 变异用例 + 待判数据），Go `internal/mdm/conformance_test.go` 与 Rust `tests/conformance_cli.rs` 同跑；夹具还拓出 `list` 属性带 `values`/`pattern` 不应通过的缺口，两端一并补齐。
  - [x] `ontology update` 不做本地完整校验与差分：已补提交前本地完整校验（不合规列规则/字段/原因、不发请求）与 `--dry-run`（不取令牌不发请求，打印 `预检通过（未写入）：…`）；明白的 diff 未做，服务端仍按同一子集再验；技能原先的手工备份绕法可去掉。

## 已知缺陷（超出 rc：需改 provider 接口/模型，或跨端位同步）

- 类型系统、约束语言、复合识别/冲突策略、`source_sys`/`source_id` 字符集：见 `src/provider/ROADMAP.md`「已知缺陷」，cli 校验器随 provider 子集同步扩。
- `golden create` / `ontology update` 的服务端预演（不落库）要 provider 先给 validate-only / dry-run；本地预检属 rc 可修项（见上）。
- `golden create` 逐条提交、失败继续，部分成功不可回滚、无批量事务；随 provider 批量语义再定。
- 本体写入的版本历史、回滚、审计与并发保护（ETag/If-Match）在 provider；cli 只做展示与提示。

## 已完成（beta 段收尾：`cli/v0.1.0-beta.6`，自举三份本体与通用约束）

- [x] 本体改为三份自举正本：`examples/ontology/category.yaml`（范畴，slug: category、id_prefix: MDM-F-）、`ontology.yaml`（本体，slug: ontology、id_prefix: MDM-O-）、`golden.yaml`（黄金记录，slug: golden、id_prefix: MDM-G-）；删掉旧示例本体；内建快照与全部测试夹具、文档示例换成三份本体 + 从 `src/provider/testdata/categories.json` 抽的范畴记录。
- [x] 子集扩两处：顶层收 `slug`（`[a-z][a-z0-9-]*`）与 `id_prefix`（`^MDM-[A-Z]{1,2}-$`）并按格式必填；属性类型加 `list`（本体只写 `type: list`，记录里须为非空字符串数组、元素非空）。
- [x] 约束引擎通用化：`ontology validate` 与 `golden validate` 同解析两类语法 `<属性> 不可为空` 与 `<enum属性>=<取值> 时 <属性> 必填`；语法不合法、指向不存在属性、条件属性非 enum、取值不在 `values` 都在本体校验报错，`golden validate` 按解析出的规则报违规（空值含缺失/空白字符串/空数组）。
- [x] `ontology validate <本体.yaml…>` 支持多份或目录（目录读全部 `.yaml`/`.yml` 按文件名排序）；entity 不再硬编码（必填非空字符串）。
- [x] `ontology update <本体.yaml>` 从文件内 `slug` 取路由，整份 `PUT <基址>/ontology/{slug}` 带 Bearer；缺 slug 或 slug 非法本地报错不发请求。
- [x] 新增 `ontology list`（GET `/ontology`）与 `ontology get <slug>`（GET `/ontology/{slug}`，打印原文），只读免鉴权。
- [x] `golden create <文件…> --entity <slug>` 按实体 slug 逐条 `POST <基址>/golden/{slug}` 带 Bearer；不传 `--entity` 报错并列出可用 slug（`category`、`ontology`、`golden`）；`golden validate` 仍本地按本体校，`mdm_id` 正则放宽为 `^MDM-[A-Z]{1,2}-\d{6}$`。
- [x] 新增范畴黄金记录示例 `examples/golden/category.json`（取标准范畴两套九宫格与未入格共 5 条），作测试夹具与文档示例。
- [x] 测试：单元 43（本体校验 11、黄金记录校验 9 等）＋进程级 32（本体校验 4、本体读取 4、黄金记录校验 5、黄金记录提交 7、本体写入 8、账号查询 4）；覆盖多份本体校验、list 类型、按 slug 路由与 PUT 路径、`--entity` 必填。`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.6`，CHANGELOG 补 `## [0.1.0-beta.6] - 2026-12-24`。
- [x] 文档同步：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 示例全部换三份本体与范畴记录（不再出现客户字段）。

## 上版：`cli/v0.1.0-beta.5`（已完成，补本体写入 `ontology update`）

- [x] 新增 `ontology update <本体.yaml>`：读本地本体 YAML 原文（不做解析与本地校验，只检文件可读、非空），整份 `PUT <基址>/ontology` 带 `Authorization: Bearer` 身份云令牌；合规 200 打印 `已更新：{object}` 并整份替换服务端本体，不合规 400 `validation_failed` 不覆盖并退出 1，401/502 照身份云码表；无令牌不发请求、直接报错。
- [x] 前提与边界：客户端不做本体校验（服务端按第 4 节子集判）；写入是整份替换，服务端每次处理重读本体，属性校验、识别字段判同/合并、映射与索引跟着变，旧黄金记录不自动重算，无版本历史、回滚或审批流；提交命令与身份认证复用 `whoami` 的凭据读取、错误体解析与 HTTP 客户端。
- [x] 测试：单元 2 条（空/缺失文件本地报错、200 `{object}` 解析）＋进程级 7 条（本机假网关，禁真实网络：带 Bearer 的 `PUT /ontology` 与请求体为文件原文、200 输出 `object`、400 与 401 错误体与退出码 1、无令牌不发请求、空文件不发请求、缺失文件报错、基址环境变量生效）。
- [x] 文档与版本：`docs/api-references/cli.md` 新增 `ontology update` 节（参数、请求形态、整份替换影响、认证、退出码、示例与错误表）；`docs/dev-guide/cli.md`、`src/cli/README.md` 同步；`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.5`，CHANGELOG 补 `## [0.1.0-beta.5] - 2026-12-24`。

## 上版：`cli/v0.1.0-beta.4`（已完成，补黄金记录提交 `golden create`）

- [x] 新增 `golden create <待判数据.json...>`：读本地 JSON（一条对象、数组或目录内 `.json`），逐条 `POST <基址>/golden` 带 `Authorization: Bearer <token>`（令牌取法与 `whoami` 一致：共享凭据文件里键为 `<网关基址>/qtcloud-auth` 的那节；无令牌直接报错并指路，不自动登录）；逐条打印服务端结果（`mdm_id` + `created` / `merged`，或错误 `code` / `message`）并汇总，任何一条失败非零退出。提交后校验、合并、进隔离与索引在服务端完成。
- [x] 共用层：`whoami.rs` 抽出 `http_client()`，`whoami` 与 `golden create` 共用凭据读取、错误体解析与 HTTP 客户端。
- [x] 保留现有 `golden validate`（本地按本体校）与 `whoami`；`golden validate` 报告结论改口径为「提交用 `golden create`」。
- [x] 测试：单元 2 条（输入展开与失败项、201 响应解析）＋进程级 6 条（本机假网关，禁真实网络：带 Bearer 的请求头与路径 `/golden`、201 created/merged 汇总、400/401 错误体与退出码 1、无令牌不发请求且报错、目录多文件逐个提交、基址环境变量生效）。
- [x] 文档与版本：`docs/api-references/cli.md` 新增 `golden create`（参数、请求形态、认证、退出码、示例与错误表，写清提交后处理在服务端完成）；`docs/dev-guide/cli.md`、`src/cli/README.md` 同步；`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.4`，CHANGELOG 补 `## [0.1.0-beta.4] - 2026-12-24`。

## 上版：`cli/v0.1.0-beta.3`（已完成）

- [x] 下线提交那一整块：删掉 `record create` 子命令、`src/record.rs`、`record` 模块导出与 `tests/record_cli.rs`；资源名不再允许 `record` 与 `inbox`，只能操作原始建模里的资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`）。
- [x] 新增 `golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--format md|json] [--out <路径>] [--strict]`：读本地黄金记录 JSON（一条对象、数组或目录），按本体与 `docs/dev-guide/provider.md` 第 5.2 节逐项核 `mdm_id`（`MDM-C-{6位数字}`）、属性（required/类型 string|enum/枚举/pattern/两条白名单约束/识别字段）、`sources[]`（必填非空，`sys`/`id` 安全字符，`synced_at` RFC3339）、`updated_at`（RFC3339）；默认本体 `examples/ontology/customer.yaml`（向上找文件、回落内置快照），`--ontology` 可换；不合规逐条列规则+字段+原因，`--strict` 转非零退出；报告沿用 `Report` 结构并挂 `results.golden`，只读本地不作提交命令。
- [x] 新增 `whoami`：按量潮凭据惯例从凭据文件取令牌（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`，键 = 网关基址去尾斜杠 + `/qtcloud-auth`），GET `<基址>/me` 带 `Authorization: Bearer <token>` 打印账号 JSON；无令牌/无该节直接报错并指去 `qtcloud-auth login`（不自动登录）；401/502 照错误体打印并非零退出；基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）。
- [x] 测试：单元 7 条（黄金记录合规、mdm_id、属性违本体、白名单约束、sources/updated_at、数组/解析失败、报告 golden 维）＋账号查询单元 3 条；进程级 8 条（黄金记录 4：合规、违规+strict、`--ontology`、目录/数组；账号查询 4：Bearer 与 `/me`、无令牌不发请求、凭据缺失、401 错误体），禁真实网络。
- [x] 文档与版本：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 同步（写清不提供提交命令）；`Cargo.toml` / `Cargo.lock` → `0.1.0-beta.3`，CHANGELOG 补 `## [0.1.0-beta.3] - 2026-12-24`。

## 上版：`cli/v0.1.0-beta.2`（已完成；提交块已在 beta.3 下线）

主数据线曾按 REST 风格加 `record create` 记录提交；beta.3 按新口径整套下线，命令行不再提供提交命令。

## 更早：`cli/v0.1.0-beta.1`（已完成，对齐主数据与配套本体主线）

- [x] 本体校验命令：`ontology validate <本体文件...>`，按 `docs/dev-guide/provider.md` 第 4 节的本体子集规则出报告；`relations` 保留但不解析；`results.validated` 维；样例 `examples/ontology/customer.yaml`。

## 之后：`cli/v0.1.0-beta.7`

- `golden list` / `golden get` / `golden index` / `mapping get` / `ontology get` / `quarantine list` 等读命令对齐 provider REST 只读端点（域段端点已齐，已在本线 beta.1 补齐）。
- 本体写入目前只有整份替换；逐条录入、差分更新与审批流不在本版（写入会整份覆盖服务端本体，无版本历史/回滚）。
- `paradigm between` 拆成 `unify` 与 `interface` 两个子命令（现行设计已定、未实现），旧子命令在本版仍可用。
- 对接型（函子校验）与 `between` 的结构校验：等字段口径定稿后再动。
- 公理校验扩到 `cardinality min: N` 之外、值校验扩到 `type: string` 之外：逐条按判据增补，不一次铺开。

## 不做的事

- 分析与校验纯本地只读计算、不请求 provider、不联网、不调 LLM、不写任何表。
- `golden create` 只提交待判数据到 provider `/golden`，不做本地本体校验、不做合并判断、不直写对象存储；提交后的校验、合并、进隔离与索引在服务端完成。
- `ontology update` 先在本地按本体子集校验（不合规不发请求、`--dry-run` 只预检），再按文件内 domain + slug 把本地本体原文整份 `PUT` 到 provider `/domains/{domain}/ontology/{slug}`；不做字段级合并或审批流；服务端校验合规才覆盖（不合规 400 不覆盖），生效后的属性校验、识别字段与索引由服务端按新本体重读。
- 黄金记录提交 `golden create` 保持提交前不自动本地校验（最终以服务端验收为准）；需要预检时用 `golden validate --pending --domain/--entity`。
- `whoami` 只做账号查询（读共享凭据、GET `/me`），不自建登录、不自动签发令牌。
- 不做裁决：判什么算对写在报告里，判断留给人。
- 不预埋未实现的子命令或空参数。

## 验收判据

- `cargo fmt --check` 空、`cargo clippy --all-targets --locked -- -D warnings` 通过、`cargo test --locked` 全绿。
- 真实数据跑一遍新子命令，贴出返回与退出码；任一条提交失败非零退出。
- `Cargo.toml` 版本、CHANGELOG 小节、tag（`cli/v*`）三处同号；发布走 `release-cli.yml`。
