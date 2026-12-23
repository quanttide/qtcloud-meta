# qtcloud-meta-provider

量潮元云的数据面服务端：Go 单二进制 + FC 3.0 容器部署。本版是服务骨架与身份回查（`/healthz`、`/version`、`/me`），元云的读面（范畴与范式）与写面留到下一版，见 [ROADMAP.md](ROADMAP.md)。Go 模块 `github.com/quanttide/qtcloud-meta-provider`，二进制 `qtcloud-meta-provider`。

## 资源与路由

路径直挂根路径，不带 `/api/v1` 前缀。

| 方法 | 路径 | 用途 | 成功状态码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查（公开、不校验身份），响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}` | 200 |
| GET | `/me` | 当前登录人账号信息（`Authorization: Bearer <token>` 原样透传身份云 `/userinfo`） | 200 |

错误统一形状：`{"error":{"code","message"}}`，401 带 `WWW-Authenticate` 挑战头；错误码按 `quanttide-auth-toolkit` 的 `identity` 码表（`authorization_required`、`token_revoked`、`token_expired`、`auth_upstream_unavailable`），不另造。

## 目录结构

```
src/provider/
├── Dockerfile                    # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── .gitignore
├── go.mod / go.sum
├── cmd/server/main.go            # 装配：配置 → 日志 → 存储 → 身份客户端 → HTTP 服务 → 10 秒优雅关闭
└── internal/
    ├── api/                      # 路由（三条）、/me 身份转发、统一响应
    ├── config/                   # 三段式配置与校验、AuthBase 派生
    ├── store/                    # 持久化：file / oss 两个驱动
    └── version/                  # 版本号（与 CHANGELOG、tag 一致）
```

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
go test ./... -count=1   # 单测：api / config / store 三包

# 起服务后打接口
QTCLOUD_META_ADDR=:8099 QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/qtmeta-data go run ./cmd/server &
curl -s localhost:8099/healthz
curl -s localhost:8099/version
curl -s -i localhost:8099/me                                    # 401 authorization_required + WWW-Authenticate
curl -s -H 'Authorization: Bearer <token>' localhost:8099/me   # 200 账号信息
```

容器体检：

```bash
docker build -t qtcloud-meta-provider src/provider
docker run --rm -p 8080:8080 qtcloud-meta-provider
```

## 许可

随仓库 [Apache 2.0](../../../../LICENSE)。
