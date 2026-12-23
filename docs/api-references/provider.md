客户主数据 MDM 服务端 API 文档

项 内容
文档版本 v1.1
对应规格 《基于 OSS 的主数据与本体整合 MVP 规格书（精简实现版）》v1.1
API 类型 对象存储文件级 API + 一个应用层 REST 创建端点（POST /records），不新增同步查询 API
存储基座 OSS/S3 兼容
状态 已实现（`provider/v0.1.0-beta.2`）；处理入口是 provider 的 `process` / `rebuild-index` 子命令，不经网关

—

1. 范围与约束

本文档描述服务端对外暴露的接口：写入面除文件级对象存储接口外，新增一个 REST 创建端点 `POST /records`；读面仍为文件级 API；不引入数据库、消息队列或同步查询 API。

本期提供：

· 数据接入（REST）：`POST /records` 创建一条父登记记录，服务端按本体与 inbox 口径先校验，通过后写 `inbox/<source_sys>_<source_id>.json`；
· 数据接入（文件级）：直接向 inbox/ 写入 JSON 对象；
· 黄金记录读取：读取 golden/customer/{mdm_id}.json；
· 映射查询：读取 mapping/{source_sys}/{source_id}.json；
· 倒排索引读取：读取 golden/customer/index.json；
· 批量消费：列举并读取 golden/customer/ 下对象；
· 运维只读：读取 quarantine/ 下隔离对象与 error.json。

本期不提供：

· 独立同步校验 API（提交侧校验随 `POST /records` 提供，不单独立端点）；
· 同步查询/搜索 API；
· 在线索引重建 API；
· 处理触发 API；
· 变更历史/审计 API。

异步语义：`POST /records` 返回 201 表示已通过提交侧校验并写入 inbox 对象，不表示已并入黄金记录；文件级 PUT inbox/*.json 返回成功仅表示对象已落地，不表示业务校验通过。处理结果通过 golden/、mapping/、quarantine/ 中的对象判断。

—

2. 基础约定

2.1 Base URL

```text
https://{bucket}.{oss-endpoint}
```

示例：

```text
https://qtcloud-meta-provider.oss-cn-hangzhou.aliyuncs.com
```

本项目另有一个标准 API 网关根：`https://api.quanttide.com/qtcloud-meta`，已上线 `GET /healthz`、`GET /version`、`GET /me`（透传 `Authorization` 回查身份云）、`GET /categories`、`GET /categories/{name}`、`POST /records`（REST 创建端点，公开免鉴权）。本文其余文件级接口不经网关，直接读写对象存储；处理经 `process`、索引重建经 `rebuild-index`。

2.2 认证

文件级接口使用 OSS/S3 兼容认证方式：

· AccessKey + 签名；
· 或 STS 临时凭证。

网关上 `POST /records` 与 `/healthz`、`/version`、`/categories` 同口径：公开、不校验身份。服务端不新增应用层鉴权。上游写 inbox/ 需具备 PutObject 权限；下游读 golden/、mapping/ 需具备 GetObject/ListObjects 权限。

2.3 编码与时间

· 请求/响应体：application/json; charset=utf-8；
· 时间：ISO 8601 UTC，如 2026-12-24T10:00:00Z；
· 路径参数需 URL 编码；
· source_sys、source_id 仅允许 [A-Za-z0-9_-]+；
· mdm_id 格式：^MDM-C-\d{6}$；
· 文件名建议：[A-Za-z0-9._-]+\.json；`POST /records` 落 inbox 对象名固定为 `<source_sys>_<source_id>.json`。

2.4 幂等

· 同一 source_sys + source_id 重复投递：服务端按 mapping 判重，不产生重复黄金记录；
· 同一 source_sys + source_id 重复 `POST /records`：覆盖写同一个 `inbox/<source_sys>_<source_id>.json`，每次回 201，不增加 inbox 对象数；
· 同一 inbox 对象名重复 PUT 会覆盖未处理对象，上游应保证文件名唯一；
· 重复投递不得依赖 PUT 返回判断业务成功。

—

3. 接口总览

接口 方法 路径 说明
记录创建 POST /records（网关） 提交父登记原始对象；服务端先校验再写 inbox/<source_sys>_<source_id>.json
数据接入 PUT /inbox/{object_name} 投递原始数据，异步处理
黄金记录读取 GET /golden/customer/{mdm_id}.json 读取单条黄金记录
映射查询 GET /mapping/{source_sys}/{source_id}.json 源ID反查 MDM_ID
索引读取 GET /golden/customer/index.json 读取倒排索引
批量列举 GET /?list-type=2&prefix=golden/customer/ 列举黄金记录对象
隔离对象读取 GET /quarantine/{object_name} 运维只读
隔离错误读取 GET /quarantine/{object_name}.error.json 运维只读

—

4. 数据接入

4.1 PUT /inbox/{object_name}

投递一条原始客户数据，触发或等待服务端轮询处理。

请求头

```http
Content-Type: application/json
```

路径参数

参数 类型 必填 说明
object_name string 是 建议唯一，如 crm_C100_20261224T100000Z.json

请求体

```json
{
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“,
  ”synced_at“: ”2026-12-24T10:00:00Z“,
  ”data“: {
    ”credit_code“: ”91310000MA1KXXXX“,
    ”name“: ”某某科技有限公司“,
    ”cust_type“: ”企业“,
    ”phone“: ”13800000000“
  }
}
```

字段说明

字段 类型 必填 说明
source_sys string 是 源系统标识，[A-Za-z0-9_-]+
source_id string 是 源系统内ID，[A-Za-z0-9_-]+
synced_at string 否 源同步时间，UTC
data object 是 客户属性对象，按本体校验

成功响应

```http
200 OK
```

或 OSS 兼容实现返回 201 Created。响应体为空或由 OSS 返回。

失败响应

HTTP 错误码 场景
400 InvalidArgument 路径/请求格式非法
403 AccessDenied 无 PutObject 权限
404 NoSuchBucket Bucket 不存在

业务校验失败不会在此接口同步返回，而是异步进入 quarantine/。

处理结果判定

结果 判定
成功新增/合并 inbox 原对象被删除；golden/customer/{mdm_id}.json、mapping/... 存在或更新
校验失败/冲突 inbox 原对象被删除；quarantine/{原名}_{时间戳}.json 与 .error.json 存在
尚未处理 inbox 对象仍存在
处理中断 inbox 对象可能仍存在；重试幂等

—

4.2 `POST /records`（应用层 REST 创建端点，唯一的写入 REST 端点）

网关根 `https://api.quanttide.com/qtcloud-meta` 下，公开、不校验身份、走 CORS（允许 `POST`）。服务端用与消费侧相同的 ontology + mdm 口径先校验，通过后写入 `inbox/<source_sys>_<source_id>.json`；不提供同步查询端点，写入后仍由 `process` 子命令消费。

请求头

```http
Content-Type: application/json
```

请求体（父登记原始对象，字段与 inbox 对象同形）

```json
{
  "source_sys": "crm",
  "source_id": "C100",
  "synced_at": "2026-12-24T10:00:00Z",
  "data": {
    "credit_code": "91310000MA1KXXXX",
    "name": "某某科技有限公司",
    "cust_type": "企业",
    "phone": "13800000000"
  }
}
```

字段说明

字段 类型 必填 说明
source_sys string 是 源系统标识，[A-Za-z0-9_-]+
source_id string 是 源系统内ID，[A-Za-z0-9_-]+
synced_at string 否 源同步时间，UTC
data object 是 客户属性对象，按 ontology/customer.yaml 校验

服务端校验规则（与消费侧同口径）

· source_sys、source_id、data 必填；
· source_sys、source_id 仅允许 `[A-Za-z0-9_-]+`（对象名 `<source_sys>_<source_id>.json` 由这两个字段拼出）；
· data 按本体校验：属性必填 / 类型（string、enum）/ 枚举取值 / pattern / 两条白名单约束 / 识别字段必填。

成功响应

```http
201 Created
Content-Type: application/json; charset=utf-8
```

```json
{
  "object": "inbox/crm_C100.json"
}
```

同一 `source_sys` + `source_id` 重复提交覆盖写同一个 inbox 对象（幂等），每次回 201，不增加对象数。

失败响应

HTTP 错误码 场景
400 validation_failed 请求体非 JSON、必填字段缺失、source_sys/source_id 格式非法、data 属性校验失败（message 写明哪条规则不过，如 `required：name 不可为空`、`pattern：phone 不匹配正则 ...`）；校验失败不写 inbox
500 internal_error 读本体失败、本体文件缺失或无效、写 inbox 失败；不伪装成功

提交侧通过不等于已入链：201 仅表示对象已落地 inbox/，处理结果仍看 golden/、mapping/、quarantine/。

—

5. 黄金记录读取

5.1 GET /golden/customer/{mdm_id}.json

读取单条黄金记录。

路径参数

参数 类型 必填 说明
mdm_id string 是 如 MDM-C-000123

成功响应

```http
200 OK
Content-Type: application/json
```

```json
{
  ”mdm_id“: ”MDM-C-000123“,
  ”credit_code“: ”91310000MA1KXXXX“,
  ”name“: ”某某科技有限公司“,
  ”cust_type“: ”企业“,
  ”phone“: ”13800000000“,
  ”sources“: [
    {”sys“: ”crm“, ”id“: ”C100“, ”synced_at“: ”2026-12-24T10:00:00Z“}
  ],
  ”updated_at“: ”2026-12-24T10:00:00Z“
}
```

失败响应

HTTP 错误码 场景
404 NoSuchKey 黄金记录不存在
403 AccessDenied 无读取权限

—

6. 映射查询

6.1 GET /mapping/{source_sys}/{source_id}.json

源系统ID反查 MDM_ID。

路径参数

参数 类型 必填 说明
source_sys string 是 源系统标识
source_id string 是 源系统内ID

成功响应

```json
{
  ”mdm_id“: ”MDM-C-000123“,
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“
}
```

失败响应

HTTP 错误码 场景
404 NoSuchKey 映射不存在
403 AccessDenied 无读取权限

—

7. 倒排索引读取

7.1 GET /golden/customer/index.json

读取识别字段值到 MDM_ID 的倒排索引。

成功响应

```json
{
  ”91310000MA1KXXXX“: ”MDM-C-000123“,
  ”91310000MA1KYYYY“: ”MDM-C-000124“
}
```

说明

· 仅建议下游批量抽取使用；
· 索引损坏时服务端停止消费，由数据负责人运行离线重建脚本；
· 不提供在线重建 API。

—

8. 批量列举黄金记录

8.1 GET /?list-type=2&prefix=golden/customer/

使用 OSS/S3 ListObjectsV2 列举黄金记录对象，供数仓/ES 抽取。

查询参数

参数 类型 必填 说明
list-type string 是 固定 2
prefix string 是 固定 golden/customer/
continuation-token string 否 分页令牌
max-keys integer 否 每页数量，默认按 OSS 限制

响应

返回对象列表，包含 Key、Size、LastModified 等。下游按 Key 逐个 GET。

说明

· 不提供应用层分页查询 API；
· 批量消费直接读取对象存储；
· 建议过滤 index.json，只处理 {mdm_id}.json。

—

9. 隔离区只读接口

数据负责人可通过对象存储只读访问：

```text
GET /quarantine/{原名}_{UTC时间戳}.json
GET /quarantine/{原名}_{UTC时间戳}.error.json
```

error.json 示例：

```json
{
  ”source_object“: ”inbox/crm_C100_20261224T100000Z.json“,
  ”failed_at“: ”2026-12-24T10:00:00Z“,
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“,
  ”rule“: ”required“,
  ”reason“: ”name 不可为空“
}
```

本期不提供在线处理/重放隔离对象的 API；人工处理后按需重新投递 inbox/。

—

10. 通用错误码

文件级接口错误码：

HTTP 错误码 说明
400 InvalidArgument 参数或路径非法
403 AccessDenied 无权限
404 NoSuchKey 对象不存在
404 NoSuchBucket Bucket 不存在
409 BucketAlreadyExists 仅建桶场景
500 InternalError 对象存储内部错误
503 ServiceUnavailable 服务暂不可用，可重试

`POST /records` 错误码（统一形状 `{"error":{"code","message"}}`）：

HTTP 错误码 code 说明
400 validation_failed 请求体非 JSON、必填字段缺失、source_sys/source_id 格式非法、data 属性校验失败；message 写明规则；不写 inbox
500 internal_error 读本体失败、本体缺失或无效、写 inbox 失败

文件级 PUT /inbox 不返回业务校验错误，统一异步写入 quarantine/*.error.json；`POST /records` 提交侧校验失败会同步返回 400 validation_failed，消费侧仍会重新校验并隔离异常。

—

11. 完整示例

11.1 投递

```http
PUT /inbox/crm_C100_20261224T100000Z.json HTTP/1.1
Host: qtcloud-meta-provider.oss-cn-hangzhou.aliyuncs.com
Content-Type: application/json

{
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“,
  ”synced_at“: ”2026-12-24T10:00:00Z“,
  ”data“: {
    ”credit_code“: ”91310000MA1KXXXX“,
    ”name“: ”某某科技有限公司“,
    ”cust_type“: ”企业“,
    ”phone“: ”13800000000“
  }
}
```

11.2 查询映射

```http
GET /mapping/crm/C100.json HTTP/1.1
Host: qtcloud-meta-provider.oss-cn-hangzhou.aliyuncs.com
```

```json
{
  ”mdm_id“: ”MDM-C-000123“,
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“
}
```

11.3 查询黄金记录

```http
GET /golden/customer/MDM-C-000123.json HTTP/1.1
Host: qtcloud-meta-provider.oss-cn-hangzhou.aliyuncs.com
```

```json
{
  ”mdm_id“: ”MDM-C-000123“,
  ”credit_code“: ”91310000MA1KXXXX“,
  ”name“: ”某某科技有限公司“,
  ”cust_type“: ”企业“,
  ”phone“: ”13800000000“,
  ”sources“: [
    {”sys“: ”crm“, ”id“: ”C100“, ”synced_at“: ”2026-12-24T10:00:00Z“}
  ],
  ”updated_at“: ”2026-12-24T10:00:00Z“
}
```

11.4 通过 REST 创建端点投递

```http
POST /records HTTP/1.1
Host: api.quanttide.com
Content-Type: application/json

{
  "source_sys": "crm",
  "source_id": "C100",
  "synced_at": "2026-12-24T10:00:00Z",
  "data": {
    "credit_code": "91310000MA1KXXXX",
    "name": "某某科技有限公司",
    "cust_type": "企业",
    "phone": "13800000000"
  }
}
```

合规时响应：

```http
201 Created

{"object":"inbox/crm_C100.json"}
```

违规时响应（示例）：

```http
400 Bad Request

{"error":{"code":"validation_failed","message":"required：name 不可为空"}}
```

—

12. 与规格的一致性声明

· 写入面除文件级 PUT /inbox 外，新增唯一的应用层 REST 创建端点 `POST /records`（服务端先按本体与 inbox 口径校验再写 inbox 对象）；读面仍为文件级接口，不新增同步查询/搜索 API；
· 不提供独立同步校验 API；提交侧校验随 `POST /records` 提供，消费侧校验与隔离不变；
· 处理触发由 OSS 事件或定时轮询完成，不暴露触发 API；
· 索引重建为离线脚本，不提供在线 API；
· 隔离区处理为人工运维，不提供在线重放 API；
· 所有业务状态以对象存储中的 golden/、mapping/、quarantine/ 对象为准。

