# qtcloud-meta-provider

量潮元云的数据面服务端：Go 单二进制 + FC 3.0 容器部署。当前版本 `0.1.1-beta.1`（领域隔离）：

- HTTP 服务骨架与身份回查（`/healthz`、`/version`、`/me`）；
- 标准范畴只读端点（`/categories`、`/categories/{name}`，数据来自桶内 `categories.json`；元云元数据，不属任何域）；
- 领域（domain）隔离的多本体主数据 + 配套本体 MVP：本体顶层必填 `domain`（`[a-z][a-z0-9-]*`），`domain` + `slug` 唯一定位一份本体，`slug` 退成域内唯一；对象键按 `{domain}/{ontology,golden,mapping,counter,quarantine}/…` 布局（`inbox/` 与 `categories.json` 留根下）；本体固定子集解析校验（`domain`、`slug`、`entity`、`id_prefix`、`identity`、`attributes`、通用 `constraints`，`list` 类型），inbox 串行消费与离线索引重建，经子命令 `process <domain> <slug>` / `rebuild-index <domain> <slug>` 触发；旧无域对象由 `migrate-domain` 一次性搬进域段；
- REST 风格主数据读写口：数据面仍是桶里那些对象，REST 是它们之上的读写口——读面公开（`GET /domains` 列域、`GET /domains/{domain}/ontology` 列举本体、`GET /domains/{domain}/ontology/{slug}`、`GET /domains/{domain}/golden/{slug}`、`GET /domains/{domain}/golden/{slug}/{mdm_id}`、`GET /domains/{domain}/golden/{slug}/index`、`GET /domains/{domain}/mapping/{source_sys}/{source_id}`、`GET /domains/{domain}/quarantine`、`GET /domains/{domain}/quarantine/{name}`）；写面有 `POST /domains/{domain}/golden/{slug}` 与 `PUT /domains/{domain}/ontology/{slug}`，都要 `Authorization: Bearer ***` 回查身份云判人（`POST` 校验不过 400 不落对象、冲突进隔离区回 422、域或本体不存在 404；`PUT` 写前按本体子集校验且请求体 `domain`、`slug` 与路径一致，不合规 400 不覆盖旧本体，合规 200 `{"object":"<domain>/ontology/<slug>.yaml"}`）。

Go 模块 `github.com/quanttide/qtcloud-meta-provider`，二进制 `qtcloud-meta-provider`。规格与契约见 `docs/dev-guide/provider.md`、`docs/api-references/provider.md`；后续计划见 [ROADMAP.md](ROADMAP.md)。

## 子命令

| 子命令 | 用途 |
|---|---|
| （不带子命令） | 启动 HTTP 服务（下述路由） |
| `process <domain> <slug>` | 一次串行消费 `inbox/*.json`（由上游直接写对象投递），按该 domain + slug 本体校验 → 幂等/识别 → 合并或新建 → 写该域 mapping / 黄金记录 / index / counter → 删 inbox；异常进该域 `quarantine/` 并写 `.error.json`；本体或 `index.json` 损坏时停止消费、不动 inbox |
| `rebuild-index <domain> <slug>` | 离线扫描 `{domain}/golden/{slug}/*.json` 重建 `{domain}/golden/{slug}/index.json`（索引损坏时手工运行） |
| `migrate-domain --domain <d> --slugs <slug,slug> [--sources <source_sys,source_sys>]` | 把根下旧位置（`ontology/{slug}.yaml`、`golden/{slug}/…`、`counter/{slug}_seq.txt`）与指定来源的 `mapping/{source_sys}/…`、`quarantine/…` 搬进 `{domain}/…`（先拷新键再删旧键，目标键已存在则跳过，幂等）；不注入 `domain` 字段；搬完对该域每个 slug 重建索引；日志输出搬运对象数 |

处理是单消费者串行、可重试、幂等；不使用数据库、消息队列或推理机，不做 CAS/If-Match。

## 资源与路由

路径直挂根路径，不带 `/api/v1` 前缀；数据面按领域隔离（`{domain}` 为 `[a-z][a-z0-9-]*`）、域内按实体 slug 分片（`{slug}` 为 `[a-z][a-z0-9-]*`）。资源名只用 `ontology` / `golden` / `mapping` / `quarantine` / `index`；数据面仍是对象存储里的那些对象，REST 是它们之上的读写口：读面公开、免鉴权；写面有 `POST /domains/{domain}/golden/{slug}` 与 `PUT /domains/{domain}/ontology/{slug}`，按身份云回查判人（`Authorization: Bearer <token>`）。旧的无域路径不再服务（硬切不保兼容）。

| 方法 | 路径 | 用途 | 成功状态码 |
|---|---|---|---|
| GET | `/healthz` | 存活检查（公开、不校验身份），响应体 `ok\n` | 200 |
| GET | `/version` | 版本号 `{"version":"..."}` | 200 |
| GET | `/me` | 当前登录人账号信息（`Authorization: Bearer ***` 原样透传身份云 `/userinfo`） | 200 |
| GET | `/categories` | 标准范畴全集（公开、不校验身份），响应体即 `categories.json` 对象内容原样；对象不存在回 404 `not_found` | 200 |
| GET | `/categories/{name}` | 单条范畴（公开、不校验身份），`name` 大小写不敏感；格内返回 `name/label/grid/gridTitle/row/col`，不占格返回 `name/label/ungridded/role`；查不到回 404 `not_found` | 200 |
| GET | `/domains` | 列已存在的域（公开），从 `{domain}/ontology/` 目录判定；每项 `{domain, ontologies:[slug…]}`；无域回 `[]`；列举失败 500 `internal_error` | 200 |
| GET | `/domains/{domain}/ontology` | 列举该域全部本体（公开）；每项 `{slug, entity, object}`，按 slug 排序；域不存在 404 `not_found`；本体对象无效回 500 `internal_error` | 200 |
| GET | `/domains/{domain}/ontology/{slug}` | 该份本体文件原文（`text/yaml`，公开）；domain/slug 非法 400 `invalid_argument`，域或本体不存在 404 `not_found` | 200 |
| PUT | `/domains/{domain}/ontology/{slug}` | 整份替换该域该 slug 的本体对象（需 Bearer）；写前按本体子集校验且请求体 `domain`、`slug` 必须等于路径，不合规 400 `validation_failed` 且不覆盖旧值；成功回 `{"object":"{domain}/ontology/{slug}.yaml"}`；超 1 MiB 413 `payload_too_large` | 200 |
| GET | `/domains/{domain}/golden/{slug}` | 列举该域该实体黄金记录（排除 `index.json`），可选 `?limit=`（正整数）截断，返回 JSON 数组；无记录回 `[]`；域或本体不存在 404 | 200 |
| GET | `/domains/{domain}/golden/{slug}/{mdm_id}` | 该实体单条黄金记录原文（公开）；`mdm_id` 格式 `^MDM-[A-Z]{1,2}-\d{6}$`，格式非法 400 `invalid_argument`，域、本体或记录不存在 404 `not_found` | 200 |
| GET | `/domains/{domain}/golden/{slug}/index` | 该实体倒排索引原文（公开）；域、本体或索引不存在 404 `not_found` | 200 |
| GET | `/domains/{domain}/mapping/{source_sys}/{source_id}` | 映射查询（公开，源 ID 反查 MDM_ID）；路径段仅 `[A-Za-z0-9_-]+`，域不存在或映射不存在 404 `not_found` | 200 |
| GET | `/domains/{domain}/quarantine` | 该域隔离区列表（公开），每行含 `name` 与对应 `.error.json` 的 `rule`/`reason` 等；无对象回 `[]`；域不存在 404 | 200 |
| GET | `/domains/{domain}/quarantine/{name}` | 单个隔离对象原文（公开，数据对象或 `.error.json` 均可）；域不存在或对象不存在 404 `not_found` | 200 |
| POST | `/domains/{domain}/golden/{slug}` | 按该实体本体同步写入一条待判数据（`Authorization: Bearer ***` 回查身份云判人）：外壳与本体校验不过 400 `validation_failed`（不落对象）；新建或合并 201 `{"mdm_id":"...","action":"created\|merged"}`；冲突进隔离 422 `quarantined` 并写 `.error.json`；域或本体不存在 404 `not_found` | 201 |

错误统一形状：`{"error":{"code","message"}}`，401 带 `WWW-Authenticate` 挑战头；身份错误码按 `quanttide-auth-toolkit` 的 `identity` 码表（`authorization_required`、`token_revoked`、`token_expired`、`auth_upstream_unavailable`），不另造。资源不存在用 `not_found`（404），参数非法（含 domain/slug 格式）用 `invalid_argument`（400），写面校验不过用 `validation_failed`（400），请求体超限用 `payload_too_large`（413），冲突进隔离用 `quarantined`（422），存储读写失败用 `internal_error`（500）。读失败一律报错不伪装空。CORS 中间件包住全部路由（任意来源跨域读、写，放行 `GET`/`HEAD`/`POST`/`PUT`/`OPTIONS`，`OPTIONS` 预检回 204）。

范畴对象在启动时 `Load` 一次并缓存，请求时不再回源对象存储：`Load` 报错（鉴权、网络、桶不存在、本地读失败）拒绝启动；对象尚未上传（`found=false`）允许启动，此时两个范畴端点回 404 `not_found`。

本体不缓存在进程内：数据面每次请求按 domain + slug 直接从对象存储读取本体，`process` 每次运行重读；`PUT` 写成功后后续请求与下次 `process` 立即使用新本体，无需重启服务。

## 对象布局（主数据 + 本体，域隔离、域内按 slug 分片）

```text
{bucket} 或 file 驱动的本地目录
├── categories.json                   # 范畴对象（元云元数据，不属任何域）
├── inbox/
│   └── *.json                        # 上游直写投递；处理成功后删除（根下，不属域）
├── {domain}/                         # 域段是对象键首段，配置前缀在其后（不写死域名）
│   ├── ontology/
│   │   └── {slug}.yaml               # 本体（meta 自举三份：category / ontology / golden；pay 先行）
│   │                                 # PUT /domains/{domain}/ontology/{slug} 写入；读/处理每次重读
│   ├── golden/
│   │   └── {slug}/
│   │       ├── index.json            # 识别字段值 → MDM_ID
│   │       └── {mdm_id}.json         # 黄金记录（id_prefix + 6 位序号，如 MDM-F-000001）
│   ├── mapping/
│   │   └── {source_sys}/{source_id}.json
│   ├── counter/
│   │   └── {slug}_seq.txt            # 纯文本整数，允许跳号
│   └── quarantine/
│       ├── {原名}_{UTC时间戳}.json
│       └── {原名}_{UTC时间戳}.error.json
```

本体固定子集：

- `domain` 必填，仅允许 `[a-z][a-z0-9-]*`；与 `slug` 一起唯一定位一份本体，也是对象键与路径首段；
- `slug` 必填，仅允许 `[a-z][a-z0-9-]*`（域内唯一，域内对象键与路径段）；
- `entity` 必填且只要求非空（不限定取值）；
- `id_prefix` 必填，匹配 `^MDM-[A-Z]{1,2}-$`（如 `MDM-F-`、`MDM-O-`、`MDM-G-`）；
- `identity.by` 必须指向 `required:true` + `unique:true` 字段，`identity.on_conflict` 仅 `quarantine`；
- 属性 `type` 支持 `string` / `enum` / `list`，支持 `required` / `unique` / `pattern` / `values`；`enum` 必须带 `values`，`list` 只写 `type` 不带 `values` / `pattern`（记录里必须是字符串数组、元素非空）；
- `constraints` 支持两类通用语法并解析为规则：`<属性> 不可为空` 与 `<enum属性>=<取值> 时 <属性> 必填`；本体校验核对属性存在、条件属性为 enum 且取值在 `values` 中、目标属性存在；记录校验逐条执行，`list` 值的「不可为空」＝数组非空；
- `relations` 保留但不解析、不参与计算。

规则要点：合并为「非空新值覆盖旧值、空值不覆盖、`sources[]` 按 `sys+id` 去重追加（已存在更新 `synced_at`）、`updated_at` 取当前 UTC」；新建写序为 counter 取号 → mapping 占位 → 黄金记录 → index → 删 inbox；mapping 占位后中断重试按 mapping 中的 `mdm_id` 补建、不新取号。读与列举失败一律报错，不伪装成空；`index.json` 损坏时停止消费，人工运行 `rebuild-index <domain> <slug>`。

## 目录结构

```
src/provider/
├── Dockerfile                    # 多阶段构建：golang:1.26-alpine → alpine:3.20
├── .gitignore
├── go.mod / go.sum
├── cmd/server/main.go            # 子命令分发（process / rebuild-index / migrate-domain / HTTP 服务）与装配
└── internal/
    ├── api/                      # 路由、/me 身份转发、范畴只读端点、域隔离的主数据 REST 读写口、统一响应
    ├── config/                   # 三段式配置与校验、AuthBase 派生、主数据对象前缀
    ├── store/                    # 持久化：file / oss 两驱动（Load/Save + Get/Put/Delete/List）
    ├── ontology/                 # 本体固定子集解析、校验与数据校验（含 domain 与通用约束、list）
    ├── mdm/                      # 串行消费处理函数、隔离、离线重建索引、域迁移
    └── version/                  # 版本号（与 CHANGELOG、tag 一致）
```

`testdata/categories.json` 是标准范畴对象的本地副本；`testdata/meta/ontology/{category,ontology,golden}.yaml` 是 meta 域三份本体夹具，`testdata/pay/ontology/{category,order}.yaml` 是 pay 域夹具（含与 meta 同名的 `category`，用于验证跨域隔离）。

## 启动与处理命令

本地 HTTP 服务（file 驱动，默认值即可；夹具目录自带 `meta`/`pay` 两域）：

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

处理 inbox 与离线重建索引（以 file 驱动临时目录为例，domain=meta、slug=category）：

```bash
cd src/provider
mkdir -p /tmp/meta-data/meta/ontology /tmp/meta-data/inbox
cat > /tmp/meta-data/meta/ontology/category.yaml <<'YAML'
domain: meta
slug: category
entity: 范畴
identity:
  by: name
  on_conflict: quarantine
id_prefix: MDM-F-
attributes:
  name:  {type: string, required: true, unique: true}
  label: {type: string, required: true}
  grid:  {type: enum, values: [statement, procedural, ungridded]}
  row:   {type: string}
  col:   {type: string}
  role:  {type: string}
constraints:
  - "grid=ungridded 时 role 必填"
  - "label 不可为空"
YAML
# 把一份或多份 inbox/*.json 放进 /tmp/meta-data/inbox/
QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/meta-data go run ./cmd/server process meta category
QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/meta-data go run ./cmd/server rebuild-index meta category
# 旧无域布局迁移（一次搬完并重建索引；幂等可重跑）：
QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=/tmp/meta-data go run ./cmd/server migrate-domain --domain meta --slugs category,ontology,golden --sources crm,erp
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
| `QTCLOUD_META_ONTOLOGY_PREFIX` | `ontology/` | 本体对象前缀，拼在域段之后（`{domain}/{prefix}{slug}.yaml`，`GET`/`PUT /domains/{domain}/ontology/{slug}` 与处理共用） |
| `QTCLOUD_META_GOLDEN_PREFIX` | `golden/` | 黄金记录前缀（`{domain}/{prefix}{slug}/`，含 `index.json`） |
| `QTCLOUD_META_MAPPING_PREFIX` | `mapping/` | 映射前缀（`{domain}/{prefix}{source_sys}/{source_id}.json`） |
| `QTCLOUD_META_COUNTER_PREFIX` | `counter/` | 计数器前缀（`{domain}/{prefix}{slug}_seq.txt`） |
| `QTCLOUD_META_INBOX_PREFIX` | `inbox/` | 待消费原始数据前缀（根下，不属域） |
| `QTCLOUD_META_QUARANTINE_PREFIX` | `quarantine/` | 隔离区前缀（`{domain}/{prefix}…`） |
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

# 起服务后打接口（file 驱动指向夹具目录，自带 meta/pay 两域）
QTCLOUD_META_ADDR=:8099 QTCLOUD_META_STORE_DRIVER=file QTCLOUD_META_STORE_PATH=testdata QTCLOUD_META_CATEGORIES_KEY=categories.json go run ./cmd/server &
curl -s localhost:8099/healthz
curl -s localhost:8099/version
curl -s localhost:8099/categories
curl -s localhost:8099/categories/Journal
curl -s -i localhost:8099/me                                    # 401 authorization_required + WWW-Authenticate
curl -s -H 'Authorization: Bearer ***' localhost:8099/me   # 200 账号信息
curl -s localhost:8099/domains                                  # [{"domain":"meta",...},{"domain":"pay",...}]
curl -s localhost:8099/domains/meta/ontology
curl -s localhost:8099/domains/meta/ontology/category
curl -s localhost:8099/domains/meta/golden/category             # 404 not_found（夹具尚无记录）
curl -s localhost:8099/domains/pay/ontology/category            # 200（同名 slug 不同域）
curl -s localhost:8099/domains/meta/quarantine
curl -s -i localhost:8099/domains/meta/mapping/crm/C100         # 404 not_found
curl -s -i localhost:8099/ontology                              # 404（旧路径不再服务）
curl -s -i -X POST localhost:8099/domains/meta/golden/category -d '{}'           # 401 authorization_required + WWW-Authenticate
curl -s -i -X PUT localhost:8099/domains/meta/ontology/category -H 'Content-Type: text/yaml' -d '{}' # 401 authorization_required + WWW-Authenticate
```

容器体检：

```bash
docker build -t qtcloud-meta-provider src/provider
docker run --rm -p 8080:8080 qtcloud-meta-provider
```

## 许可

随仓库 [Apache 2.0](../../../../LICENSE)。
