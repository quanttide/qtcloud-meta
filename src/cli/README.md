# qtcloud-meta CLI

量潮元数据命令行，系统的元认知工具：写资料的 AI 没有连续的记忆，概念容易不一致，它把「什么算一致」立成概念体系，拿去照系统写下的资料。出五份报告：范式内看这套结构自不自洽、能不能复合出新关系；范式间看两个范式之间怎么走映射、缺什么规则；属性校准看字段用法合不合标准；本体校验看一份本体是否落在 provider 规格第 4 节的本体子集内；黄金记录校验按本体与规格第 5.2 节逐条核本地黄金记录（加 `--pending` 则按待判数据外壳与本体属性、约束预检）。`golden create` 把待判数据按域与实体 slug 逐条提交到 provider `/domains/{domain}/golden/{slug}`（提交后的校验、合并、进隔离与索引在服务端完成），`ontology update` 先在本地按本体子集校验再把本地本体 YAML 原文整份写入服务端 `/domains/{domain}/ontology/{slug}`（`--dry-run` 只预检），`ontology list` / `ontology get`、`golden list` / `golden get` / `golden index`、`mapping get`、`quarantine list` / `quarantine get` 只读查服务端对应读口，`whoami` 只读查 qtcloud-auth 账号。报告只出事实，判断由拿报告的一侧做。当前版本 `0.1.1-beta.1`（领域隔离：元云自己的域名是 `meta`，支付云是 `pay`）。

## 安装

```bash
cargo install qtcloud-meta-cli
```

## 用法

```bash
qtcloud-meta --version
qtcloud-meta paradigm within  <范式>            [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
qtcloud-meta paradigm between <源范式> <目标范式> [--format md|json] [--out <路径>] [--examples-dir <目录>]
qtcloud-meta property calibrate <YAML文件...> [--format md|json] [--out <路径>] [--strict] [--examples-dir <目录>]
qtcloud-meta ontology validate  <本体文件或目录...> [--format md|json] [--out <路径>] [--strict]
qtcloud-meta ontology update    <本体文件> [--domain <domain>] [--dry-run]
qtcloud-meta ontology list      [--domain <domain>]
qtcloud-meta ontology get       <slug> --domain <domain>
qtcloud-meta golden validate    <文件...> [--ontology <本体.yaml>] [--pending] [--domain <domain> --entity <slug>] [--format md|json] [--out <路径>] [--strict]
qtcloud-meta golden create      <待判数据.json...> --entity <slug> --domain <domain>
qtcloud-meta golden list        --entity <slug> --domain <domain> [--limit <N>]
qtcloud-meta golden get         <MDM_ID> --entity <slug> --domain <domain>
qtcloud-meta golden index       --entity <slug> --domain <domain>
qtcloud-meta mapping get        <SOURCE_SYS> <SOURCE_ID> --domain <domain>
qtcloud-meta quarantine list    --domain <domain>
qtcloud-meta quarantine get     <NAME> --domain <domain>
qtcloud-meta whoami
```

表分两层：仓库内 `examples/paradigm/`、`examples/between/` 是正本——装载时从当前目录向上找文件，找到读文件；装完的二进制在别处运行、向上找不到表目录时，回落到内置快照（三份本体 `qtcloud-meta-cli-category`、`qtcloud-code-cli`、`qtcloud-work-cli`），装完即可用。报告的装载步会注明本次读的是文件还是快照；`--examples-dir <目录>` 可显式指定表目录（兼容 `<目录>/examples/...` 与 `<目录>/...`），给后不再向上搜索。

```bash
qtcloud-meta paradigm within qtcloud-work-cli
qtcloud-meta paradigm between qtcloud-code-cli qtcloud-work-cli --examples-dir examples
```

范式间配了三条走向，首尾相接成圈：`code → work → meta → code`。反向没有映射表，会停在第 4 步生成 change_request——报告会指到该补的具体文件（`examples/between/<源>--<目标>.yaml`），补完复跑即接上：停机位是回路的入口，不是错误。

属性校准对着标准属性表核字段用法：标准在 `examples/property/standard.yaml`（OpenAPI 风格：type／format／pattern／enum，type 本身也是标准属性之一），装载同上文件优先、快照保底；标准先自检再校准，失败逐条列出，标准外字段进待收录清单（补标准表后复跑即接上）。

本体校验按 `docs/dev-guide/provider.md` 第 4 节的本体子集逐项核（`examples/ontology/` 下三份自举本体：范畴 `category.yaml`、本体 `ontology.yaml`、黄金记录 `golden.yaml`）：顶层 `domain`（`[a-z][a-z0-9-]*`，必填；`domain` 与 `slug` 一起唯一定位一份本体，`slug` 只在域内唯一）、`slug`（`[a-z][a-z0-9-]*`）与 `id_prefix`（`^MDM-[A-Z]{1,2}-$`）按格式必填，实体名必填非空且不再硬编码，识别字段、`on_conflict`、属性类型（`string` / `enum` / `list`，`list` 本体只写 `type: list`、不带 `values` 或 `pattern`，记录里须为非空字符串数组）与通用约束（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`，并核对属性与枚举取值存在）逐条判；可传多份文件或目录（读其中全部 `.yaml` / `.yml`）。不合规项列规则、字段与原因，合规则交代解析出的 domain、slug、实体、id_prefix、识别字段、属性清单与约束。三份自举本体的 `domain` 都是 `meta`（元云自己的域；支付云是 `pay`）。校验判据与 provider 共用夹具 `fixtures/conformance/`，两端测试同跑。

本体写入走 `ontology update <本体.yaml> [--domain <domain>] [--dry-run]`：读本地文件原文并从顶层 `domain` + `slug` 定目标路径，先在本地按本体子集完整校验（不合规本地报错、不发请求；`--domain` 可省，给了且与文件内 `domain` 不一致也在本地报错），再整份 `PUT <基址>/domains/{domain}/ontology/{slug}` 带身份云令牌；合规 200 打印 `已更新：{object}` 并整份替换服务端该本体，不合规 400 打 `error.code` / `error.message` 且不覆盖，退出码 1。`--dry-run` 只做本地校验与路由预演，不取令牌、不发请求，打印 `预检通过（未写入）：{domain}/ontology/{slug}.yaml`。认证与基址与 `whoami`、`golden create` 共用：基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`），令牌取共享凭据文件里 `<网关基址的 origin>/qtcloud-auth` 那节，没有令牌直接报错并指去 `qtcloud-auth login`，不发请求、不自动登录。**写入是整份替换**：服务端每次处理重读本体，属性校验、识别字段（`identity.by`）、合并判同、索引都跟着变，旧黄金记录不自动重算，也没有版本历史或回滚。

黄金记录校验按 `docs/dev-guide/provider.md` 第 5.2 节的黄金记录字段与第 4 节的本体子集逐条核本地 JSON（一条对象、数组或目录里的 `.json`）：`mdm_id` 形如 `MDM-<1–2位大写字母>-{6位数字}`（`^MDM-[A-Z]{1,2}-\d{6}$`，三实体各自 `id_prefix` 如 `MDM-F-` / `MDM-O-` / `MDM-G-`），属性同层按本体核必填／类型（`string`／`enum`／`list`，list 须非空字符串数组）／枚举／`pattern`／识别字段／通用约束，`sources[]` 每项 `sys`／`id` 安全字符且 `synced_at` 为 RFC3339，`updated_at` 为 RFC3339；本体默认 `examples/ontology/category.yaml`（缺省只适用于 `meta/category`，跨域用 `--domain <domain> --entity <slug>` 只读向服务端取本体，或用 `--ontology` 换）；范畴黄金记录示例见 `examples/golden/category.json`。加 `--pending` 时校本地待判数据外壳（`source_sys` / `source_id` 只允许 `[A-Za-z0-9_-]+`、可选 `synced_at` 须为字符串、`data` 须为对象）与本体属性、约束，报告标题改成「待判数据校验报告」；不合规项逐条列规则、字段、原因，`--strict` 转非零退出。本命令不提交、不写对象存储。

黄金记录提交走 `golden create <待判数据.json...> --entity <slug> --domain <domain>`：读本地待判数据（一条对象、数组或目录里的 `.json`，每条含 `source_sys`／`source_id`／`data`），按域与实体 slug 逐条 `POST <基址>/domains/{domain}/golden/{slug}` 带身份云令牌，`--entity` 与 `--domain` 都必填，逐条打印服务端结果（`mdm_id` + `created`／`merged`，或错误 `code`／`message`）与汇总；缺 `--entity` 时本地报错并列出可用 slug（`category`、`ontology`、`golden`），缺 `--domain` 时本地报错并列出可用域（`meta`、`pay`），均不发请求；任何一条失败退出 1。**提交后处理在服务端完成**：校验、合并、进隔离与索引都在 provider，客户端只负责提交与转报结果。基址取 `QTCLOUD_META_API_BASE_URL`（默认 `https://api.quanttide.com/qtcloud-meta`）；令牌取共享凭据文件里键为 `<网关基址的 origin>/qtcloud-auth` 的那一节，与 `whoami` 共用凭据读取与 HTTP 客户端，没有令牌直接报错并指去 `qtcloud-auth login`，不发请求、不自动登录。提交前可用 `golden validate --pending --domain <domain> --entity <slug>` 做本地预检；提交后可用只读命令回读。

只读命令都走 provider 域段公开读口、免鉴权、原样打印返回体：`ontology list [--domain <domain>]`（不给域 GET `/domains` 列全部域，给了 GET `/domains/{domain}/ontology`）与 `ontology get <slug> --domain <domain>`（GET `/domains/{domain}/ontology/{slug}`）；`golden list --entity <slug> --domain <domain> [--limit N]`（GET `/domains/{domain}/golden/{slug}`）、`golden get <MDM_ID> --entity <slug> --domain <domain>`（GET `.../{mdm_id}`）、`golden index --entity <slug> --domain <domain>`（GET `.../index`）；`mapping get <SOURCE_SYS> <SOURCE_ID> --domain <domain>`（GET `/domains/{domain}/mapping/{source_sys}/{source_id}`）；`quarantine list --domain <domain>` 与 `quarantine get <NAME> --domain <domain>`（GET `/domains/{domain}/quarantine` 与 `.../{name}`）。域或 slug 非法、缺必填参数、`mdm_id` 形错、source 标识不合法或隔离对象名不合法都在本地报错、不发请求。

账号查询按量潮凭据惯例走 `whoami`：从 `QTCLOUD_CREDENTIALS`（默认 `~/.config/quanttide/credentials.json`）按身份云地址键（网关基址去尾斜杠 + `/qtcloud-auth`）取令牌，只读 `GET <基址>/me`（基址取 `QTCLOUD_META_API_BASE_URL`，默认 `https://api.quanttide.com/qtcloud-meta`），打印返回的账号 JSON；没有令牌直接报错并指去 `qtcloud-auth login`，不自动登录。

## 文档

包内 `docs/` 目录四篇：`index.md` 全局与导航，`user-guide/` 怎么用，`dev-guide/` 工程结构与实现，`api-references/` 接口现状。

## 依赖

范式底座是 [lau-category-theory](https://crates.io/crates/lau-category-theory) 0.1.0（MIT），本体与报告的序列化用 serde 系；`whoami`、`golden create`、`ontology update` 与只读命令的 HTTP 客户端用 reqwest（rustls）。

## 许可

CC BY 4.0，见仓库根 `LICENSE`。
