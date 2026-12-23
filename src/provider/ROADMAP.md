# ROADMAP — qtcloud-meta provider

当前版本 `0.1.0-alpha.2` 已交付服务骨架、身份回查（`/healthz`、`/version`、`/me`）与标准范畴只读端点（`/categories`、`/categories/{name}`，数据来自 `categories.json`）。

## 已做（`0.1.0-alpha.2`）

- [x] `GET /categories`：原样返回标准范畴对象；对象不存在回 404 `not_found`。
- [x] `GET /categories/{name}`：单条范畴（格内 / 不占格），`name` 大小写不敏感，查不到 404 `not_found`。
- [x] 第二个对象键 `CategoriesKey`（`QTCLOUD_META_CATEGORIES_KEY`，默认 `categories.json`），与主数据共用同一驱动与路径。
- [x] 启动时 `Load` 一次并缓存；`Load` 报错拒绝启动，`found=false` 允许启动；请求时不回源对象存储。

## 下一版：主数据 + 配套本体 MVP（按 `docs/dev-guide/provider.md` 草案）

以纯对象存储为唯一持久化基座，实现单一主数据域（客户）的 MDM + 本体整合最小闭环与配套本体读面，让 lite、studio 与外部调用方经接口读到同一份事实与语义。

- 主数据：黄金记录、源 ID 映射、倒排索引、计数器与 inbox / quarantine 流程，按草案目录结构落对象存储。
- 配套本体：本体文件（实体概念、识别规则、属性约束）的解析与校验，只解析草案规定的固定子集。
- 持久化接现有两驱动（`file` / `oss`），写序与幂等按草案；读失败不伪装成空。

### 待定

- 写面（新增 / 更新 / 删除范畴、范式、主数据）是否与下一版同版交付，待定；若同版，需定义 `ETag` / `If-Match` 条件更新与冲突口径。
- 同款边界：元云 provider 只管概念体系与主数据；条目分拣、检查报告等工具侧能力留在 cli，不在 provider 另立端点。

### 不做的事

- 不改动既有 `src/cli`、`src/lite`、`src/studio` 的接口与数据格式来迁就服务端；由接口对齐它们的现有模型。
- 不新增身份体系、不发令牌、不自建用户表：身份判定一律回查身份云（`identity.Client.UserInfo`）。
- 不部署关系型 / NoSQL / 图数据库，不引入推理机、消息队列；不为未来能力预埋空端点或占位路由。
- 不引入第二套配置前缀、不清空 oss 凭证校验、不静默降级存储驱动。

### 验收判据

- 接口全部直挂根路径，按「方法 + 路径」注册，错误形状统一 `{"error":{"code","message"}}`。
- 新增接口有 httptest 桩测试（假身份云 + 假 OSS），覆盖成功与读失败、未认证路径；`go build ./...`、`go vet ./...`、`go test ./... -count=1` 全绿，`gofmt -l .` 为空。
- 本地以 file 驱动起服务后，curl 能读到主数据与配套本体的真实数据；oss 驱动缺凭证仍拒绝启动。
- CHANGELOG 新增对应 `provider/v*` 条目，`internal/version/version.go` 与 tag 三者一致；README 的资源与路由表同步更新。
