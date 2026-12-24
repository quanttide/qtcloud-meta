# Changelog

## [0.1.1] - 2026-12-24

### 变更

- 领域隔离线正式版：`0.1.1-rc.1` → `0.1.1`；命令面与报告字段与 `0.1.1-rc.1` 一致、无破坏性变更
- `Cargo.toml` / `Cargo.lock` → `0.1.1`（与 tag `cli/v0.1.1` 三处同号）
- 文档状态标注同步到 `0.1.1`

## [0.1.1-rc.1] - 2026-12-24

### 变更

- 领域隔离线 rc 段：命令面与报告字段冻结（含 beta.1 新增 `--version`、待判校验、只读命令、`--examples-dir`、`ontology update --dry-run`）；此后只收缺陷与文档
- `Cargo.toml` / `Cargo.lock` → `0.1.1-rc.1`，版本线与其余四端位同号
- 文档状态标注同步到 `0.1.1-rc.1`

## [0.1.1-beta.1] - 2026-12-24

### Added

- `--version`：打印包版本（`qtcloud-meta {版本}`）
- `golden validate` 增 `--pending`：按待判数据外壳（`source_sys` / `source_id` / 可选 `synced_at` / `data`）与本体属性、约束校验，报告标题与摘要切待判口径；增 `--domain` + `--entity`：只读从服务端取本体当规则（与 `--ontology` 二选一），并在结论提示缺省本体仅适用于 `meta/category`
- 只读命令：`golden list [--limit N]` / `golden get <mdm_id>` / `golden index`、`mapping get <source_sys> <source_id>`、`quarantine list` / `quarantine get <name>`——走 provider 既有域段读口，参数先本地校验、返回体原样打印，补齐写成功后的回读与隔离区查看
- `ontology update --dry-run`：本地校验与路由预演，不取令牌、不发请求
- `paradigm within`、`paradigm between`、`property calibrate` 增 `--examples-dir <目录>`：只在指定目录下找表（兼容 `<目录>/examples/...` 与 `<目录>/...`），不再向上搜索
- 与 provider 共用 `fixtures/conformance/` 判据一致性夹具（Rust 侧 `tests/conformance_cli.rs` 同跑）

### Changed

- 段间晋级：`0.1.1-alpha.1` → `0.1.1-beta.1`——领域隔离线 alpha 段判据达成（域形状落地、测试全绿；`meta` 与 `pay` 两域迁移完成且读回与迁移前一致；网关新路由登记生效）；五端位版本号同号
- `ontology update` 提交前先按本体子集在本地完整校验（不合规列规则/字段/原因、不发请求），服务端仍按同一子集再验
- `ontology validate` 收紧 `list` 属性：带 `values` 或 `pattern` 判不合规（与 provider、SKILL 口径一致）
- 文档状态标注同步到 `0.1.1-beta.1`（含新命令与参数）

## [0.1.1-alpha.1] - 2026-12-24

### 破坏性变更

- 领域（domain）隔离：对象与 REST 路径加域段，旧路径不并存——`ontology list` / `ontology get` / `ontology update` 与 `golden create` 全部改走 `/domains/{domain}/…`；写命令 `ontology update` 与 `golden create` 新增必填（或须与文件一致）的 `--domain <domain>`，缺域或与文件内 `domain` 不一致在本地报错、不发请求
- 本体顶层新增必填 `domain`（`[a-z][a-z0-9-]*`）——`domain` 与 `slug` 一起唯一定位一份本体，`slug` 退成域内唯一

### 新增

- `ontology validate` 校顶层 `domain`（缺失或格式错即不合规），报告与 JSON 增加 `domain` 字段
- `ontology list [--domain <domain>]`：不给 `--domain` 时 GET `/domains` 列全部域，给了则 GET `/domains/{domain}/ontology` 只列该域本体
- `ontology get <slug> --domain <domain>`：`--domain` 必填（缺则本地报错并列出可用域 `meta`、`pay`），GET `/domains/{domain}/ontology/{slug}`
- `ontology update <本体.yaml> [--domain <domain>]`：按文件内 `domain` + `slug` 整份 `PUT /domains/{domain}/ontology/{slug}`；`--domain` 可省，给了且与文件内 `domain` 不一致在本地报错、不发请求
- `golden create <文件…> --entity <slug> --domain <domain>`：两个都必填（缺任一在本地报错并列出可用域/slug），逐条 `POST /domains/{domain}/golden/{slug}`
- 三份自举本体与 `examples/ontology/*.yaml` 加 `domain: meta`（元云自己的域名是 `meta`，支付云是 `pay`）
- 测试：新增 `--domain` 新路径、domain 缺失/格式错的本体校验、`--domain` 与文件不一致不发请求、写命令缺 `--domain` 报错等用例

### 变更

- 文档同步：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 路径示例全部带域，写清 `meta` 与 `pay` 两域
- 版本升 `0.1.1-alpha.1`

## [0.1.0] - 2026-12-24

### 新增

- 0.1.0 正式版交付的能力：
  - 本体相关命令：`ontology validate`（按本体子集校验一份或多份本体）、`ontology list`、`ontology get <slug>`、`ontology update <本体.yaml>`（按文件内 slug 整份 `PUT /ontology/{slug}`，带 Bearer）；
  - 黄金记录相关命令：`golden validate`（按本体与规格逐条校验，`mdm_id` 匹配 `^MDM-[A-Z]{1,2}-\d{6}$`）与 `golden create --entity <slug>`（逐条 `POST /golden/{slug}`，带 Bearer）；
  - 其它命令：`whoami`（GET `/me`）、`paradigm`（`within` / `between`）与 `property calibrate`。
- 对应 provider 契约：三份核心本体（范畴、本体、黄金记录）、本体按实体 slug 分片、读面公开与两条写口（`POST /golden/{slug}`、`PUT /ontology/{slug}`，需身份云 Bearer）、约束语法白名单与 `list` 类型、mdm_id `^MDM-[A-Z]{1,2}-\d{6}$`、`process` / `rebuild-index`。

### 变更

- `Cargo.toml` / `Cargo.lock` 版本升 `0.1.0`。接口形状自此冻结，0.1.1 起只收非阻塞缺陷。

## [0.1.0-rc.1] - 2026-12-24

### 变更

- 接口形状冻结（`0.1.0-rc` 段）：本体按实体 slug 分片，写口为 `POST /golden/{slug}` 与 `PUT /ontology/{slug}`，本体子集含 `slug` / `id_prefix` / `list` / 两类通用约束语法，`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`；此后只接受缺陷修复与文档改动，子命令名、参数与报告字段不再变更
- 版本升 `0.1.0-rc.1`

## [0.1.0-beta.6] - 2026-12-24

### 移除

- 删掉旧示例本体；CLI 内建本体快照、全部测试夹具与文档示例改成三份自举本体 `examples/ontology/category.yaml`（范畴）、`ontology.yaml`（本体）、`golden.yaml`（黄金记录）与从 `src/provider/testdata/categories.json` 抽的范畴记录

### 新增

- 三份自举本体：`category.yaml`（`slug: category`、`id_prefix: MDM-F-`）、`ontology.yaml`（`slug: ontology`、`id_prefix: MDM-O-`）、`golden.yaml`（`slug: golden`、`id_prefix: MDM-G-`）
- 范畴黄金记录示例 `examples/golden/category.json`：从标准范畴两套九宫格与未入格抽取 5 条（Report、Journal、Bylaw、Context、Archive），作测试夹具与文档示例
- 约束引擎通用化：`ontology validate` 与 `golden validate` 同解析两类语法——`<属性> 不可为空` 与 `<enum属性>=<取值> 时 <属性> 必填`；语法不合法、指向不存在属性、条件属性不是 enum、取值不在 `values` 在本体校验逐条报错；`golden validate` 按解析出的规则报违规
- `ontology list`（GET `/ontology`）与 `ontology get <slug>`（GET `/ontology/{slug}`，打印原文），只读免鉴权
- `golden create <文件…> --entity <slug>`：按实体 slug 提交 `POST <基址>/golden/{slug}`；不传 `--entity` 报错并列出可用 slug（`category`、`ontology`、`golden`）

### 变更

- 本体子集扩两处：顶层收 `slug`（`[a-z][a-z0-9-]*`）与 `id_prefix`（`^MDM-[A-Z]{1,2}-$`）并按格式必填；属性类型加 `list`（本体只写 `type: list`，记录里须为非空字符串数组、元素非空）
- `ontology validate <本体.yaml…>`：支持多份文件或目录（目录读全部 `.yaml`/`.yml` 按文件名排序）；`entity` 不再硬编码，必填非空字符串；`constraints` 从两条白名单改为通用语法解析并核对属性与取值
- `ontology update <本体.yaml>`：从文件内 `slug` 取路由，整份 `PUT <基址>/ontology/{slug}` 带 Bearer；缺 slug 或 slug 非法本地报错不发请求
- `golden validate`：`mdm_id` 正则放宽为 `^MDM-[A-Z]{1,2}-\d{6}$`；约束校验改按解析出的规则执行，空值含缺失/空白字符串/空数组；list 属性按非空字符串数组核
- 文档同步：`docs/api-references/cli.md`、`docs/dev-guide/cli.md`、`src/cli/README.md` 例子全换三份本体与范畴记录（不再出现客户字段）；`ROADMAP.md` 同步本版
- 版本升 `0.1.0-beta.6`

## [0.1.0-beta.5] - 2026-12-24

### 新增

- `ontology update <本体.yaml>`：本体写入子命令，读本地文件原文（不解析、不做本体校验），整份 `PUT <基址>/ontology` 带 `Authorization: Bearer` 身份云令牌；合规 200 回 `{"object":"ontology/customer.yaml"}` 并打印 `已更新：{object}`（整份替换服务端本体），不合规 400 `validation_failed` 不覆盖原文件，401/502 照身份云码表；客户端只检本地文件可读、非空，不合格在本地报错且不发请求；失败按错误体打 `code`/`message` 退出码 1
- 认证与基址与 `whoami`、`golden create` 共用：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌取共享凭据文件里键为 `<网关基址>/qtcloud-auth` 的那一节（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）；无令牌直接报错并指去 `qtcloud-auth login`，不发请求、不自动登录
- 测试：本体写入单元 2 条（空/缺失文件本地报错、200 响应 `object` 解析）与进程级 7 条（本机 `TcpListener` 假网关：带 Bearer `PUT /ontology` 且请求体为文件原文与 200 输出、400 错误体、401 错误体、无令牌不发请求、空文件不发请求、缺失文件、基址环境变量拼路径）
- 文档写明整份替换影响：服务端每次处理重读本体，后续属性校验（`POST /golden` 与 `process` 消费 inbox）、识别字段判同合并、`mapping` 与倒排索引都跟着变，旧黄金记录不自动重算，无版本历史、回滚或审批流

### 变更

- 文档同步：`docs/api-references/cli.md` 在 `ontology validate` 之后新增 `ontology update` 节（参数、请求形态、写入影响、认证、退出码、示例与错误表，后续节顺延）；`docs/dev-guide/cli.md` 同步模块、调用链、测试数与边界；`src/cli/README.md` 同步用法；`ROADMAP.md` 同步本版
- 版本升 `0.1.0-beta.5`

## [0.1.0-beta.4] - 2026-12-24

### 新增

- `golden create <待判数据.json...>`：黄金记录提交子命令，读本地待判数据（一条对象、数组或目录里全部 `.json`，每条 `{source_sys, source_id, data}`），逐条 `POST <基址>/golden` 带 `Authorization: Bearer` 身份云令牌；逐条打印服务端结果（`mdm_id` + `created` / `merged`，或错误 `code` / `message`）并汇总，任何一条失败退出码 1。**提交后处理在服务端完成**：校验、合并、进隔离与索引都在 provider，客户端不做本体校验、不直写对象存储
- 认证与基址与 `whoami` 共用：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌取共享凭据文件里键为 `<网关基址>/qtcloud-auth` 的那一节（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）；无令牌直接报错并指去 `qtcloud-auth login`，不发请求、不自动登录
- 共用层：`whoami.rs` 抽出 `http_client()`，`golden create` 与 `whoami` 共用凭据读取、错误体解析与 HTTP 客户端
- 测试：黄金记录提交单元 2 条（对象/数组/目录展开与失败项、201 响应解析）与进程级 6 条（本机 `TcpListener` 假网关：带 Bearer `POST /golden` 与 created/merged 汇总、400 错误体、401 错误体、无令牌不发请求、目录多文件逐个提交、基址环境变量拼路径）

### 变更

- `golden validate` 报告结论改口径：只读本地校验、提交用 `golden create`（处理后由服务端完成）
- 文档同步：`docs/api-references/cli.md` 新增 `golden create` 节（参数、提交形态、认证、退出码、示例与错误表，写清提交后处理在服务端完成，后续节顺延）；`docs/dev-guide/cli.md` 同步模块、依赖、调用链与边界；`src/cli/README.md` 同步用法；`ROADMAP.md` 同步本版
- 版本升 `0.1.0-beta.4`

## [0.1.0-beta.3] - 2026-12-24

### 移除

- 下线提交那一整块：删掉 `record create` 子命令、`src/cli/src/record.rs`、`src/cli/tests/record_cli.rs`、`main.rs` 的 `record` 分支与 `lib.rs` 的 `record` 模块导出；资源名不再允许 `record` 与 `inbox`，命令行只能操作本体、黄金记录这类原始建模资源（`ontology`、`golden`、`mapping`、`quarantine`、`counter`）
- 命令行不提供提交命令：`golden validate` 只读本地黄金记录与本体，不提交、不联网、不写对象存储

### 新增

- `golden validate <黄金记录.json...> [--ontology <本体.yaml>] [--format md|json] [--out <路径>] [--strict]`：按 `docs/dev-guide/provider.md` 第 5.2 节黄金记录字段与第 4 节本体子集逐条校验（`mdm_id` 形如 `MDM-C-{6位数字}`；属性同层核必填、类型 `string|enum`、枚举 `values`、`pattern`、两条白名单约束与识别字段；`sources[]` 必填非空且每项 `sys`/`id` 只允许 `[A-Za-z0-9_-]+`、`synced_at` RFC3339 形；`updated_at` RFC3339 形）；本体默认 `examples/ontology/customer.yaml`（向上找文件、回落内置快照），`--ontology` 可换；不合规项逐条列规则、字段、原因，`--strict` 转非零退出；报告沿用 `Report` 结构，结果挂 `results.golden`
- `whoami`：按量潮凭据惯例走 qtcloud-auth 账号系统，只做账号查询、不自建登录——从凭据文件（`QTCLOUD_CREDENTIALS` 优先，默认 `~/.config/quanttide/credentials.json`）按身份云地址键（网关基址去尾斜杠 + `/qtcloud-auth`）取 `qtpat_` 令牌，GET `<基址>/me` 带 `Authorization: Bearer <token>` 打印账号 JSON；无令牌/无该节直接报错并说明先跑 `qtcloud-auth login`（不自动登录）；401/502 照错误体打印并非零退出；基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）
- 测试：黄金记录校验单元 7 条与进程级 4 条（合规全绿、mdm_id/属性/sources 违规逐条报出、`--strict` 非零、`--ontology` 可换、目录与数组）；账号查询单元 3 条与进程级 4 条（本机 `TcpListener` 假网关：带 Bearer 请求 `/me`、无令牌不发请求、凭据文件缺失报错、401 错误体）

### 变更

- 报告结构 `Results` 增黄金记录校验维 `golden`，Markdown 出口按新维分版式（`render_golden`）
- 文档同步：`docs/api-references/cli.md` 把 beta.2 的提交节换成 `golden validate` 与 `whoami`（写清不作提交命令）；`docs/dev-guide/cli.md` 同步模块、依赖与调用链；`src/cli/README.md` 同步用法；`ROADMAP.md` 同步本版
- 版本升 `0.1.0-beta.3`

## [0.1.0-beta.2] - 2026-12-24

### 新增

- `record create <FILE...>`：REST 风格的记录提交子命令，读本地 JSON（单条对象、数组或目录内全部 `.json`），逐条 `POST <基址>/records`，逐条打印已提交（带返回的 `object`）或失败（带服务端 `error.code` / `error.message`），最后汇总；任一条失败退出码 1，全部成功退出码 0
- 网关基址取环境变量 `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta`（与 lite 同一口径）
- 客户端只做 JSON 可解析与必需字段（`source_sys` / `source_id` / `data`）存在性预检，不做本体/属性校验；不加 `--dry-run`、不增自定义动词
- 测试：单元 3 条（JSON 对象/数组展开与字段预检、目录按序读 `.json`、服务端错误体解析）与进程级 5 条（本机 `TcpListener` 假网关：201 成功汇总退出 0、400 失败汇总退出 1、目录多文件逐个提交、基址从环境变量取并拼 `/records`、本地预检不过不请求网关）

### 变更

- 依赖新增 `reqwest` 0.12（`default-features = false`，`blocking` / `json` / `rustls-tls`），不引 OSS SDK、不在 CLI 做签名
- 文档同步：`docs/api-references/cli.md` 补 `record create`（子命令表、参数、环境变量、退出码、示例与错误表，原第 8–12 节顺延）；`docs/dev-guide/cli.md` 补模块、依赖与调用链；`src/cli/README.md` 补一行用法
- `--help` 增加 `record` 子命令；既有 `paradigm within` / `paradigm between` / `property calibrate` / `ontology validate` 动词与行为不变
- 版本升 `0.1.0-beta.2`

## [0.1.0-beta.1] - 2026-12-24

### 新增

- `ontology validate <本体文件...>`：本体校验——按 `docs/dev-guide/provider.md` 第 4 节的本体子集规则逐项核（实体「客户」、识别字段须指向 `required: true` + `unique: true` 属性、`on_conflict` 仅 `quarantine`、属性只支持 `type: string|enum` 与 `required`/`unique`/`pattern`/`values`、约束仅两条白名单；`relations` 保留但不解析）；不合规项逐条列规则、字段、原因，合规时交代解析出的实体、识别字段、属性清单与约束；`--format md|json`、`--out`、`--strict`（有不合规转非零）
- 样例 `examples/ontology/customer.yaml`（与 provider 规格第 4 节同形）
- 测试：本体校验单元测试 8 条（合规模本全绿、各类违规逐条报出、报告挂 `validated` 维）与进程级 3 条（合规退出码 0、`--strict` 不合规退出码 1、不加 strict 仍退出 0）
- 标准表同步：`examples/property/standard.yaml` 补本体子集字段 11 条（`entity`／`identity`／`by`／`on_conflict`／`attributes`／`required`／`unique`／`pattern`／`values`／`relations`／`constraints`，归 `ontology` 组），标准表共 20 条属性

### 变更

- 报告结构 `Results` 增校验维 `validated`，Markdown 出口按四维分版式
- 文档同步：`docs/dev-guide/cli.md`、`docs/api-references/cli.md` 补第四条子命令、输入格式、报告字段与错误表；`src/cli/README.md` 用法补一行
- 版本升 `0.1.0-beta.1`

## [0.1.0-alpha.4] - 2026-11-02

### 新增

- `docs/intro/index.md`：说服页——定义为「系统的元认知工具」：AI 无连续记忆、资料概念不一致；先把「什么算一致」立成概念体系（范式、范畴、属性、公理、映射、标准，判法写死不调 LLM），命令只是拿概念照资料的入口；收益落到改表、跨域对接、写 skill 三类用户；挂进文档导航
- 文档组按「系统的元认知工具」口径整理：总览定位与现状、API 参考的命令设计与设计取向、用户指南导语、范式状态表、README 导语；修掉「无命令设计」「仅输出一行」「两份报告」等过时表述；范式内、范式间两篇口述稿按章程规整格式（直角引号、表格、列表、代码块语言）；总览页两轮重写——先修结构（两面编号名副其实、导航不复述子页），再清内部信息（去包名、版本号、雪花方法与进度口吻，改读者视角的三块）；说服页同款重写——去术语轰炸与维护者证据，改普通读者的场景开场与白话检查说明，起步改为一条安装命令；用户指南同款重写——安装打头、每条命令「什么时候用→怎么跑→看到什么」、去定义复述与内部知识（报错样例、退出码表、快照术语）；开发指南重写为四节白话（代码结构/怎么验/怎么发布/文档动哪几处），修实错：范式内示例命令 `category`→`paradigm`、`inside` 笔误、渲染分派与 `results` 四字段与 property 行补全；API 参考版本对齐 alpha.3、设计依据改按 leader 画像、补公共开关行；「谁会用到」两轮改准——先改四步链，再定画像为研发团队 leader（场景：大型复杂系统；需求：一致性与可认知、符合人类概念）
- `docs/README.md`：按标准 README 结构重写——介绍、结构、阅读顺序、编写约定、index 与 intro 分工（规则保留，归入正常章节）
- 用户指南重写为实测用法：三条命令各配真实返回与白话、通用开关与退出码、报告读法；清掉「命令尚未实现」「两条流程」等过时表述

### 变更

- 文档错误修复：两处流程图代码块补 `text` 语言标注（仓级用户指南、开发指南），CONTRIBUTING 一处正文弯引号改直角引号；全量扫描确认断链为零、H1 唯一、开围栏全带语言
- 标准表分组键 `group` 改 `category`，值改英文机器名（identity／classification／location／status／content）——`category` 本身也是九条标准属性之一，与 `type` 同款双义；标准自检新增分组守卫：分组必须是英文机器名

## [0.1.0-alpha.3] - 2026-11-02

### 新增

- `property calibrate <YAML文件...>`：属性校准——字段用法对着标准属性表逐条核；标准表 `examples/property/standard.yaml` 按 OpenAPI 风格写（type／format／pattern／enum，九条确认字段，`type` 本身也是标准属性之一）；装载同范式表文件优先、快照保底；标准先自检再校准；失败逐条出报告，标准外字段进待收录清单（补标准表后复跑即接上）；`--strict` 失败转非零

### 变更

- 报告结构 `Results` 增校准维 `calibrated`，Markdown 出口按三维分版式
- 依赖新增 `regex`（标准表 pattern 校验）
- README／文档同步：三条用法、用户指南增属性篇、API 参考的已实现接口节更新到现状

## [0.1.0-alpha.2] - 2026-11-01

### 变更

- 命令 `category` 改名 `paradigm`，用户可见文案与全部文档里的「范畴」改「范式」——随领域边界重划，元工程领域内「范畴」专指康德式分类，数学结构称「范式」；Rust 标识符与 JSON 字段沿用底座库 lau-category-theory 的 category 词汇，不另造第三套
- `src/category/`、`docs/*/category/`、`examples/category/` 目录随词汇改名

### 新增

- 表改文件优先装载：从当前目录向上找 `examples/paradigm/`、`examples/between/` 的 yaml，找不到回落内置快照；报告的装载步注明本次读的是文件还是快照
- 停机位闭环：缺规则时 change_request 指到该补的具体文件，补完复跑即接上；未注册范式同样指到该建的本体文件

## [0.1.0-alpha.1] - 2026-10-06

首个 alpha，`category within` 与 `category between` 两条子命令可用。

### 新增

- `category between` 的示例改走三个真实子系统：`qtcloud-code-cli`、`qtcloud-work-cli`、`qtcloud-meta-cli-category` 三条映射表首尾相接成圈，示例连走三段
- README（包首页）与发布元数据：`description`、`license`、`repository`、`homepage`、`readme`
- 7 条测试：三份本体装载、未注册报错、成环本体回归、报告四组无失败、between 走通与停机、映射表键

### 修复

- 复合表只建到长度 3。原来建到全闭包，遇到成环的本体（`CodeEvidence` 自环、`WorkOrder ↔ WorkRecord` 互指）组合数失控，`qtcloud-code-cli` 实测吃到 3GB 才中止
- 本体与映射表由 `include_str!` 编进二进制。`CARGO_MANIFEST_DIR` 指向构建期的源码目录，从 crates.io 装下来的二进制没有那个目录，每条命令都会读不到文件

### 变更

- `qtcloud-code-cli-category`、`qtcloud-work-cli-category` 改名为 `qtcloud-code-cli`、`qtcloud-work-cli`
- 开发指南六篇按最新实现重写
- CI 由 push 触发的 `ci.yml` 换成 tag 触发的 `release-cli`：质量门禁 → 三平台二进制 → GitHub Release → crates.io

### 移除

- 演示用的 `entity` / `process` 范式与 `entity--process` 映射表
