下面是一版极简工作台，只做三件事：看概况、查实例、看本体。全部基于现有文件级 API：ListObjects、GET object、GET index.json、GET mapping。工作台只读，不新增任何服务端接口。

—


1. 导航

```text
概览 | 实例 | 本体
```

· 概览：系统有多少数据、有没有待处理。
· 实例：按 mdm_id / credit_code / source_sys:source_id 查单条，或列举黄金记录。
· 本体：直接查看 ontology/customer.yaml 原文。

不再把 inbox/、quarantine/、mapping/ 做成一级菜单。

—

2. 概览页

只展示计数和最近对象，计数来自 ListObjects，非实时。

```text
+——————————————————————+
| MDM 工作台  客户域 · qtcloud-meta-provider · 只读    [刷新]     |
+-———+-——————————————————+
| 概览     | 概览                                                  |
| 实例     | +————+ +————+ +————+ +———+ |
| 本体     | | 黄金记录   | | 映射对象   | | Inbox待处理| | 隔离区 | |
|          | | 1,234      | | 1,567      | | 3          | | 2      | |
|          | +————+ +————+ +————+ +———+ |
|          |                                                       |
|          | 最近黄金记录 (List golden/customer/)                  |
|          | MDM-C-000123   2026-12-24T10:00:00Z       [查看]     |
|          | MDM-C-000124   2026-12-24T09:50:00Z       [查看]     |
|          |                                                       |
|          | 待处理 Inbox (最多5条)                                |
|          | crm_C100_...json   crm/C100   等待 00:02:11  [查看]   |
|          |                                                       |
|          | 隔离区 (最多5条)                                      |
|          | abc_...json  required: name 不可为空        [查看]   |
+-———+-——————————————————+
```

功能：

· 四个计数：黄金记录、映射、Inbox、隔离区，均通过列举前缀得到。
· 最近黄金记录：列举 golden/customer/，排除 index.json。
· 最近 Inbox：列举 inbox/，最多 5 条。
· 最近隔离：列举 quarantine/，最多 5 条，并读取对应 .error.json。
· 点击对象：只读查看原始 JSON。
· 刷新：重新列举。

—

3. 实例页

只支持三种精确查询，不做名称全量搜索。

```text
+——————————————————————+
| MDM 工作台  客户域 · qtcloud-meta-provider · 只读    [刷新]     |
+-———+-——————————————————+
| 概览     | 实例                                                  |
| 实例     | 查询: [MDM-C-000123 / 913100... / crm:C100......] [查询] |
| 本体     | 提示: 支持 mdm_id、credit_code、source_sys:source_id    |
|          |                                                       |
|          | 查询结果                                              |
|          | +—————————————————+ |
|          | | {                                                 | |
|          | |   ”mdm_id“: ”MDM-C-000123“,                       | |
|          | |   ”credit_code“: ”91310000MA1KXXXX“,              | |
|          | |   ”name“: ”某某科技有限公司“,                      | |
|          | |   ”sources“: [...]                                | |
|          | | }                                                 | |
|          | +—————————————————+ |
|          |                                                       |
|          | 黄金记录列表 (List golden/customer/)       [加载更多] |
|          | MDM-C-000123   LastModified 2026-12-24     [查看]     |
|          | MDM-C-000124   LastModified 2026-12-24     [查看]     |
+-———+-——————————————————+
```

查询逻辑：

输入 调用
MDM-C-000123 GET golden/customer/MDM-C-000123.json
credit_code GET golden/customer/index.json 查 mdm_id，再 GET 黄金记录
crm:C100 GET mapping/crm/C100.json 得 mdm_id，再 GET 黄金记录
未命中 显示“未找到”，不报错

列表逻辑：

· ListObjects prefix=golden/customer/；
· 只显示 Key 和 LastModified；
· 点击 查看 才 GET 具体对象；
· 不支持按名称过滤。

—

4. 本体页

只读展示原始 YAML，不做解析表格。

```text
+——————————————————————+
| MDM 工作台  客户域 · qtcloud-meta-provider · 只读    [刷新]     |
+-———+-——————————————————+
| 概览     | 本体                                                  |
| 实例     | 文件: ontology/customer.yaml                         |
| 本体     |                                                       |
|          | +—————————————————+ |
|          | | entity: 客户                                      | |
|          | | identity:                                         | |
|          | |   by: credit_code                                 | |
|          | |   on_conflict: quarantine                         | |
|          | | attributes:                                       | |
|          | |   credit_code: {type: string, required: true...}  | |
|          | | ...                                               | |
|          | | relations:                                        | |
|          | |   - 隶属于: 客户                                  | |
|          | | constraints:                                      | |
|          | |   - ”cust_type=企业 时 credit_code 必填“          | |
|          | |   - ”name 不可为空“                               | |
|          | +—————————————————+ |
|          |                                                       |
|          | 说明：本体由人工维护；工作台只读，不提供编辑。        |
+-———+-——————————————————+
```

功能：

· GET ontology/customer.yaml；
· 原文只读展示；
· 刷新 重新读取；
· 文件不存在时显示“本体文件缺失”。
