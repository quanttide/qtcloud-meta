# 用户指南

qtcloud-meta 是**系统的元认知工具**：写资料的 AI 没有连续的记忆，同一样东西在几处叫法不同、口径不同。元云以主数据加配套本体为中心——主数据存事实，配套本体存「什么算一致」。平台的全局结构见[主数据与配套本体：现行方案](../index.md)。

当前主线是「主数据 + 配套本体」的 MVP（**草案，尚未实现**）：单一主数据域（客户）以对象存储桶 `qtcloud-meta-provider` 为唯一持久化基座，一份本体文件承载实体概念、识别规则与属性约束；上游把客户数据投进 `inbox/`，处理函数产出黄金记录、映射与倒排索引，异常进隔离区等人工处理。已上线的是命令行 `qtcloud-meta` 的范式分析与属性校准（`cli` 0.1.0-alpha.4）和 provider 服务骨架，见文末「范式分析与属性校准」。

## 准备

- **对象存储**：桶 `qtcloud-meta-provider`，按下节对象布局存放；上游写 `inbox/` 需 PutObject 权限，下游读 `golden/`、`mapping/` 需 GetObject / ListObjects 权限。文件级接口见 [provider API 参考](../api-references/provider.md)。
- **本体文件**：`ontology/customer.yaml` 由人工维护，是识别与校验的唯一依据；处理函数只读它，每次处理重新读取，不缓存。
- **服务端**：provider 已发布 `provider/v0.1.0-alpha.1`，现行只上线 `/healthz`、`/version`、`/me`（经 `https://api.quanttide.com/qtcloud-meta`）；不提供同步查询 API、处理触发 API 或在线重放接口，投递与读取直接走对象存储。

## 对象布局

| 路径 | 内容 | 谁写 |
|:--|:--|:--|
| `ontology/customer.yaml` | 本体：实体概念、识别规则、属性约束 | 人工 |
| `golden/customer/{mdm_id}.json` | 黄金记录，`mdm_id` 形如 `MDM-C-000123` | 处理函数（草案） |
| `golden/customer/index.json` | 倒排索引：识别字段值 → MDM_ID | 处理函数（草案） |
| `mapping/{source_sys}/{source_id}.json` | 源ID → MDM_ID 映射 | 处理函数（草案） |
| `counter/customer_seq.txt` | MDM_ID 自增序号 | 处理函数（草案） |
| `inbox/*.json` | 原始数据投递区 | 上游 |
| `quarantine/{原名}_{UTC时间戳}.json`、`.error.json` | 异常隔离与错误说明 | 处理函数（草案） |

布局与各对象的字段正本见 [开发指南](../dev-guide/index.md) 与 [主数据规格书](../dev-guide/provider.md)。

## 主数据接入的过程（草案）

目标：把上游客户系统的原始记录接成唯一权威的黄金记录，识别依据来自配套本体。整条链路是**草案，尚未实现**；现在能跑的是准备与服务骨架，以及文末的范式分析。

```text
上游系统
  │  PUT inbox/*.json
  ▼
┌─────────────────────────┐
│ 处理函数（草案）          │  载入 ontology/customer.yaml
│ 校验 → 识别 → 合并/新建  │  校验 source_sys / source_id / data
└─────────────────────────┘
  │
  ├─ 合规：写或合并 golden/customer/{mdm_id}.json
  │        更新 index.json、mapping/...、counter/customer_seq.txt
  │        删除 inbox 原对象
  └─ 异常：转入 quarantine/，附 .error.json；删除 inbox 原对象
  ▼
人工处理隔离区 ／ 只读工作台或对象清单读回
```

使用者的操作按这条线走：

1. **维护本体（人工）**：在 `ontology/customer.yaml` 里写清实体概念、识别字段与属性约束；本体是识别与校验的唯一来源，本体无效时处理函数停止消费、不移动 inbox 对象。规范见 [规格书第 4 节](../dev-guide/provider.md)。
1. **投递原始数据（上游）**：向 `inbox/` 写一条 JSON，`source_sys`、`source_id`、`data` 必填，前两者只允许 `[A-Za-z0-9_-]+`。PUT 成功只表示对象已落地，不表示业务校验通过。
1. **处理（草案）**：处理函数单消费者串行，按对象名排序逐个消费；校验通过后按 `source_sys + source_id` 判重、按识别字段（本期是 `credit_code`）合并或新建黄金记录，并维护映射、倒排索引与计数器。识别字段不一致、mapping 冲突或无法判定归属时进隔离区。合并与幂等规则见 [规格书第 5–7 节](../dev-guide/provider.md)。
1. **异常隔离与人工处理（草案）**：失败对象重命名为 `quarantine/{原名}_{UTC时间戳}.json`，旁边附 `.error.json`（含源对象、源系统、源ID、触发规则与原因）；人工修正后按需重新投递 `inbox/`，没有在线重放接口。
1. **读回**：两种只读方式——用只读工作台（概览、实例、本体三页，**设计定稿、尚未开工**，见 [studio 数据读面](../api-references/studio.md)），或直接用对象清单：`GET golden/customer/{mdm_id}.json`、`GET golden/customer/index.json`、`GET mapping/{source_sys}/{source_id}.json`，批量则列举 `golden/customer/` 前缀（见 [provider API 参考](../api-references/provider.md)）。

### 示例（草案）

上游投递 `inbox/crm_C100_20261224T100000Z.json`：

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

处理函数按本体校验通过、识别字段 `91310000MA1KXXXX` 未命中索引，于是取号新建黄金记录 `golden/customer/MDM-C-000123.json`（带 `sources[]` 与 `updated_at`），同时写入 `mapping/crm/C100.json` 与 `golden/customer/index.json` 中的一条映射，并删除 inbox 原对象。同一 `source_id` 再投递只合并更新，不产生新记录；同一 `credit_code` 从另一源系统投递则命中索引并合并到同一 `mdm_id`；校验不过则进 `quarantine/`。

## 本体维护（人工）

本体文件 `ontology/customer.yaml` 由人工低频维护，是语义与规则的唯一来源：`entity`（本期必须为「客户」）、`identity.by`（识别字段，本期 `credit_code`，`on_conflict: quarantine`）、`attributes`（`type` / `required` / `unique` / `pattern` / `values`）、`constraints`（本期只认两条白名单：「cust_type=企业 时 credit_code 必填」与「name 不可为空」）。`relations` 保留在文件中但不解析、不参与计算。处理函数只解析固定客户子集；本体无效时停止消费。完整字段与有效性判据见 [主数据规格书](../dev-guide/provider.md)。

## 范式分析与属性校准（已上线）

这条线**已实现并发布，现在就可以跑**：命令行 `qtcloud-meta`（`cli` 0.1.0-alpha.4）有三条子命令——`paradigm within`（范式内分析）、`paradigm between`（范式间分析）、`property calibrate`（属性校准）。纯本地只读计算：只读本地 YAML 表并输出报告，规则写死、不调 LLM、不请求 provider、不写任何表，与主数据的对象存储链路互不依赖。安装与逐条用法见 [CLI 用户指南](../../src/cli/docs/user-guide/index.md)，命令设计与报告字段见 [CLI API 参考](../api-references/cli.md)，工程骨架见 [CLI 开发指南](../dev-guide/cli.md)。
