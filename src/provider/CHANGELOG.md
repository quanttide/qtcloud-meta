# CHANGELOG

所有显著变更都将记录在此文件中。

格式基于 [Keep a Changelog](https://keepachangelog.com/zh-CN/1.0.0/)。

条目标题带 `provider/` 前缀，与 tag `provider/v*`、`internal/version` 三者一致。

---

## [Unreleased]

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
