# qtcloud-meta-provider

量潮元云的数据面服务端：Go 单二进制 + FC 3.0 容器部署。当前版本 `0.1.0-beta.5` 交付：

- HTTP 服务骨架与身份回查（`/healthz`、`/version`、`/me`）；
- 标准范畴只读端点（`/categories`、`/categories/{name}`，数据来自桶内 `categories.json`）；
- 主数据 + 配套本体 MVP 的对象存储布局（`ontology/`、`golden/customer/`、`mapping/`、`counter/`、`inbox/`、`quarantine/`）、固定子集本体解析校验、inbox 串行消费与离线索引重建，经子命令 `process` / `rebuild-index` 触发；
- REST 风格主数据读写口：数据面仍是桶里那些对象，REST 是它们之上的读写口——读面公开（`GET /ontology`、`GET /golden`、`GET /golden/{mdm_id}`、`GET /golden/index`、`GET /mapping/{source_sys}/{source_id}`、`GET /quarantine`、`GET /quarantine/{name}`）；写面有 `POST /golden` 与 `PUT /ontology`，都要 `Authorization: Bearer <token>` 回查身份云判人（`POST /golden` 校验不过 400 不落对象、冲突进隔离区回 422；`PUT /ontology` 写前按本体子集校验，不合规 400 不覆盖旧本体，合规 200 `{"object":"ontology/customer.yaml"}`）。

Go 模块 `github.com/quanttide/qtcloud-meta-provider`，二进制 `qtcloud-meta-provider`。规格与契约见 `docs/dev-guide/provider.md`、`docs/api-references/provider.md`；后续计划见 [ROADMAP.md](ROADMAP.md)。

## 子命令

| 子命令 | 用途 |
|---|---|
| （不带子命令） | 启动 HTTP 服务（下述路由） |
| `process` | 一次串行消费 `inbox/*.json`（由上游直接写对象投递）：本体校验 → 属性校验 → 幂等/识别 → 合并或新建 → 写 mapping / 黄金记录 / index / counter → 删 inbox；异常进 `quarantine/` 并写 `.error.json`；本体或 `index.json` 损坏时停止消费、不动 inbox |
| `rebuild-index` | 离线扫描 `golden/customer/*.json` 重建 `golden/customer/index.json`（索引损坏时手工运行） |

处理是单消费者串行、可重试、幂等；不使用数据库、消息队列或推理机，不做 CAS/If-Match。

## 资源与路由

路径直挂根路径，不带 `/api/v1` 前缀。资源名只用 `ontology` / `golden` / `mapping` / `quarantine` / `index`；数据面仍是对象存储里的那些对象，REST 是它们之上的读写口：读面公开、免鉴权；写面有 `POST /golden` 与 `PUT /ontology`，按身份云回查判人（`Authorization: Bearer <token>`）。`process` / `rebuild-index` 子命令保留。

| 方法 | 路径 | 用途 | 成功状态码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查（公开、不校验身份），响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}` | 200 |
| GET | `/me` | 当前登录人账号信息（`Authorization: Bearer *** 原样透传身份云 `/userinfo`） | 200 |
| GET | `/categories` | 标准范畴全集（公开、不校验身份），响应体即 `categories.json` 对象内容原样；对象不存在回 404 `not_found` | 200 |
| GET | `/categories/{name}` | 单条范畴（公开、不校验身份），`name` 大小写不敏感；格内返回 `name/label/grid/gridTitle/row/col`，不占格返回 `name/label/ungridded/role`；查不到回 404 `not_found` | 200 |
| GET | `/ontology` | 本体文件原文（`text/yaml`，公开）；不存在 404 `not_found` | 200 |
| PUT | `/ontology` | 整份替换本体对象（需 Bearer）；写前按本体子集校验，不合规 400 `validation_failed` 且不覆盖旧值；成功回 `{"object":"ontology/customer.yaml"}`；超 1 MiB 413 `payload_too_large` | 200 |
| GET | `/golden` | 列举黄金记录（排除 `index.json`），可选 `?limit=`（正整数）截断，返回 JSON 数组；无记录回 `[]` | 200 |
| GET | `/golden/{mdm_id}` | 单条黄金记录原文（公开）；`mdm_id` 格式 `MDM-C-{6位序号}`，格式非法 400 `invalid_argument`，不存在 404 `not_found` | 200 |
| GET | `/golden/index` | 倒排索引原文（公开）；不存在 404 `not_found` | 200 |
| GET | `/mapping/{source_sys}/{source_id}` | 映射查询（公开，源 ID 反查 MDM_ID）；路径段仅 `[A-Za-z0-9_-]+`，不存在 404 `not_found` | 200 |
| GET | `/quarantine` | 隔离区列表（公开），每行含 `name` 与对应 `.error.json` 的 `rule`/`reason` 等；无对象回 `[]` | 200 |
| GET | `/quarantine/{name}` | 单个隔离对象原文（公开，数据对象或 `.error.json` 均可）；不存在 404 `not_found` | 200 |
| POST | `/golden` | 同步写入一条待判数据（`Authorization: Bearer` 回查身份云判人）：外壳与本体校验不过 400 `validation_failed`（不落对象）；新建或合并 201 `{"mdm_id":"...","action":"created\|merged"}`；冲突进隔离 422 `quarantined` 并写 `.error.json` | 201 |

错误统一形状：`{"error":{"code","message"}}`，401 带 `WWW-Authenticate` 挑战头；身份错误码按 `quanttide-auth-toolkit` 的 `identity` 码表（`authorization_required`、`token_revoked`、`token_expired`、`auth_upstream_unavailable`），不另造。资源不存在用 `not_found`（404），参数非法用 `invalid_argument`（400），写面校验不过用 `validation_failed`（400），请求体超限用 `payload_too_large`（413），冲突进隔离用 `quarantined`（422），存储读写失败用 `internal_error`（500）。读失败一律报错不伪装空。CORS 中间件包住全部路由（任意来源跨域读、写，放行 `GET`/`HEAD`/`POST`/`PUT`/`OPTIONS`，`OPTIONS` 预检回 204）。

范畴对象在启动时 `Load` 一次并缓存，请求时不再回源对象存储：`Load` 报错（鉴权、网络、桶不存在、本地读失败）拒绝启动；对象尚未上传（`found=false`）允许启动，此时两个范畴端点回 404 `not_found`。

本体不缓存在进程内：`GET /ontology` 与 `POST /golden` 每次请求直接从对象存储读取本体，`process` 每次运行重读；`PUT /ontology` 写成功后后续请求与下次 `process` 立即使用新本体，无需重启服务。

## 对象布局（主数据 + 本体）

```text
{bucket} 或 file 驱动的本地目录
├── ontology/
│   └── customer.yaml                 # PUT /ontology 写入（需 Bearer，写前同口径校验）；读/处理每次重读
├── golden/
│   └── customer/
│       ├── index.json                # 识别字段值 → MDM_ID
│       └── {mdm_id}.json             # 黄金记录（MDM-C-{6位序号}）
├── mapping/
│   └── {source_sys}/{source_id}.json # 源 ID → MDM_ID
├── counter/
│   └── customer_seq.txt              # 纯文本整数，允许跳号
├── inbox/
│   └── *.json                        # 上游直写投递；处理成功后删除
└── quarantine/
    ├── {原名}_{UTC时间戳}.json
    └── {原名}_{UTC时间戳}.error.json
```

本体固定子集：`entity` 必须为「客户」；`identity.by` 必须指向 `required:true` + `unique:true` 字段；`identity.on_conflict` 仅 `quarantine`；属性 `type` 仅 `string` / `enum`，支持 `required` / `unique` / `pattern` / `values`；`constraints` 仅两条白名单（`cust_type=企业 时 credit_code 必填`、`name 不可为空`）；`relations` 保留但不解析、不参与计算。

规则要点：合并为「非空新值覆盖旧值、空值不覆盖、`sources[]` 按 `sys+id` 去重追加（已存在更新 `synced_at`）、`updated_at` 取当前 UTC」；新建写序为 counter 取号 → mapping 占位 → 黄金记录 → index → 删 inbox；mapping 占位后中断重试按 mapping 中的 `mdm_id` 补建、不新取号。读与列举失败一律报错，不伪装成空；`index.json` 损坏时停止消费，人工运行 `rebuild-index`。

## 目录结构

```
src/provider/
├── Dockerfile                    # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── .gitignore
├── go.mod / go.sum
├── cmd/server/main.go            # 子命令分发（process / rebuild-index / HTTP 服务）与装配
└── internal/
    ├── api/                      # 路由、/me 身份转发、范畴只读端点、主数据 REST 读写口、统一响应
    ├── config/                   # 三段式配置与校验、AuthBase 派生、主数据对象键与前缀
    ├── store/                    # 持久化：file / oss 两驱动（Load/Save + Get/Put/Delete/List）
    ├── ontology/                 # 本体固定子集解析、校验与数据校验
    ├── mdm/                      # 串行消费处理函数、隔离、离线重建索引
    └── version/                  # 版本号（与 CHANGELOG、tag 一致）
```

`testdata/categories.json` 是标准范畴对象的本地副本，形状与 lite 的 TS 模型一致。

## 启动与处理命令

本地 HTTP 服务（file 驱动，默认值即可）：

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

处理 inbox 与离线重建索引（以 file 驱动临时目录为例）：

```bash
cd src/provider
mkdir -p /tmp/meta-data/{ontology,inbox}
cat > /tmp/meta-data/ontology/customer.yaml <<'YAML'
entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}$"}
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
YAML
# 把一份或多份 inbox/*.json 放进 /tmp/meta-data/inbox/
QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/meta-data go run ./cmd/server process
QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/meta-data go run ./cmd/server rebuild-index
```

### 环境变量

配置三段式：默认值 → `CONFIG_PATH` 指向的 JSON → 环境变量逐项覆盖；任何一段不合法直接启动失败，不带病跑。环境变量前缀统一 `QTCLOUD_META_`（OSS 凭证沿用组织统一前缀 `QTCLOUD_OSS_`）。

| 变量 | 默认值 | 说明 |
|---|---|---|
| `CONFIG_PATH` | — | JSON 配置文件路径 |
| `QTCLOUD_META_ADDR` | `:8080` | 监听地址 |
| `QTCLOUD_META_API_BASE_URL` | `https://api.quanttide.com` | API 网关基址；身份云由它派生成 `<base>/qtcloud-auth` |
| `QTCLOUD_META_STORE_DRIVER` | `file` | 存储驱动：`file` / `oss` |
| `QTCLOUD_META_STORE_PATH` | `data` | file：本地目录；oss：桶名 |
| `QTCLOUD_META_STORE_KEY` | `meta.json` | file：目录下的文件名；oss：对象键 |
| `QTCLOUD_META_CATEGORIES_KEY` | `categories.json` | 标准范畴对象键（与主数据共用同一驱动与路径） |
| `QTCLOUD_META_ONTOLOGY_KEY` | `ontology/customer.yaml` | 本体对象键（`GET`/`PUT /ontology` 与处理共用） |
| `QTCLOUD_META_GOLDEN_PREFIX` | `golden/customer/` | 黄金记录与前缀目录（含 `index.json`） |
| `QTCLOUD_META_MAPPING_PREFIX` | `mapping/` | 映射前缀（`{prefix}{source_sys}/{source_id}.json`） |
| `QTCLOUD_META_COUNTER_KEY` | `counter/customer_seq.txt` | MDM_ID 序号计数器键 |
| `QTCLOUD_META_INBOX_PREFIX` | `inbox/` | 待消费原始数据前缀 |
| `QTCLOUD_META_QUARANTINE_PREFIX` | `quarantine/` | 隔离区前缀 |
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
go test ./... -count=1   # 单测：api / config / store / ontology / mdm / cmd-server

# 起服务后打接口
QTCLOUD_META_ADDR=:8099 QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=testdata QTCLOUD_META_CATEGORIES_KEY=categories.json go run ./cmd/server &
curl -s localhost:8099/healthz
curl -s localhost:8099/version
curl -s localhost:8099/categories
curl -s localhost:8099/categories/Journal
curl -s -i localhost:8099/me                                    # 401 authorization_required + WWW-Authenticate
curl -s -H 'Authorization: Bearer ***' localhost:8099/me   # 200 账号信息
curl -s localhost:8099/ontology
curl -s localhost:8099/golden
curl -s localhost:8099/golden/index
curl -s localhost:8099/quarantine
curl -s -i localhost:8099/mapping/crm/C100
curl -s -i -X POST localhost:8099/golden -d '{}'           # 401 authorization_required + WWW-Authenticate
curl -s -i -X PUT localhost:8099/ontology -H 'Content-Type: text/yaml' -d '{}' # 401 authorization_required + WWW-Authenticate
```

容器体检：

```bash
docker build -t qtcloud-meta-provider src/provider
docker run --rm -p 8080:8080 qtcloud-meta-provider
```

## 许可

随仓库 [Apache 2.0](../../../../LICENSE)。
