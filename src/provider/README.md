# qtcloud-meta-provider

量潮元云的数据面服务端：Go 单二进制 + FC 3.0 容器部署。本版交付服务骨架与身份回查（`/healthz`、`/version`、`/me`）以及标准范畴只读端点（`/categories`、`/categories/{name}`，数据来自桶内 `categories.json`）；主数据与本体 MVP 留到下一版，见 [ROADMAP.md](ROADMAP.md)。Go 模块 `github.com/quanttide/qtcloud-meta-provider`，二进制 `qtcloud-meta-provider`。

## 资源与路由

路径直挂根路径，不带 `/api/v1` 前缀。

| 方法 | 路径 | 用途 | 成功状态码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查（公开、不校验身份），响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}` | 200 |
| GET | `/me` | 当前登录人账号信息（`Authorization: Bearer *** 原样透传身份云 `/userinfo`） | 200 |
| GET | `/categories` | 标准范畴全集（公开、不校验身份），响应体即 `categories.json` 对象内容原样；对象不存在回 404 `not_found` | 200 |
| GET | `/categories/{name}` | 单条范畴（公开、不校验身份），`name` 大小写不敏感；格内返回 `name/label/grid/gridTitle/row/col`，不占格返回 `name/label/ungridded/role`；查不到回 404 `not_found` | 200 |

错误统一形状：`{"error":{"code","message"}}`，401 带 `WWW-Authenticate` 挑战头；身份错误码按 `quanttide-auth-toolkit` 的 `identity` 码表（`authorization_required`、`token_revoked`、`token_expired`、`auth_upstream_unavailable`），不另造。范畴端点资源不存在用 `not_found`（404）。

范畴对象在启动时 `Load` 一次并缓存，请求时不再回源对象存储：`Load` 报错（鉴权、网络、桶不存在、本地读失败）拒绝启动；对象尚未上传（`found=false`）允许启动，此时两个范畴端点回 404 `not_found`。

## 目录结构

```
src/provider/
├── Dockerfile                    # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── .gitignore
├── go.mod / go.sum
├── cmd/server/main.go            # 装配：配置 → 日志 → 双对象存储 → 身份客户端 → HTTP 服务 → 10 秒优雅关闭
└── internal/
    ├── api/                      # 路由（五条）、/me 身份转发、范畴只读端点、统一响应
    ├── config/                   # 三段式配置与校验、AuthBase 派生
    ├── store/                    # 持久化：file / oss 两个驱动
    └── version/                  # 版本号（与 CHANGELOG、tag 一致）
```

`testdata/categories.json` 是标准范畴对象的本地副本，形状与 lite 的 TS 模型一致。

## 启动命令

本地（file 驱动，默认值即可）：

```bash
cd src/provider
go run ./cmd/server
```

容器（生产走 oss 驱动，环境变量注入）：

```bash
docker build -t qtcloud-meta-provider src/provider
docker run -p 8080:8080 \
  -e QTCLOUD_META_STORE_DRIVER=oss \
  -e QTCLOUD_META_STORE_PATH=<桶> \
  -e QTCLOUD_META_CATEGORIES_KEY=categories.json \
  -e QTCLOUD_OSS_ENDPOINT=<域名> \
  -e QTCLOUD_OSS_ACCESS_KEY_ID=<密钥ID> \
  -e QTCLOUD_OSS_ACCESS_KEY_SECRET=<密钥> \
  qtcloud-meta-provider
```

### 环境变量

配置三段式：默认值 → `CONFIG_PATH` 指向的 JSON → 环境变量逐项覆盖；任何一段不合法直接启动失败，不带病跑。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `CONFIG_PATH` | — | JSON 配置文件路径 |
| `QTCLOUD_META_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com` | API 网关基址；身份云由它派生成 `<base>/qtcloud-auth` |
| `QTCLOUD_META_STORE_DRIVER` | `file` | 存储驱动：`file` / `oss` |
| `QTCLOUD_META_STORE_PATH` | `data` | file：本地目录；oss：桶名 |
| `QTCLOUD_META_STORE_KEY` | `meta.json` | file：目录下的文件名；oss：对象键 |
| `QTCLOUD_META_CATEGORIES_KEY` | `categories.json` | 标准范畴对象键（与主数据共用同一驱动与路径） |
| `QTCLOUD_META_LOG_LEVEL` | `info` | 日志级别：`debug` / `info` / `warn` / `error` |
| `QTCLOUD_META_LOG_FORMAT` | `text` | 日志格式：`text` / `json` |
| `QTCLOUD_OSS_ENDPOINT` | `oss-cn-hangzhou.aliyuncs.com` | OSS 接入点（组织统一前缀） |
| `QTCLOUD_OSS_ACCESS_KEY_ID` | — | OSS 密钥 ID（oss 驱动必填） |
| `QTCLOUD_OSS_ACCESS_KEY_SECRET` | — | OSS 密钥（oss 驱动必填） |

密钥只经环境变量注入，不写进仓库、不进镜像层。oss 驱动缺桶名或凭证时 `store.New` 直接报错，进程拒绝启动，不静默降级到 file。

## 验证命令

```bash
cd src/provider
gofmt -l .         # 必须为空
go build ./...     # 编译
go vet ./...       # 静态检查
go test ./... -count=1   # 单测：api / config / store / cmd-server

# 起服务后打接口
QTCLOUD_META_ADDR=:8099 QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=testdata QTCLOUD_META_CATEGORIES_KEY=categories.json go run ./cmd/server &
curl -s localhost:8099/healthz
curl -s localhost:8099/version
curl -s localhost:8099/categories
curl -s localhost:8099/categories/Journal
curl -s -i localhost:8099/me                                    # 401 authorization_required + WWW-Authenticate
curl -s -H 'Authorization: Bearer ***' localhost:8099/me   # 200 账号信息
```

容器体检：

```bash
docker build -t qtcloud-meta-provider src/provider
docker run --rm -p 8080:8080 qtcloud-meta-provider
```

## 许可

随仓库 [Apache 2.0](../../../../LICENSE)。
