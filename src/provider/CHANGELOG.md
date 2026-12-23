# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

条目标题带 `provider/` 前缀，与 tag `provider/v*`、`internal/version` 三者一致。

---

## [Unreleased]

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
