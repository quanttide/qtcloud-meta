# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

条目标题带 `provider/` 前缀，与 tag `provider/v*`、`internal/version` 三者一致。

---

## [Unreleased]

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
