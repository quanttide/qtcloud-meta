# ROADMAP — qtcloud-meta provider

当前版本 `0.1.1`，接口形状已冻结（领域隔离线正式版）。已交付服务骨架、身份回查（`/healthz`、`/version`、`/me`）、标准范畴只读端点（`/categories`、`/categories/{name}`，元云元数据、不属域）、按领域隔离的多本体主数据（本体顶层必填 `domain`，`domain` + `slug` 唯一定位一份本体；对象键 `{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`、`{domain}/mapping/{source_sys}/{source_id}.json`、`{domain}/counter/{slug}_seq.txt`、`{domain}/quarantine/…`；子命令 `process <domain> <slug>` / `rebuild-index <domain> <slug>` / `migrate-domain`），以及按域隔离的 REST 读写口（`GET /domains`；读面公开：`/domains/{domain}/ontology`（列举）、`/domains/{domain}/ontology/{slug}`、`/domains/{domain}/golden/{slug}`、`/domains/{domain}/golden/{slug}/{mdm_id}`、`/domains/{domain}/golden/{slug}/index`、`/domains/{domain}/mapping/{source_sys}/{source_id}`、`/domains/{domain}/quarantine`、`/domains/{domain}/quarantine/{name}`；写面 `POST /domains/{domain}/golden/{slug}` 同步校验处理、`PUT /domains/{domain}/ontology/{slug}` 按本体子集校验后整份替换该份本体，均需 Bearer）。数据面仍是对象存储里的那些对象，REST 是它们之上的读写口。

## 已完成（`provider/v0.1.0`：正式版，已发）

- [x] 正式版发布：`internal/version` = `0.1.0`，CHANGELOG 新增 `provider/v0.1.0`（与 tag `provider/v0.1.0` 三处同号）；`validate-version.sh` / `validate-changelog.sh` 均过
- [x] 交付能力复核：三份核心本体（范畴、本体、黄金记录）、本体按实体 slug 分片、读面公开与两条写口（`POST /golden/{slug}`、`PUT /ontology/{slug}`，均需身份云 Bearer）、约束语法白名单与 `list` 类型、`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`、子命令 `process` / `rebuild-index`
- [x] 文档状态标注同步：`docs/dev-guide/provider.md`、`docs/api-references/provider.md`、`docs/dev-guide/index.md`、`docs/index.md`、`docs/user-guide/index.md`、README 当前版本改为 `0.1.0`；0.1.0 线内接口形状冻结；下一版 0.1.1 线承载领域（domain）隔离——属破坏性改动，见下

## 已完成（`provider/v0.1.0-rc.1`：接口形状冻结）

- [x] 接口形状冻结：接口路径、字段、错误码全部冻结——本体按实体 slug 分片，写口 `POST /golden/{slug}` 与 `PUT /ontology/{slug}`（均需 Bearer），本体子集含 `slug` / `id_prefix` / `list` / 两类通用约束语法，`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`；此后只接受缺陷修复与文档改动
- [x] 版本与文档：`internal/version` = `0.1.0-rc.1`，CHANGELOG 新增 `provider/v0.1.0-rc.1`（与 tag `provider/v0.1.0-rc.1` 三处同号）；`docs/dev-guide/provider.md`、`docs/api-references/provider.md`、README 状态标注同步
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`provider/v0.1.1-alpha.1`：领域隔离）

- [x] 本体子集收顶层 `domain`：必填、格式 `[a-z][a-z0-9-]*`，不合规本体 400；`domain` + `slug` 唯一定位一份本体，`slug` 退成域内唯一。
- [x] 对象键加域段，配置仍前缀制、域作为键前缀的一段（不写死域名）：`{domain}/ontology/{slug}.yaml`、`{domain}/golden/{slug}/…`（`index.json` 与 `{mdm_id}.json`）、`{domain}/mapping/{source_sys}/{source_id}.json`、`{domain}/counter/{slug}_seq.txt`、`{domain}/quarantine/…`；`inbox/` 与 `categories.json` 留根下。
- [x] 路由加域段（读公开、写要 Bearer 不变）：`GET /domains`（从 `{domain}/ontology/` 目录判定，返回 `[{domain, ontologies:[slug…]}]`）、`GET /domains/{domain}/ontology`、`GET/PUT /domains/{domain}/ontology/{slug}`、`GET/POST /domains/{domain}/golden/{slug}`、`GET /domains/{domain}/golden/{slug}/index`、`GET /domains/{domain}/golden/{slug}/{mdm_id}`、`GET /domains/{domain}/mapping/{source_sys}/{source_id}`、`GET /domains/{domain}/quarantine`、`GET /domains/{domain}/quarantine/{name}`；`/healthz`、`/version`、`/me`、`/categories*` 不动；域名格式非法 400，域或本体不存在 404 `not_found`；旧无域路径不再服务。
- [x] 子命令改为 `process <domain> <slug>`、`rebuild-index <domain> <slug>`；新增 `migrate-domain --domain <d> --slugs <slug,slug> [--sources <source_sys,source_sys>]`：把根下旧位置与指定来源的 mapping/quarantine 搬进 `{domain}/…`（先拷新键再删旧键，目标已存在跳过，幂等），不注入 `domain` 字段，搬完对该域每个 slug 重建索引，输出搬运对象数。
- [x] 测试：本体子集收 `domain` 必填/格式与跨域同名 slug、路由加域段与 `/domains` 列举、跨域同名 slug 对象共存、`migrate-domain` 幂等与不注入 domain、旧无域路径 404；`gofmt -l .` 空、`go build`/`go vet`/`go test ./... -count=1` 全绿。
- [x] 文档与版本：`docs/dev-guide/provider.md`、`docs/api-references/provider.md`、README 路由表/对象布局/环境变量同步；CHANGELOG 新增 `provider/v0.1.1-alpha.1`（写清破坏性：路径与对象键全变、旧路径不并存）；`internal/version` = `0.1.1-alpha.1`；夹具改为 `testdata/meta` 与 `testdata/pay` 两域。

## 本版：`provider/v0.1.1`（领域隔离，正式版）

- [x] 正式版发布：`internal/version` = `0.1.1`；CHANGELOG 新增 `provider/v0.1.1`（与 tag `provider/v0.1.1` 三处同号）
- [x] 发布验证：`provider/v0.1.1` 部署成功，线上 `/version` = `0.1.1`、`/domains` 两域与网关 `golden?limit=2` 回读通过
- [x] 文档状态标注同步到 `0.1.1`
- [x] 观察期无阻塞缺陷（用户拍板不等观察期，直接发正式版）

## 已完成（`provider/v0.1.1-rc.1`：领域隔离，rc 段）

- [x] 接口形状冻结：域路径、字段、错误码自 rc.1 起冻结；接口与 beta.1 一致、无新接口；beta.1 的 `list` 属性拒 `pattern` 与共享一致性夹具收口
- [x] 版本与文档：`internal/version` = `0.1.1-rc.1`；CHANGELOG 新增 `provider/v0.1.1-rc.1`；README、开发指南、接口参考、总览与用户指南状态标注同步
- [x] 发布验证：`provider/v0.1.1-rc.1` 部署成功，线上 `/version` 同号、`/domains` 两域与网关 `golden?limit=2` 回读通过

## 已完成（`provider/v0.1.1-beta.1`：领域隔离，beta 段补齐缺陷）

- [x] 段间晋级：alpha 段判据达成（域形状落地、测试全绿；两域迁移完成且读回与迁移前一致；网关新路由登记生效，见仓根 `TODO.md`），`internal/version` = `0.1.1-beta.1`；版本号与其余四端位同号
- [x] 本体子集收紧：`list` 属性除不带 `values` 外也不得带 `pattern`（与 cli、SKILL 口径一致）
- [x] 与 cli 共读 `fixtures/conformance/` 判据一致性夹具（`internal/mdm/conformance_test.go`），同一份本体与待判数据变异用例两端测试同跑
- [x] CHANGELOG 补 `provider/v0.1.1-beta.1` 小节（Added / Changed）；README、开发指南、接口参考、总览与用户指南同步
- [x] beta 验证一轮：`provider/v0.1.1-beta.1` 已推 tag 并部署，线上 `/version` 同号、两域读口与 `/domains` 回读通过

## 已知缺陷（`provider/v0.1.1` 后下一版）

- 不做：不加租户鉴权与域级权限、不引第二套存储、不为旧路径留兼容期
- 已知缺陷（从用户技能 `assets/skills/qtcloud-meta` 的绕法反推；rc 段只收不改接口/字段/错误码的项）：
  - [x] rc 段可修——判据双实现一致性夹具：已建 `fixtures/conformance/`（本体 + 变异用例 + 待判数据），Go `internal/mdm/conformance_test.go` 与 Rust `tests/conformance_cli.rs` 同跑；夹具拓出 `list` 属性带 `values`/`pattern` 不应通过的缺口，provider 已补拒 `list+pattern`（`list+values` 原已拒）。
  - [ ] 超出 rc，排下一版（改字段/路由/模型或需拍板）：
    - [ ] 本体无版本历史/回滚/审计，`PUT` 整份覆盖后写赢、无 ETag/If-Match；技能只能教先 `ontology get` 备份。
    - [ ] 本体变更后旧数据不重算、索引/映射不自动重建，无影响面预览；`id_prefix` 只影响新锚点；技能警示「换识别字段前先想好旧数据归属、旧黄金记录不自动重算」。
    - [ ] 类型系统窄：只 `string` / `enum` / `list`，无 `number` / `boolean` / `date` / `datetime` / 对象 / 嵌套 / typed list；`list` 仅非空字符串数组；金额只能整数分 + `string` + `pattern`（技能给了整数分绕法）。
    - [ ] 约束语言只认两类（`<属性> 不可为空`、`<enum>=<取值> 时 <属性> 必填`）；无范围、长度、数值比较、跨字段比较、互斥、正则（除属性 `pattern`）。
    - [ ] 识别与冲突单薄：`identity.by` 只能单个 `required+unique` 字段，无复合键/多字段判同；`on_conflict` 只 `quarantine`，无合并策略与冲突处置接口。
    - [ ] `source_sys` / `source_id` 仅 `[A-Za-z0-9_-]+`，中文、空格、`·` 整条拒；技能教用 `<kind>-<value>` 的 ASCII 形状。放宽牵动 mapping / quarantine 对象键与路由，不能 rc 段改。
    - [ ] 提交校验一次只回第一条违规（`Submit` / `ValidateData` 单 `Violation`），CLI 本地能多报，用户按 message 改一轮撞下一条；错误体无逐条明细数组。
    - [ ] 无提交 dry-run / validate-only，`POST` 即落库或合并；无批量事务，CLI 逐条提交部分成功不可回滚。
    - [ ] 隔离区只有 `GET /quarantine` 与 `GET /quarantine/{name}` 读口，无 release / replay / 处置写口；技能只能写「按 message 修正后重提」。
    - [ ] `relations` 保留但不解析、不校验、不参与判定；无引用完整性或关系查询（技能写「不影响行为」）。
    - [ ] 黄金记录列举只有 `?limit=` 截断，无游标/分页；CLI 补读命令后大实体回读不全。
    - [ ] 本体 YAML 是手写行解析器，只认受限写法（简单标量、flow map、列表；不支持锚点、多行、嵌套），技能必须给样板并让 `ontology get` 当参照；换标准 YAML 解析或把子集写进规格明示。
- 与既有「下一版（超出 MVP）」重合项（并发条件写 ETag/CAS、查询能力、关系能力）收口时合并。

## 已完成（beta 段收尾：`0.1.0-beta.6`，自举多本体 + 按 slug 分片）

- [x] 本体文件新增顶层 `slug`（`[a-z][a-z0-9-]*`）与 `id_prefix`（`^MDM-[A-Z]{1,2}-$`）并纳入子集校验；`entity` 非空即可、不再硬编码；属性类型加 `list`（字符串数组、元素非空，YAML 不带 `values`）；约束改为两类通用语法（`<属性> 不可为空`、`<enum属性>=<取值> 时 <属性> 必填`），本体校验核对属性与枚举取值、记录校验执行规则，`list` 的「不可为空」＝数组非空。
- [x] 对象布局按 slug 分片：`ontology/{slug}.yaml`、`golden/{slug}/{index.json,{mdm_id}.json}`、`counter/{slug}_seq.txt`；`mdm_id` 用该份本体 `id_prefix` + 6 位序号（`^MDM-[A-Z]{1,2}-\d{6}$`）；配置改为前缀制（`ontology_prefix`、`golden_prefix`、`mapping_prefix`、`counter_prefix`、`inbox_prefix`、`quarantine_prefix`）。
- [x] 路由按 slug 分片：`GET /ontology` 列举（`slug`/`entity`/`object`）、`GET/PUT /ontology/{slug}`、`GET /golden/{slug}`（`?limit=`）、`GET /golden/{slug}/index`、`GET /golden/{slug}/{mdm_id}`、`POST /golden/{slug}`；`PUT` 校验请求体 slug 与路径一致；每次请求按 slug 重读本体不缓存；对象缺失 404 `not_found`。
- [x] 删除示例本体与对应示例数据，改为元云自己的三份本体夹具 `testdata/ontology/{category,ontology,golden}.yaml`（与 `src/cli/examples/ontology/` 逐字一致）；代码、测试、文档清除旧示例口径。
- [x] 测试：本体子集（合法三份夹具；slug/id_prefix/entity 空、约束语法错、枚举取值不在 values、指向不存在属性、list 值/元素非法）、记录校验与约束（含 list 不可为空）、按 slug 路由/404、`GET /ontology` 列举、`POST /golden/{slug}` 新建/合并/校验 400/冲突 422/鉴权、`mdm_id` 正则与多前缀；`gofmt -l .` 空、`go build`/`go vet`/`go test ./... -count=1` 全绿。
- [x] 文档与版本：`docs/dev-guide/provider.md`、`docs/api-references/provider.md`、README、ROADMAP、CHANGELOG 同步；`internal/version` = `0.1.0-beta.6`。

## 已做（`0.1.0-beta.5`：本体写入 `PUT /ontology`）

- [x] 新增 `PUT /ontology`（整份替换唯一本体对象，对象键取配置 `ontology_key`）：鉴权同 `POST /golden`（`Authorization: Bearer <token>` 回查身份云 `/userinfo`，失败一律 `identity.WriteHTTPError`，401/502 码表同前）；请求体为本体 YAML 原文，Content-Type 宽容接受 `text/yaml`/`application/yaml`/纯文本；上限 1 MiB，超过 413 `payload_too_large`。
- [x] 写入前复用 `internal/ontology` 同一套解析与校验（与启动、`process` 同一口径）：不合规、空请求体、非 YAML 回 400 `validation_failed`（`message` 写明哪条规则不过）且不覆盖已有本体；合规覆盖写并回 200 `{"object":"<ontology_key>"}`；写失败 500 `internal_error`。
- [x] 本体生效时机明确：服务端不缓存在进程内的本体——`GET /ontology`、`POST /golden` 每次请求从对象存储读取，`process` 每次运行重读；`PUT /ontology` 写成功后后续请求与下一次 `process` 立即使用新本体（README 与 api-references 写明，不含糊）。
- [x] CORS 放行方法增加 `PUT`；路由表与注释同步（写面 `POST /golden` 与 `PUT /ontology`）。
- [x] 测试（httptest + 假 store + 假身份云，无真实网络）：合规 PUT 200 且对象覆盖写、GET/POST 立即生效、Content-Type 宽容、各规则不合规/空体/非 YAML 400 不覆盖、无令牌/撤销/过期/无效 401 与上游故障 502 不覆盖、超 1 MiB 413、存储写失败 500；CORS 测试断言放行 `PUT`；既有测试全绿；`gofmt -l .` 空、`go build`/`go vet`/`go test ./... -count=1` 全绿。
- [x] 文档与版本：`docs/api-references/provider.md` ontology 章节改为读/写两条（方法、鉴权、请求响应示例、错误码、生效时机），总表/认证/错误码/一致性声明同步；`docs/dev-guide/provider.md` 第 4.2、8、10、11 节同步；README 路由表/环境变量表/CORS/验证命令同步；CHANGELOG 新增 `provider/v0.1.0-beta.5`、`internal/version` = `0.1.0-beta.5`。

## 已做（`0.1.0-beta.4`：REST 风格主数据读写口）

- [x] 六项读端点（公开、免鉴权）：`GET /ontology`（本体原文）、`GET /golden`（列举黄金记录，排除 `index.json`，可选 `?limit=`）、`GET /golden/{mdm_id}`（单条，格式非法 400、不存在 404）、`GET /golden/index`（倒排索引原文）、`GET /mapping/{source_sys}/{source_id}`（映射查询）、`GET /quarantine`（列表含 `.error.json` 的 `rule`/`reason`）与 `GET /quarantine/{name}`（单个隔离对象原文）。
- [x] 写面 `POST /golden`：`Authorization: Bearer` 回查身份云 `/userinfo` 判人（401 `authorization_required`/`token_revoked`/`token_expired`、502 `auth_upstream_unavailable`）；请求体同规格第 5.1 节；先按外壳与本体校验，不过 400 `validation_failed`（规则与原因、不落对象）；通过后复用 `process` 同一份 `internal/mdm` 逻辑同步完成，新建或合并 201 `{"mdm_id":"...","action":"created|merged"}`，冲突进隔离并写 `.error.json` 回 422 `quarantined`。
- [x] 资源名只用 `ontology` / `golden` / `mapping` / `quarantine` / `index`；对象键与前缀仍走 `internal/config`；store `file`/`oss` 两驱同形；读失败报错不伪装空。
- [x] 测试（httptest + 假 store + 假身份云，无真实网络）：读端点 200/404 与参数 400、`POST /golden` 新建/合并/幂等/校验 400/隔离 422/鉴权 401 与 502/故障 500；既有测试全绿；`gofmt -l .` 空、`go build`/`go vet`/`go test ./... -count=1` 全绿。
- [x] 文档与版本：`docs/api-references/provider.md` 改为 REST 端点表 + 逐资源示例 + 错误表 + 鉴权口径；`docs/dev-guide/provider.md` 第 8、9、11 节同步；README 路由表/CORS/验证命令同步；CHANGELOG 新增 `provider/v0.1.0-beta.4`、`internal/version` = `0.1.0-beta.4`。

## 已做（`0.1.0-beta.3`：下线写入端点 `POST /records`）

- [x] 下线 `beta.2` 的 `POST /records` 写入端点：删除 `internal/api/records.go` 与 `records_test.go` 及路由注册，CORS 回到只放行 `GET`/`HEAD`/`OPTIONS`，`cmd/server` 撤掉只为该端点注入的依赖。
- [x] `internal/mdm` 撤掉只为提交侧导出的 `ValidateInbox` 与 `Layout.InboxKey`（消费侧不变，`process` / `rebuild-index` 不受影响）。
- [x] 端点只剩只读：`GET /healthz`、`GET /version`、`GET /me`、`GET /categories`、`GET /categories/{name}`；数据面仍为对象存储文件级布局。
- [x] 文档同步：README、`docs/api-references/provider.md`、`docs/dev-guide/provider.md` 去掉写入端点与提交侧校验，口径回到对象存储文件级；CHANGELOG 新增 `provider/v0.1.0-beta.3`、`internal/version` = `0.1.0-beta.3`。

## 已下线/回退（`0.1.0-beta.2`：REST 创建端点 `POST /records`，已在 beta.3 下线）

- [已下线] `POST /records`（公开、免鉴权、走 CORS）：请求体为父登记原始对象（`source_sys` / `source_id` / `data`，与 inbox 对象同形）；按现有 `ontology` + `mdm` 口径先校验（必填、`[A-Za-z0-9_-]+` 格式、本体属性子集），不合规回 400 `validation_failed` 且 `message` 写明规则、不写 inbox。
- [已下线] 合规则写 `inbox/<source_sys>_<source_id>.json` 并回 201 `{"object":"inbox/<source_sys>_<source_id>.json"}`；同名重投覆盖同一对象（幂等、不积垃圾）；读本体失败或写 inbox 失败回 500 `internal_error`，不伪装成功；`file` / `oss` 两驱同形。
- [已下线] 不新增查询端点（list/get）：写入后仍由 `process` 子命令消费；`mdm.ValidateInbox` 提交侧口径已在 beta.3 撤掉，直接文件级 PUT 的 inbox 对象由消费侧校验兜底。
- [已下线] 测试与文档：`internal/api` 覆盖 201 落盘字段回读、三类校验 400 不写入、重投幂等、5xx 错误；README、`docs/api-references/provider.md`、`docs/dev-guide/provider.md` 同步；CHANGELOG 新增 `provider/v0.1.0-beta.2`、`internal/version` = `0.1.0-beta.2`。

## 已做（`0.1.0-beta.1`：主数据 + 配套本体 MVP）

- [x] 本体文件解析与校验：本体对象固定子集（`identity.by` 必须指向 `required:true`+`unique:true` 字段、`on_conflict` 仅 `quarantine`、属性类型 `string`/`enum` 及 `required`/`unique`/`pattern`/`values`、`constraints` 规则）；`relations` 不解析不参与计算；本体无效时停止消费、不动 inbox 且报错说明哪条不合法；每次处理重读不缓存。
- [x] `internal/store` 多对象读写：`Load`/`Save` 之上加 `Get`/`Put`/`Delete`/`List(prefix)`，`file` / `oss` 两驱动同形（目录以 `/` 结尾 0 字节对象上报、不报遍历起点自身），读与列举失败一律 error、不伪装空。
- [x] `qtcloud-meta-provider process`：串行列举 `inbox/*.json` 按对象名排序逐个处理；解析与属性校验、幂等键 `source_sys+source_id`、识别字段、合并或新建、写 mapping / 黄金记录 / index / counter、删 inbox 原对象；异常进 `quarantine/` 且写 `.error.json`；单消费者串行、无 CAS/If-Match。
- [x] `qtcloud-meta-provider rebuild-index`：离线扫描 `golden/{slug}/*.json` 重建 `golden/{slug}/index.json`；`index.json` 损坏时 `process` 停止消费、不动 inbox。
- [x] 对象布局、字段与写序：`MDM-<前缀>-{6位序号}`、`sources[]`（sys/id/synced_at）与 UTC `updated_at`、非空覆盖/空值不覆盖/来源按 sys+id 去重追加、新建写序 counter → mapping 占位 → 黄金记录 → index → 删 inbox、mapping 占位后中断按 mapping.mdm_id 补建不新取号、counter 允许跳号。
- [x] 配置三段式新增 `ontology_key`、`golden_prefix`、`mapping_prefix`、`counter_key`、`inbox_prefix`、`quarantine_prefix`（环境变量 `QTCLOUD_META_*`），不引第二套前缀；默认不带子命令仍起 HTTP 服务，既有路由与 CORS 不变，HTTP 不新增同步业务端点。
- [x] 测试覆盖规格第 11 节验收：本体解析/无效报错、合规生成、同识别码合并、同源同 ID 幂等、必填/类型/枚举/pattern/白名单 quarantine + error.json、mapping 冲突隔离、占位补建不取号、relations 不影响、索引损坏停消费与 rebuild 重建、两驱动 List/Get/Put/Delete 同形；`gofmt -l .` 空、`go build`/`go vet`/`go test ./... -count=1` 全绿。
- [x] 文档与版本：README 路由/子命令/对象布局/环境变量/验证命令更新；CHANGELOG 新增 `provider/v0.1.0-beta.1`；`internal/version` = `0.1.0-beta.1`。

## 下一版（超出 MVP）

- 查询能力：黄金记录同步至 ES / 数仓，提供检索与复杂查询 API（或只读工作台读面）。
- 并发条件写：ETag / If-Match / CAS、多消费者锁、分布式锁；在线索引重建。
- 多实体域：已成事实——本体按实体拆分（`ontology/{slug}.yaml`）、对象键与路由按 slug 分片，加实体只加一份本体，不动代码；产品、供应商等下一个实体域照这个形状扩。
- 写面扩展：范畴、范式、主数据的管理接口与冲突口径（待定）——黄金记录与本体已各有写口（`POST /golden/{slug}`、`PUT /ontology/{slug}`，均要 Bearer），其余对象的写入仍走对象存储文件级。
- 模糊匹配：补充相似度算法处理无唯一码场景。
- 实时同步：接入消息队列实现源系统变更实时入链。
- 关系能力：将 `relations` 升级为正式本体并接入推理能力。

### 不做的事

- 不改动既有 `src/cli`、`src/lite`、`src/studio` 的接口与数据格式来迁就服务端；由接口对齐它们的现有模型。
- 不新增身份体系、不发令牌、不自建用户表：身份判定一律回查身份云（`identity.Client.UserInfo`）。
- 不部署关系型 / NoSQL / 图数据库，不引入推理机、消息队列；不为未来能力预埋空端点或占位路由。
- 不引入第二套配置前缀、不清空 oss 凭证校验、不静默降级存储驱动。
- MVP 处理侧保持串行、无 CAS/If-Match；服务端不提供检索/复杂查询、处理触发、在线索引重建、隔离重放 HTTP API；写面为 `POST /golden` 与 `PUT /ontology`（均需 Bearer）。
