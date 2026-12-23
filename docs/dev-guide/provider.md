基于 OSS 的主数据与本体整合 MVP 规格书（精简实现版）

项 内容
文档版本 v1.1（精简实现版）
状态 已实现（`provider/v0.1.0-beta.5`）——第 11 节验收项由测试与本地真实链路复核
适用范围 单一主数据域（客户）的 MDM + 本体整合最小实现
存储基座 对象存储（OSS/S3 兼容）
相对 v1.0 保留双闭环核心；后置 CAS/If-Match、通用约束引擎、关系解析、在线重建、查询 API

—

1. 概述

1.1 目标

以纯对象存储为唯一持久化基座，实现客户主数据的最小 MDM 闭环：

· 单一可信数据：黄金记录 + 倒排索引 + 源ID映射；
· 单一可信语义：一份 customer.yaml 同时承载实体概念、识别规则、属性约束；
· 无状态处理：处理函数无状态、可重试、幂等；
· 单消费者串行：MVP 通过串行消费规避并发写冲突。

1.2 非目标

明确不做：

· 不部署关系型/NoSQL/图数据库；
· 不引入 OWL 推理机、SPARQL、知识图谱；
· 不做模糊匹配、相似度算法；
· 不做实时流式同步、消息队列；
· 不做多实体域；
· 不做变更历史、审计日志、质量报表；
· 不做通用约束表达式引擎；
· 不做 relations 推理；
· 不做在线索引重建；
· 不做检索/复杂查询 API（只提供第 8 节的资源读写口）。

1.3 设计原则

· 文件即存储：黄金记录、本体、映射、索引全部为 OSS 对象；
· 本体驱动：识别与校验读取同一份本体文件；
· 克制实现：只解析固定客户本体子集；
· 串行优先：单消费者串行处理，暂不实现条件写并发控制；
· 幂等可重试：以 source_sys + source_id 和识别字段判重。

—

2. 术语

术语 定义
黄金记录 清洗合并后的唯一权威客户记录
MDM_ID 全局唯一主数据锚点，格式 MDM-C-{6位序号}
本体文件 ontology/customer.yaml，描述实体、识别规则、属性约束
倒排索引 golden/customer/index.json，识别字段值 → MDM_ID
inbox 待接入原始数据落地目录
quarantine 校验失败或冲突的隔离区
幂等键 source_sys + source_id
识别字段 本体 identity.by 指定字段，本期为 credit_code

—

3. 存储结构

```text
oss://{bucket}/
├── ontology/
│   └── customer.yaml
├── golden/
│   └── customer/
│       ├── index.json
│       └── {mdm_id}.json
├── mapping/
│   └── {source_sys}/
│       └── {source_id}.json
├── counter/
│   └── customer_seq.txt
├── inbox/
│   └── *.json
└── quarantine/
    ├── {原名}_{UTC时间戳}.json
    └── {原名}_{UTC时间戳}.error.json
```

3.1 目录职责

路径 职责 读写方
ontology/ 语义与规则唯一来源 人工维护；处理函数只读
golden/customer/ 黄金记录与索引 处理函数读写
mapping/ 源ID → MDM_ID 映射 处理函数读写
counter/ MDM_ID 自增序号 处理函数读写
inbox/ 原始数据投递区 上游直写（写前按第 5.1 节外壳与第 4 节本体校验）；处理函数消费后删除
quarantine/ 异常隔离 处理函数写；人工处理

—

4. 本体文件规范

文件：ontology/customer.yaml

```yaml
entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: ”^1[0-9]{10}$“}
relations:
  - 隶属于: 客户
constraints:
  - ”cust_type=企业 时 credit_code 必填“
  - ”name 不可为空“
```

4.1 解析范围

处理函数只解析以下内容：

· entity：本期必须为“客户”；
· identity.by：必须为 attributes 中 required: true 且 unique: true 的字段；
· identity.on_conflict：本期仅支持 quarantine；
· attributes.*：仅支持 type 为 string / enum，以及 required、unique、pattern、values；
· constraints：仅识别以下两条白名单：
  1. cust_type=企业 时 credit_code 必填
  2. name 不可为空

relations 保留在 YAML 中，但不解析、不参与计算。

4.2 本体有效性

出现以下情况视为本体无效，处理函数停止消费，不移动 inbox 对象：

· entity 非“客户”；
· identity.by 缺失，或不是 required: true + unique: true 字段；
· identity.on_conflict 非 quarantine；
· 出现非白名单 constraints；
· 属性类型不是 string / enum。

本体每次处理重新读取，不做缓存。

本体写入（`PUT /ontology`）沿用同一套解析与校验：不合规回 400 且不覆盖旧本体；写成功后后续请求与下次处理立即使用新本体（服务端不缓存本体，每次请求重读）。

—

5. 数据对象规范

5.1 inbox 原始对象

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

要求：

· source_sys、source_id、data 必填；
· source_sys、source_id 仅允许 [A-Za-z0-9_-]+；
· data 为属性对象，按本体校验。

对象名：由上游按文件级 PUT 自定（建议唯一）；同一 source_sys + source_id 重复投递按 mapping 判重，不产生重复黄金记录。

5.2 黄金记录 {mdm_id}.json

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

说明：

· mdm_id：全局唯一锚点；
· sources[]：按 sys + id 去重追加；已存在则更新 synced_at；
· updated_at：最近更新时间，UTC；
· 可选字段无值时可不写入。

5.3 倒排索引 index.json

```json
{
  ”91310000MA1KXXXX“: ”MDM-C-000123“,
  ”91310000MA1KYYYY“: ”MDM-C-000124“
}
```

· 键：识别字段值；
· 值：MDM_ID；
· 单消费者串行更新，不做版本条件写；
· 损坏时停止消费，人工运行重建脚本。

5.4 映射对象 mapping/{source_sys}/{source_id}.json

```json
{
  ”mdm_id“: ”MDM-C-000123“,
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“
}
```

5.5 计数器 counter/customer_seq.txt

· 纯文本整数；
· 单消费者串行下采用“读整数 → +1 → 写回”；
· 允许因中断产生跳号；
· 生成格式：MDM-C-{6位序号}，如 MDM-C-000123。

—

6. 处理流程

触发方式不限定，可采用 OSS 事件触发或定时轮询；处理侧必须保证单消费者串行。推荐定时列举 inbox/*.json，按对象名排序逐个处理。

```text
inbox 新对象
  │
  ① 解析 inbox JSON，校验 source_sys/source_id/data
  │      └─ 失败 → quarantine + error，删除 inbox
  │
  ② 载入 ontology/customer.yaml
  │      └─ 本体无效 → 停止消费，不移动对象
  │
  ③ 按本体校验 data：
  │     required / type / enum values / pattern / 两条白名单 constraints
  │      └─ 失败 → quarantine + error，删除 inbox
  │
  ④ 幂等与映射检查：读 mapping/{source_sys}/{source_id}.json
  │
  ├─ mapping 存在：
  │     ├─ 黄金记录存在：
  │     │     ├─ 识别字段一致 → 合并更新
  │     │     └─ 识别字段不一致 → quarantine 冲突
  │     └─ 黄金记录不存在：
  │           └─ 使用 mapping.mdm_id 补建黄金记录
  │
  └─ mapping 不存在：
        ├─ 取识别字段值，查 index.json
        ├─ 命中：读黄金记录 → 合并更新 → 写 mapping
        └─ 未命中：
              → counter 取号
              → 写 mapping 占位
              → 写黄金记录
              → 更新 index
  │
  ⑤ 删除 inbox 原对象
```

6.1 合并策略

· 识别字段命中即视为同一实体；
· 字段级覆盖：非空新值覆盖旧值，空值不覆盖；
· sources[] 按 sys + id 去重追加，已存在则更新 synced_at；
· updated_at 更新为当前 UTC；
· 无法判定或冲突 → quarantine。

6.2 新建记录写序

未命中时采用以下写序，保证中断后可重试修复：

1. counter 取号，生成 mdm_id；
2. 写 mapping/{source_sys}/{source_id}.json 占位；
3. 写 golden/customer/{mdm_id}.json；
4. 更新 index.json；
5. 删除 inbox 原对象。

若第 2 步后中断，重试时 mapping 已存在但黄金记录不存在，则按 mapping 中的 mdm_id 补建记录。

6.3 幂等规则

· 同一 source_sys + source_id 重复投递：mapping 命中，执行合并，不新增黄金记录；
· mapping 存在但识别字段与黄金记录不一致：隔离；
· mapping 存在且黄金记录不存在：补建，不新取号；
· 重复投递不得产生重复黄金记录。

—

7. 并发与一致性

MVP 采用单消费者串行消费 inbox，因此：

风险 处置
并发写同一记录/index 不做条件写；通过单消费者串行规避
index 与记录不同步 写序：mapping 占位 → 黄金记录 → index；index 损坏时停止消费，人工重建
计数器并发 不做 CAS；单消费者读改写，允许跳号
处理中断重试 通过 mapping 占位 + 识别字段判重实现幂等
重复投递 mapping 判重，不产生重复黄金记录

明确后置：If-Match、CAS、分布式锁、多消费者并发。

—

## 8. 接口约定

服务端按 REST 风格提供主数据与本体对象的读写口；**数据面仍是第 3 节的对象存储对象，REST 是它们之上的读写口**。资源名只用 `ontology`（本体）、`golden`（黄金记录）、`mapping`（映射）、`quarantine`（隔离区）、`index`（倒排索引），不新增数据库、消息队列或检索/复杂查询 API：

| 方法 | 路径 | 用途 | 成功码 |
|---|---|---|---|
| GET | `/ontology` | 本体文件原文 | 200 |
| PUT | `/ontology` | 整份替换本体对象（需 Bearer，写前按本体子集校验） | 200 |
| GET | `/golden` | 列举黄金记录（排除 `index.json`），可选 `?limit=` | 200 |
| GET | `/golden/{mdm_id}` | 单条黄金记录 | 200 |
| GET | `/golden/index` | 倒排索引原文 | 200 |
| GET | `/mapping/{source_sys}/{source_id}` | 映射查询（源 ID 反查 MDM_ID） | 200 |
| GET | `/quarantine` | 隔离区列表（含 `.error.json` 的 `rule`/`reason`） | 200 |
| GET | `/quarantine/{name}` | 单个隔离对象原文 | 200 |
| POST | `/golden` | 同步写入一条待判数据（需 Bearer） | 201 |

- 读面全部公开、免鉴权；对象不存在回 404 `not_found`，存储读写失败回 500 `internal_error`，不伪装成空；错误统一形状 `{"error":{"code","message"}}`。
- 写面 `POST /golden` 要 `Authorization: Bearer`，服务端回查身份云 `/userinfo` 判人，失败按身份云码表（401 `authorization_required`/`token_revoked`/`token_expired`，上游故障 502 `auth_upstream_unavailable`）。请求体同第 5.1 节外壳（`source_sys`/`source_id`/`synced_at`/`data`）：先按第 4 节本体与外壳校验，不过回 400 `validation_failed`（`message` 写规则与原因、不落对象）；通过后复用 `process` 同一份 `internal/mdm` 逻辑同步完成识别 → 新建或合并 → 写 `mapping`/黄金记录/`index`/`counter`，新建或合并回 201 `{"mdm_id":"...","action":"created|merged"}`；冲突等无法判定进 `quarantine/` 并写 `.error.json`，回 422 `quarantined`。
- 写面 `PUT /ontology` 同样要 `Authorization: Bearer <token>` 回查身份云判人，失败按身份云码表 401/502；请求体为本体 YAML 原文（宽容接受 `text/yaml` / `application/yaml` / 纯文本，上限 1 MiB）：写入前按第 4 节本体子集校验，不合规回 400 `validation_failed`（`message` 写明哪条规则不过）且不覆盖已有本体；合规覆盖写 `ontology/customer.yaml` 并回 200 `{"object":"ontology/customer.yaml"}`（对象键取配置 `ontology_key`）；写失败 500 `internal_error`，超限 413 `payload_too_large`。本体不缓存在进程内，PUT 成功后后续 `GET /ontology`、`POST /golden` 与下次 `process` 立即使用新本体。
- 对象键与前缀仍由 `internal/config` 三段式配置派生；`file` 与 `oss` 两驱动同形；`process`（消费 inbox/）与 `rebuild-index`（离线重建索引）子命令保留。

—

9. 异常与隔离

以下情况进入 quarantine/：

· inbox JSON 无效；
· source_sys / source_id / data 缺失或格式非法；
· 属性校验失败；
· 白名单约束失败；
· 识别字段缺失；
· mapping 与识别字段冲突；
· 同一源ID映射到不同实体；
· 其他无法判定归属的情况。

隔离对象命名：

```text
quarantine/{原文件名}_{UTC时间戳}.json
quarantine/{原文件名}_{UTC时间戳}.error.json
```

error.json 示例：

```json
{
  ”source_object“: ”inbox/abc.json“,
  ”failed_at“: ”2026-12-24T10:00:00Z“,
  ”source_sys“: ”crm“,
  ”source_id“: ”C100“,
  ”rule“: ”required“,
  ”reason“: ”name 不可为空“
}
```

隔离后删除 inbox 原对象，避免重复处理。

服务端写入校验与消费侧校验的关系：

· `POST /golden` 写面校验：先按同一套口径（第 5.1 节外壳 + 第 4 节本体）校验，不过回 400 `validation_failed`（错误体写明规则与原因）且不落任何主数据对象；通过后复用 `process` 的同一份 `internal/mdm` 处理逻辑同步完成识别、新建或合并与写序；冲突等无法判定进 `quarantine/` 并写 `.error.json`，回 422 `quarantined`。
· 对象存储文件级投递（inbox/）由 `process` 消费侧校验兜底：直接写对象投递的数据全部由消费侧按本清单重新校验（本体每次处理重读，提交后本体变化、mapping/识别字段冲突等仍会进 quarantine/ 并写 .error.json）。
· 读本体失败或本体缺失/无效时：`POST /golden` 回 500 `internal_error`，不伪装成功；`process` 停止消费、不动 inbox，报错说明哪条不合法。

—

10. 治理

项 约定
数据负责人 1 名，处理隔离区与冲突
本体维护人 1 名，维护 customer.yaml
校验规则 识别字段必填且唯一；名称非空；白名单约束
变更频率 本体低频（季度级）；数据持续更新
索引重建 数据负责人按需运行离线脚本
审计 本期不做
本体写入 经 `PUT /ontology` 需 Bearer；写入前与消费侧同一套本体子集校验，不合规 400 不覆盖旧本体；超 1 MiB 413；写成功后立即生效（不缓存）

—

11. 验收标准

☑ Bucket 按第 3 节目录结构创建完毕；
☑ ontology/customer.yaml 可解析出 identity、attributes、两条白名单 constraints；
☑ 合规数据投递 → 生成黄金记录 + index + mapping；
☑ 同识别码数据投递 → 命中合并，不产生新记录；
☑ 同一 source_sys + source_id 重复投递 → 不产生重复黄金记录；
☑ 违反必填/类型/枚举/pattern/白名单约束 → 进入 quarantine，附 error.json；
☑ mapping 与识别字段冲突 → 进入 quarantine；
☑ mapping 占位后中断，重试可补建黄金记录且不新取号；
☑ relations 不参与计算，不影响处理结果；
☑ 服务端按 REST 风格提供资源读写口（读面公开：`/ontology`、`/golden`、`/golden/{mdm_id}`、`/golden/index`、`/mapping/{source_sys}/{source_id}`、`/quarantine`、`/quarantine/{name}`，以及 `/healthz`、`/version`、`/me`、`/categories*`；写面 `POST /golden` 与 `PUT /ontology` 需 Bearer），数据面仍是对象存储对象；不提供检索/复杂查询、在线重建、隔离重放、处理触发 API；
☑ index.json 损坏时停止消费；手工运行重建脚本可从 golden/customer/ 重建；
☑ 处理侧单消费者串行，未使用数据库、消息队列、推理机。

—

12. 演进路线（超出 MVP）

· 关系推理：将 relations 升级为正式本体，接入推理机；
· 模糊匹配：补充相似度算法处理无唯一码场景；
· 查询能力：黄金记录同步至 ES/数仓，提供检索与复杂查询；
· 多实体域：复制目录结构扩展产品、供应商；
· 实时同步：接入消息队列实现源系统变更实时入链；
· 并发增强：引入 If-Match/CAS、多消费者锁、在线索引重建。

