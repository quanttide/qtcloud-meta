# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

条目标题带 `provider/` 前缀，与 tag `provider/v*`、`internal/version` 三者一致。

---

## [Unreleased]

## [provider/v0.1.1] - 2026-12-24

### Changed

- 领域隔离线正式版：`0.1.1-rc.1` → `0.1.1`；接口与 `0.1.1-rc.1` 一致、无新接口，域路径、字段、错误码延续冻结
- `internal/version` = `0.1.1`（与 tag `provider/v0.1.1`、本条三处同号）
- 文档状态标注同步到 `0.1.1`

## [provider/v0.1.1-rc.1] - 2026-12-24

### Changed

- 领域隔离线 rc 段：接口形状冻结（域路径、字段、错误码不再变更）；接口与 beta.1 一致，无新接口；beta.1 的 `list` 属性拒 `pattern` 与共享一致性夹具收口
- `internal/version` = `0.1.1-rc.1`（与 tag 三处同号），版本线与其余四端位同号
- 文档状态标注同步到 `0.1.1-rc.1`

## [provider/v0.1.1-beta.1] - 2026-12-24

### Changed

- 段间晋级：`0.1.1-alpha.1` → `0.1.1-beta.1`——领域隔离线 alpha 段判据达成（域形状落地、测试全绿；`meta` 与 `pay` 两域迁移完成且读回与迁移前一致；网关新路由登记生效）；五端位版本号同号
- 本体子集收紧：`list` 属性除不带 `values` 外也不得带 `pattern`（与 cli、SKILL 口径一致）
- 测试新增与 cli 共读的 `fixtures/conformance/` 判据一致性夹具（`internal/mdm/conformance_test.go`）：同一份本体与待判数据变异用例两端同跑，判据漂移直接红
- 文档状态标注同步到 `0.1.1-beta.1`

## [provider/v0.1.1-alpha.1] - 2026-12-24

### Added

- 领域（domain）隔离：
  - 本体顶层新增必填 `domain`（仅允许 `[a-z][a-z0-9-]*`）；`domain` + `slug` 唯一定位一份本体，`slug` 退成域内唯一，不同域可同名共存（如 `meta/category` 与 `pay/category`）。
  - 新增 `GET /domains`：从 `{domain}/ontology/` 目录判定已存在的域，返回 `[{domain, ontologies:[slug…]}]`。
  - 新增子命令 `migrate-domain --domain <d> --slugs <slug,slug> [--sources <source_sys,source_sys>]`：把根下旧位置（`ontology/{slug}.yaml`、`golden/{slug}/…`、`counter/{slug}_seq.txt`）与指定来源的 `mapping/{source_sys}/…`、`quarantine/…` 搬进 `{domain}/…`（先拷新键再删旧键，目标键已存在则跳过，幂等），搬完对该域每个 slug 重建索引并输出搬运对象数；不注入 `domain` 字段（本体文件里的 domain 由写方负责）。
  - 夹具改为两域：`testdata/meta/ontology/{category,ontology,golden}.yaml` 与 `testdata/pay/ontology/{category,order}.yaml`。

### Changed — 破坏性变更（硬切不保兼容）

- **对象键全部加域段**：`{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`、`{domain}/mapping/{source_sys}/{source_id}.json`、`{domain}/counter/{slug}_seq.txt`、`{domain}/quarantine/…`；配置仍前缀制，域段拼在配置前缀之前，不写死域名。`inbox/` 与 `categories.json` 留根下、不属域。
- **REST 路径全部加域段**：`GET /domains/{domain}/ontology`（列举）、`GET/PUT /domains/{domain}/ontology/{slug}`、`GET/POST /domains/{domain}/golden/{slug}`、`GET /domains/{domain}/golden/{slug}/index`、`GET /domains/{domain}/golden/{slug}/{mdm_id}`、`GET /domains/{domain}/mapping/{source_sys}/{source_id}`、`GET /domains/{domain}/quarantine`、`GET /domains/{domain}/quarantine/{name}`；`PUT` 校验请求体 `domain` 与路径一致（不一致 400 `validation_failed`）；域名格式非法 400 `invalid_argument`，域或本体不存在 404 `not_found`。`/healthz`、`/version`、`/me`、`/categories*` 路径不变。
- **旧无域路径不再服务（不并存）**：`/ontology*`、`/golden*`、`/mapping*`、`/quarantine*` 一律 404。
- 子命令参数改为 `process <domain> <slug>`、`rebuild-index <domain> <slug>`。
- **迁移步骤**（桶内数据一次做完）：先给各本体文件补顶层 `domain` 字段（写方负责，`migrate-domain` 不注入）；再按域执行 `qtcloud-meta-provider migrate-domain --domain <d> --slugs <slug,slug> --sources <sys,sys>`（如 `meta` 与 `pay` 各跑一次）；命令会搬对象并重建各 slug 索引，可幂等重跑；迁移完成后旧无域位置再无对象。
- `internal/version` = `0.1.1-alpha.1`。


## [provider/v0.1.0] - 2026-12-24

### Added

- 0.1.0 正式版交付的能力：
  - 三份核心本体（范畴 `category`、本体 `ontology`、黄金记录 `golden`）；本体按实体 slug 分片（`ontology/{slug}.yaml`、`golden/{slug}/{index.json,{mdm_id}.json}`、`counter/{slug}_seq.txt`）。
  - 读面公开免鉴权：`GET /ontology`、`GET /ontology/{slug}`、`GET /golden/{slug}`、`GET /golden/{slug}/{mdm_id}`、`GET /golden/{slug}/index`、`GET /mapping/{source_sys}/{source_id}`、`GET /quarantine`、`GET /quarantine/{name}`、`GET /healthz`、`GET /version`、`GET /me`、`GET /categories`、`GET /categories/{name}`；写口两条，均需身份云 Bearer：`POST /golden/{slug}`（按该实体本体同步校验处理）与 `PUT /ontology/{slug}`（整份替换该份本体，校验请求体 slug 与路径一致）。
  - 本体固定子集含 `slug`、`entity`、`id_prefix`、`identity`、`attributes`、约束语法白名单与 `list` 属性类型（两类通用约束：`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`）；`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`。
  - 子命令 `process <slug>` 与 `rebuild-index <slug>`；CLI 侧配套命令 `ontology validate` / `ontology list` / `ontology get` / `ontology update`、`golden validate` / `golden create`、`whoami`、`paradigm`（`within` / `between`）与 `property calibrate`。

### Changed

- `internal/version` = `0.1.0`。接口形状自此冻结，0.1.1 起只收非阻塞缺陷。

## [provider/v0.1.0-rc.1] - 2026-12-24

### Changed

- 接口形状冻结（`0.1.0-rc` 段）：接口路径、字段、错误码全部冻结，此后只接受缺陷修复与文档改动，不再新增或变更接口：
  - 本体按实体 slug 分片；本体子集含 `slug`（`[a-z][a-z0-9-]*`）、`id_prefix`（`^MDM-[A-Z]{1,2}-$`）、属性类型 `list` 与两类通用约束语法（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`）；`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`。
  - 写口两条，均需 Bearer：`POST /golden/{slug}`（按该实体本体提交，同步校验处理）与 `PUT /ontology/{slug}`（整份替换该份本体，校验请求体 slug 与路径一致）。
  - 读面公开免鉴权：`GET /ontology`、`GET /ontology/{slug}`、`GET /golden/{slug}`、`GET /golden/{slug}/{mdm_id}`、`GET /golden/{slug}/index`、`GET /mapping/{source_sys}/{source_id}`、`GET /quarantine`、`GET /quarantine/{name}`、`GET /healthz`、`GET /version`、`GET /me`、`GET /categories`、`GET /categories/{name}`。
- `internal/version` = `0.1.0-rc.1`。

## [provider/v0.1.0-beta.6] - 2026-12-24

### Added

- 多本体与按实体 slug 分片（元云自举：范畴、本体、黄金记录三份本体）：
  - 本体文件新增顶层字段 `slug`（对象键与路径段，仅允许 `[a-z][a-z0-9-]*`）与 `id_prefix`（锚点前缀，必须匹配 `^MDM-[A-Z]{1,2}-$`），二者纳入本体子集校验；`entity` 只要求非空，不再硬编码实体名。
  - 属性类型白名单新增 `list`（记录里必须是字符串数组、元素非空；YAML 只写 `type: list`，不带 `values`）；约束 `X 不可为空` 对 list 值指数组非空。
  - 路由按 slug 分片：`GET /ontology`（列举本体，每项给 `slug`、`entity`、`object`）、`GET /ontology/{slug}`（该份原文）、`PUT /ontology/{slug}`（Bearer，写单份并校验请求体 slug 与路径一致）；`GET /golden/{slug}`（列举，排除 `index.json`，支持 `?limit=`）、`GET /golden/{slug}/index`、`GET /golden/{slug}/{mdm_id}`；`POST /golden/{slug}`（Bearer，按该实体本体提交）。`/mapping/*`、`/quarantine*`、`/healthz`、`/version`、`/me`、`/categories*` 不变。
  - 对象键按 slug 派生：`ontology/{slug}.yaml`、`golden/{slug}/{index.json,{mdm_id}.json}`、`counter/{slug}_seq.txt`；`mdm_id` 用该份本体的 `id_prefix` + 6 位序号，格式 `^MDM-[A-Z]{1,2}-\d{6}$`；`GET/POST` 不存在本体回 404 `not_found`；本体每次请求按 slug 重读、不缓存进程内。
  - 子命令 `process <slug>` / `rebuild-index <slug>` 按 slug 消费/重建。
- `src/provider/testdata/ontology/` 放入三份本体夹具（`category.yaml`、`ontology.yaml`、`golden.yaml`），内容与 `src/cli/examples/ontology/` 逐字一致。

### Changed

- 本体解析与约束通用化：`internal/ontology` 不再硬编码实体名与客户常量，约束改为解析两类通用规则（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`），在本体校验时核对属性存在、枚举属性与取值、目标属性存在，在记录校验时逐条执行；约束语法不合法或指向不存在的属性/取值返回 400。
- 配置三段式对象布局改为前缀制：`ontology_prefix`（默认 `ontology/`）、`golden_prefix`（默认 `golden/`）、`mapping_prefix`（默认 `mapping/`）、`counter_prefix`（默认 `counter/`）、`inbox_prefix`（默认 `inbox/`）、`quarantine_prefix`（默认 `quarantine/`）；环境变量对应 `QTCLOUD_META_ONTOLOGY_PREFIX`、`QTCLOUD_META_GOLDEN_PREFIX`、`QTCLOUD_META_MAPPING_PREFIX`、`QTCLOUD_META_COUNTER_PREFIX`、`QTCLOUD_META_INBOX_PREFIX`、`QTCLOUD_META_QUARANTINE_PREFIX`。
- 删除示例客户本体与客户示例（`customer.yaml`、`credit_code`、`cust_type` 等全部改换为元云自己的范畴本体及范畴/本体/黄金记录示例；`MDM-C-` 前缀不再作为当前口径），测试夹具、代码注释、README、ROADMAP、`docs/dev-guide/provider.md`、`docs/api-references/provider.md` 同步；新增校验规则与列表类型测试、按 slug 路由与 404 测试、多本体列举测试。
- `internal/version` = `0.1.0-beta.6`。

## [provider/v0.1.0-beta.5] - 2026-12-24

### Added

- 本体写入端点 `PUT /ontology`（整份替换唯一本体对象，对象键取配置 `ontology_key`，默认 `ontology/customer.yaml`）：
  - 鉴权同 `POST /golden`：必须 `Authorization: Bearer <token>` 回查身份云 `/userinfo` 判人，失败一律 `identity.WriteHTTPError`（401 `authorization_required` / `token_revoked` / `token_expired`，上游故障 502 `auth_upstream_unavailable`）。
  - 请求体是本体 YAML 原文；不强制 Content-Type，宽容接受 `text/yaml`、`application/yaml` 或纯文本；请求体上限 1 MiB，超过回 413 `payload_too_large`。
  - 写入前复用 `internal/ontology` 的同一套解析与校验（与启动、`process` 同一口径）：本体子集规则不过、空请求体或非 YAML 回 400 `validation_failed`（`message` 写明哪条规则不过），**不覆盖已有本体**；合规覆盖写并回 200 `{"object":"ontology/customer.yaml"}`；写失败 500 `internal_error`。
  - 本体内存快照口径明确：服务端不缓存在进程内的本体——`GET /ontology`、`POST /golden` 每次请求直接从对象存储读取，`process` 每次运行重读；`PUT /ontology` 写成功后后续请求与下一次 `process` 立即使用新本体，无需重启。README 与 `docs/api-references/provider.md` 写明该生效时机。
  - CORS 放行方法增加 `PUT`（`GET, HEAD, POST, PUT, OPTIONS`，`OPTIONS` 预检仍回 204）。
- 测试：新增 `internal/api/ontology_write_test.go`（httptest + 内存假 store + 假身份云，无真实网络）覆盖合规本体 PUT 200 且对象覆盖写、`GET /ontology` 与后续 `POST /golden` 立即生效、Content-Type 宽容接受、各条本体规则不合规（entity 非客户、identity.by 非 required+unique、on_conflict 非 quarantine、非白名单 constraint、属性类型不支持）/空体/非 YAML 各 400 且不覆盖旧本体、无令牌/令牌撤销/过期/无效 401 与上游故障 502 且不覆盖、超 1 MiB 413 与存储写失败 500；`cors_test.go` 断言放行 `PUT`；既有测试全绿。

### Changed

- 文档与版本：`docs/api-references/provider.md` 的 ontology 章节改为读/写两条（`GET /ontology` 与 `PUT /ontology`：方法、鉴权、请求响应示例、错误码、本体生效时机），端点总表、认证表、错误码表与一致性声明同步；`docs/dev-guide/provider.md` 第 4.2 节本体有效性、第 8 节接口约定、第 10 节治理与第 11 节验收项同步；`src/provider/README.md` 版本号、路由表、CORS、对象布局注释、环境变量表与验证命令同步；`internal/version` = `0.1.0-beta.5`；ROADMAP 勾选。

## [provider/v0.1.0-beta.4] - 2026-12-24

### Added

- REST 风格主数据读写口上线（资源名只用 `ontology` / `golden` / `mapping` / `quarantine` / `index`，数据面仍是桶里既有对象，REST 是它们之上的读写口）：
  - 读面公开、免鉴权：`GET /ontology`（本体原文，`text/yaml`）、`GET /golden`（列举黄金记录，排除 `index.json`，可选 `?limit=` 正整数截断，返回 JSON 数组）、`GET /golden/{mdm_id}`（单条黄金记录，格式非法 400 `invalid_argument`，不存在 404 `not_found`）、`GET /golden/index`（倒排索引原文）、`GET /mapping/{source_sys}/{source_id}`（映射查询，路径段仅 `[A-Za-z0-9_-]+`）、`GET /quarantine`（隔离区列表，每行含对应 `.error.json` 的 `rule`/`reason`/`failed_at` 等）、`GET /quarantine/{name}`（单个隔离对象原文）。
  - 写面 `POST /golden`：必须 `Authorization: Bearer`，先回查身份云 `/userinfo` 判人（失败一律 `identity.WriteHTTPError`：401 `authorization_required` / `token_revoked` / `token_expired`，上游故障 502 `auth_upstream_unavailable`）；请求体同规格第 5.1 节（`source_sys`/`source_id`/`synced_at`/`data`），先按外壳与本体校验，不过 400 `validation_failed`（`message` 写规则与原因、不落任何主数据对象）；通过后复用 `process` 同一份 `internal/mdm` 处理逻辑同步完成识别 → 新建或合并 → 写 mapping / 黄金记录 / index / counter，新建或合并回 201 `{"mdm_id":"...","action":"created|merged"}`；冲突等无法判定进隔离区并写 `.error.json`，回 422 `quarantined`。
  - 错误码表补齐：400 `invalid_argument` / `validation_failed`、404 `not_found`、422 `quarantined`、500 `internal_error`、401/502 身份码；读失败一律报错不伪装空；对象键与前缀仍走 `internal/config`。
- `internal/mdm`：抽出单条 `processRecord` 供 `process` 与写面共用，新增 `Processor.Submit` 同步提交（校验失败不写隔离、冲突写隔离且不删不存在的 inbox 对象）；导出 `Layout.IndexKey/GoldenKey/MappingKey` 与 `mdm.IsSafeID` 供 API 复用。
- `internal/api/data.go`：新增 `DataHandler` 与七条读端点、`SubmitHandler`；`Router(auth, cats, data)` 挂载；`cmd/server` 主数据 store 与 `mdm.LayoutFromConfig` 装配（`file`/`oss` 同形）；CORS 放行 `POST`（`OPTIONS` 预检仍 204）。
- 测试：新增 `internal/api/data_test.go`（httptest + 内存假 store + 假身份云，无真实网络）覆盖各读端点 200/404/参数 400、`GET /golden` 过滤 `index.json` 与 limit、`POST /golden` 新建 201（golden/mapping/index/counter 全落）、同识别码合并 201 不新增 mdm_id、同源同 ID 重投幂等、校验失败 400 且不落对象、映射冲突 422 进隔离并写 `.error.json`、无令牌/令牌撤销/过期/无效 401 与上游故障 502 且不写入、存储故障 500 不伪装空；既有测试全绿。

### Changed

- 文档与版本：`docs/api-references/provider.md` 重写为 REST 端点表（方法 + 路径 + 用途 + 成功码一张表）与逐资源请求响应示例、错误表、鉴权口径，明确「数据面仍是对象存储里的那些对象，REST 是它们之上的读写口」；`docs/dev-guide/provider.md` 第 8 节接口约定、第 9 节校验关系、第 11 节验收项同步；`src/provider/README.md` 路由表、CORS 与验证命令同步；`internal/version` = `0.1.0-beta.4`；ROADMAP 勾选。

## [provider/v0.1.0-beta.3] - 2026-12-24

### Removed

- 下线 `beta.2` 的 REST 写入端点 `POST /records`：删除 `internal/api/records.go` 与 `records_test.go`，路由不再注册写面，CORS 回到只放行 `GET`/`HEAD`/`OPTIONS`（`OPTIONS` 预检仍回 204），`cmd/server` 撤掉只为该端点装配的依赖。
- `internal/mdm` 撤掉只为提交侧导出的 `ValidateInbox` 与 `Layout.InboxKey`；消费侧 `parseInbox` 与 `process` / `rebuild-index` 子命令不变。
- 端点只剩只读：`GET /healthz`、`GET /version`、`GET /me`、`GET /categories`、`GET /categories/{name}`；服务端不提供写入/查询 HTTP API，数据面是对象存储文件级接口（`ontology/`、`golden/`、`mapping/`、`counter/`、`inbox/`、`quarantine/`），处理仍由 `process` 子命令触发，索引重建仍由 `rebuild-index` 触发。
- 文档同步：README 路由表、`docs/api-references/provider.md` 写入端点章节、`docs/dev-guide/provider.md` 第 8、9 节去掉提交侧校验与 `POST /records`，口径回到对象存储文件级。

## [provider/v0.1.0-beta.2] - 2026-12-24

### Added

- REST 创建端点 `POST /records`（公开、免鉴权、走 CORS，不新增同步查询端点）：请求体是一条父登记原始对象（`source_sys` / `source_id` / `data`，与 inbox 对象同形）；服务端按现有 `ontology` + `mdm` 口径先校验（必填、`[A-Za-z0-9_-]+` 格式、本体属性子集），不合规回 400 `validation_failed`（`message` 写明规则，如 `required：name 不可为空`），合规则写入 `inbox/<source_sys>_<source_id>.json` 并回 201 `{"object":"inbox/<source_sys>_<source_id>.json"}`；同 `source_sys` + `source_id` 重投覆盖写同一 inbox 对象（幂等、不积垃圾）；读本体失败或写 inbox 失败回 500 `internal_error`，不伪装成功。写入后仍由 `process` 子命令消费。
- `internal/mdm` 导出 `ValidateInbox` 与 `Layout.InboxKey`，提交侧与消费侧共用同一套校验口径与 inbox 命名规则；`internal/api` 新增 `records.go`；CORS 放行 `POST`；`cmd/server` 装配记录端点并复用同一驱动/路径的 store（`file` / `oss` 两驱均能写 inbox）。
- 测试：`internal/api/records_test.go`（httptest + 假 store，无真实网络）覆盖合规记录 201 且 inbox 对象落地并字段一致、违必填/违格式/违属性各 400 且不写入、同名重投 201 且对象数不增、写失败/读本体失败/本体缺失 5xx；既有 `/healthz`、`/version`、`/me`、`/categories`、CORS 测试保持全绿。

## [provider/v0.1.0-beta.1] - 2026-12-24

### Added

- 主数据 + 配套本体 MVP（按 `docs/dev-guide/provider.md` v1.1 精简实现版与 `docs/api-references/provider.md` 文件级契约落地）。
- 本体解析与校验 `internal/ontology`：只解析 `ontology/customer.yaml` 固定子集——`entity` 必须为「客户」、`identity.by` 必须指向 `required:true` 且 `unique:true` 字段、`identity.on_conflict` 仅支持 `quarantine`、属性 `type` 仅支持 `string` / `enum` 及 `required`/`unique`/`pattern`/`values`、`constraints` 仅两条白名单（`cust_type=企业 时 credit_code 必填`、`name 不可为空`）；`relations` 保留但不解析、不参与计算。本体无效时处理函数停止消费、不动 inbox，报错说明哪条不合法；本体每次处理从存储重读，不缓存。
- 多对象存储 `internal/store`：在既有 `Load`/`Save` 之上扩展 `Get`/`Put`/`Delete`/`List(prefix)`，`file` 与 `oss` 两驱动同形——目录按以 `/` 结尾的 0 字节对象上报、不报遍历起点自身，读与列举失败一律上抛为 error，不伪装成空。
- 串行处理函数子命令 `qtcloud-meta-provider process`：一次串行列举 `inbox/*.json` 按对象名排序处理——本体校验 → 属性校验 → 幂等键 `source_sys+source_id` → 识别字段 → 合并或新建 → 写 mapping / 黄金记录 / index / counter → 删 inbox 原对象；异常进 `quarantine/{原名}_{UTC时间戳}.json` 与 `.error.json` 后删除 inbox 原对象；`index.json` 损坏时停止消费、不动 inbox；单消费者串行、无 CAS/If-Match。
- 离线索引重建子命令 `qtcloud-meta-provider rebuild-index`：扫描 `golden/customer/*.json` 重建 `golden/customer/index.json`，供索引损坏时手工运行。
- 对象布局与规则：`ontology/customer.yaml`、`golden/customer/{index.json,{mdm_id}.json}`、`mapping/{source_sys}/{source_id}.json`、`counter/customer_seq.txt`、`inbox/`、`quarantine/`；`MDM_ID` 格式 `MDM-C-{6位序号}`；黄金记录带 `sources[]`（`sys`/`id`/`synced_at`）与 UTC `updated_at`；合并规则为「非空新值覆盖、空值不覆盖、sources 按 sys+id 去重追加」；新建写序为 counter 取号 → mapping 占位 → 黄金记录 → index → 删 inbox；mapping 占位后中断重试按 mapping 的 `mdm_id` 补建、不新取号；counter 允许跳号。
- 配置三段式新增主数据对象项：`ontology_key`（默认 `ontology/customer.yaml`）、`golden_prefix`（`golden/customer/`）、`mapping_prefix`（`mapping/`）、`counter_key`（`counter/customer_seq.txt`）、`inbox_prefix`（`inbox/`）、`quarantine_prefix`（`quarantine/`），环境变量前缀仍为 `QTCLOUD_META_`（`QTCLOUD_META_ONTOLOGY_KEY` 等）；HTTP 路由不新增业务端点，默认不带子命令仍起 HTTP 服务，既有 `/healthz`、`/version`、`/me`、`/categories`、`/categories/{name}` 与 CORS 不变。
- 测试：`internal/ontology` 覆盖固定子集解析、无效本体逐条报错、数据必填/类型/枚举/pattern/两条白名单约束、relations 忽略；`internal/mdm` 覆盖合规数据生成记录/index/mapping、同识别码合并、同源同 ID 幂等、各类违规 quarantine + error.json、mapping 冲突隔离、占位中断补建不取号、relations 不影响处理、索引损坏停止消费与 rebuild-index 重建、本体无效不动 inbox、串行按对象名排序；`internal/store` 覆盖两驱动 `Get`/`Put`/`Delete`/`List` 形状一致（含目录 0 字节对象与不报起点）与读/列举失败报错。

## [provider/v0.1.0-alpha.3] - 2026-12-24

### Added

- CORS：`WithCORS` 中间件包住全部路由——允许任意来源跨域读（`Access-Control-Allow-Origin: *`，
  放行 `Content-Type` / `Authorization`，预检 `OPTIONS` 回 204）。lite 网页版
  （`https://lite.meta.cloud.quanttide.com`）与服务不同源，前端直接 fetch 需要它。

## [provider/v0.1.0-alpha.2] - 2026-12-24

### Added

- 两个只读端点（直挂根路径，公开、不校验身份）：`GET /categories` 原样返回桶内 `categories.json` 对象（grids 2 个、cells 共 18、ungridded 2；对象不存在回 404 `not_found`）；`GET /categories/{name}` 返回单条范畴，`name` 大小写不敏感，格内范畴返回 `{"name","label","grid","gridTitle","row","col"}`，不占格范畴返回 `{"name","label","ungridded":true,"role"}`，查不到回 404 `not_found`。
- 第二份对象配置 `CategoriesKey`（JSON `categories_key`，环境变量 `QTCLOUD_META_CATEGORIES_KEY`，默认 `categories.json`）；启动时用同一 Driver/Path、不同 Key 建第二个 store。
- 启动语义：范畴对象启动时 `Load` 一次并缓存，请求时不再回源对象存储；`Load` 返回 error（鉴权、网络、桶不存在、本地读失败）拒绝启动，不给空默认、不降级；`found=false`（对象尚未上传）允许启动，其余端点照常，两个范畴端点回 404 `not_found`。
- 测试：`internal/api` 覆盖 `/categories` 与 testdata 逐字段相等、cells 计数、`/categories/{name}` 格内/不占格/大小写/404、空数据 404 且 `/healthz` 200、Load 报错与非法 JSON 上抛、启动只 Load 一次不随请求回源；`internal/config` 覆盖 `categories_key` 默认/JSON/环境变量/空值拒绝；`cmd/server` 覆盖启动路径 Load 失败拒绝启动与 found=false 放行。

## [provider/v0.1.0-alpha.1] - 2026-12-23

### Added

- 首个版本：量潮元云 provider 服务骨架，Go 单二进制 `qtcloud-meta-provider`，模块 `github.com/quanttide/qtcloud-meta-provider`，多阶段 Dockerfile（`golang:1.26-alpine` 构建 → `alpine:3.20` 运行，非 root `app` 用户，EXPOSE 8080），供 FC 3.0 容器部署。
- 三个端点（路由直挂根路径，net/http「方法 + 路径」模式）：`GET /healthz`（200 + 纯文本 `ok\n`）、`GET /version`（200 + `{"version":"0.1.0-alpha.1"}`）、`GET /me`（把 `Authorization` 原样交给身份云 `/userinfo`，成功返回账号信息，失败一律走 `identity.WriteHTTPError`）。
- 身份客户端注入 15 秒超时的 `http.Client`，避免容器冷启动首次 TLS 握手吃满 toolkit 默认的 5 秒超时。
- 三段式配置：默认值 → `CONFIG_PATH` JSON → `QTCLOUD_META_*` 环境变量逐项覆盖（OSS 凭证沿用 `QTCLOUD_OSS_*`），`AuthBase()` 调 toolkit 的 `identity.AuthBaseURL(c.APIBaseURL)` 派生，不合法即启动失败。
- 持久化两驱动：`file`（本地目录 + 文件名，给开发与测试）与 `oss`（桶名 + 对象键，给生产），`store.New` 按驱动分发，Driver 空按 file；读失败一律上抛为 error，不伪装成空；oss 缺桶名或凭证直接拒绝启动。
- 统一响应形状：成功走 `WriteJSON`，错误为 `{"error":{"code","message"}}`；日志用 `log/slog`（text / json 与级别可配），进程收 SIGINT/SIGTERM 后 10 秒优雅关闭。
- 测试：`internal/api` 覆盖 `/healthz`、`/version` 与 `/me` 成功路径及失败矩阵（无 Authorization、上游 401 三码、上游 500、200 无 `sub`、上游连接失败）；`internal/config` 覆盖三段顺序与校验；`internal/store` 用 `httptest` 假 OSS 服务覆盖写后读回与读失败；`cmd/server` 覆盖身份客户端超时与关闭时长。
- 环境变量表见 `README.md` 的变量表。
