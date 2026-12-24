/// 内置样例：按域分组的两份域样件。
///
/// 对象路径照领域隔离后的口径（docs/dev-guide/provider.md）：
/// - `{domain}/ontology/{slug}.yaml`
/// - `{domain}/golden/{slug}/index.json`、`{domain}/golden/{slug}/{mdm_id}.json`
/// - `{domain}/mapping/{source_sys}/{source_id}.json`
/// - `{domain}/quarantine/{原名}_{UTC}.json` 与 `.error.json`
/// - `inbox/*.json` 留根下，不属任何域
///
/// 两域样件：
/// - `meta`：元云自己的三份核心本体（category / ontology / golden）与 5 条范畴记录
/// - `pay`：支付云九份本体与商品 / 术语记录
class SampleEntry {
  const SampleEntry(this.content, this.lastModified);

  final String content;
  final DateTime lastModified;
}

DateTime _utc(int year, int month, int day, int hour, int minute, int second) =>
    DateTime.utc(year, month, day, hour, minute, second);

const String sampleCategoryOntologyYaml = r'''
# examples/ontology/category.yaml —— 元云的核心本体之一：范畴
# 描写元云自己的标准范畴体系（两套九宫格 18 格 + 未入格 2 个）。
domain: meta
slug: category
entity: 范畴
identity: {by: name, on_conflict: quarantine}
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
''';

const String sampleOntologyOntologyYaml = r'''
# examples/ontology/ontology.yaml —— 元云的核心本体之一：本体
# 描述「本体」自身的属性：它声明哪个实体、按哪个字段认、锚点前缀是什么、约束有哪些。
domain: meta
slug: ontology
entity: 本体
identity: {by: name, on_conflict: quarantine}
id_prefix: MDM-O-
attributes:
  name:        {type: string, required: true, unique: true}
  entity:      {type: string}
  identity_by: {type: string}
  on_conflict: {type: enum, values: [quarantine], required: true}
  id_prefix:   {type: string, required: true}
  attributes:  {type: list}
  constraints: {type: list}
constraints:
  - "entity 不可为空"
  - "identity_by 不可为空"
''';

const String sampleGoldenOntologyYaml = r'''
# examples/ontology/golden.yaml —— 元云的核心本体之一：黄金记录
# 描述权威事实自身的属性：稳定符号锚点、所属实体、来源清单、更新时间。
domain: meta
slug: golden
entity: 黄金记录
identity: {by: mdm_id, on_conflict: quarantine}
id_prefix: MDM-G-
attributes:
  mdm_id:     {type: string, required: true, unique: true, pattern: "^MDM-[A-Z]{1,2}-\\d{6}$"}
  entity:     {type: string}
  sources:    {type: list}
  updated_at: {type: string, required: true, pattern: "^\\d{4}-\\d{2}-\\d{2}T\\d{2}:\\d{2}:\\d{2}Z$"}
constraints:
  - "entity 不可为空"
  - "sources 不可为空"
''';

const String samplePayAccountOntologyYaml = r'''
# 支付云核心本体之一：账户
slug: account
domain: pay
entity: 账户
identity: {by: customer_id, on_conflict: quarantine}
id_prefix: MDM-PA-
attributes:
  customer_id: {type: string, required: true, unique: true}
  account_id:  {type: string}
  balance_cents: {type: string, pattern: "^-?[0-9]+$"}
  created_at:  {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
constraints:
  - "account_id 不可为空"
  - "balance_cents 不可为空"
''';

const String samplePayChannelOntologyYaml = r'''
# 支付云核心本体之一：渠道（交易中心的支付通道）
slug: channel
domain: pay
entity: 渠道
identity: {by: name, on_conflict: quarantine}
id_prefix: MDM-PX-
attributes:
  name:        {type: string, required: true, unique: true}
  display_name: {type: string}
  status:      {type: enum, values: [enabled, disabled], required: true}
  trade_state_map: {type: string}
constraints:
  - "display_name 不可为空"
''';

const String samplePayCouponOntologyYaml = r'''
# 支付云核心本体之一：优惠券（抵扣规则，本身不是钱）
slug: coupon
domain: pay
entity: 优惠券
identity: {by: coupon_id, on_conflict: quarantine}
id_prefix: MDM-PC-
attributes:
  coupon_id:   {type: string, required: true, unique: true}
  type:        {type: enum, values: [discount, full_reduction], required: true}
  rate:        {type: string, pattern: "^[0-9]{1,2}$"}
  threshold_cents: {type: string, pattern: "^[0-9]+$"}
  amount_cents:    {type: string, pattern: "^[0-9]+$"}
  scope:       {type: enum, values: [all, course, data, cloud, product], required: true}
  product_id:  {type: string}
  status:      {type: enum, values: [issued, used, expired], required: true}
  expires_at:  {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
  order_id:    {type: string}
  created_at:  {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
constraints:
  - "scope=product 时 product_id 必填"
  - "type=discount 时 rate 必填"
  - "type=full_reduction 时 threshold_cents 必填"
  - "type=full_reduction 时 amount_cents 必填"
''';

const String samplePayOrderOntologyYaml = r'''
# 支付云核心本体之一：订单（交易中心）
slug: order
domain: pay
entity: 订单
identity: {by: order_id, on_conflict: quarantine}
id_prefix: MDM-PO-
attributes:
  order_id:     {type: string, required: true, unique: true}
  account_id:   {type: string, required: true}
  product_id:   {type: string}
  amount_cents: {type: string, required: true, pattern: "^[0-9]+$"}
  currency:     {type: enum, values: [CNY], required: true}
  status:       {type: enum, values: [created, settled], required: true}
  payment_status: {type: enum, values: [created, paying, succeeded, refunding, refunded, failed, closed]}
  channel:      {type: enum, values: [wechat, alipay]}
  channel_txn_id: {type: string}
  customer_id:  {type: string}
  settle_detail: {type: list}
constraints:
  - "status=settled 时 settle_detail 必填"
  - "payment_status=succeeded 时 channel_txn_id 必填"
  - "product_id 不可为空"
''';

const String samplePayPricingRuleOntologyYaml = r'''
# 支付云核心本体之一：价格规则（价格规则中心）
slug: pricing-rule
domain: pay
entity: 价格规则
identity: {by: name, on_conflict: quarantine}
id_prefix: MDM-PR-
attributes:
  name:         {type: string, required: true, unique: true}
  kind:         {type: enum, values: [抵扣顺序, 多券择优, 抵现优先, 不找零, 券规则], required: true}
  priority:     {type: string, pattern: "^[0-9]+$"}
  applies_kind: {type: enum, values: [coupon, voucher, balance]}
  condition:    {type: string}
  definition:   {type: string}
  source:       {type: string}
constraints:
  - "definition 不可为空"
  - "kind=抵扣顺序 时 priority 必填"
  - "kind=抵扣顺序 时 applies_kind 必填"
''';

const String samplePayProductOntologyYaml = r'''
# 支付云核心本体之一：商品（商品中心）
slug: product
domain: pay
entity: 商品
identity: {by: product_id, on_conflict: quarantine}
id_prefix: MDM-PG-
attributes:
  product_id:   {type: string, required: true, unique: true}
  name:         {type: string}
  scope:        {type: enum, values: [course, data, cloud]}
  amount_cents: {type: string, pattern: "^[0-9]+$"}
  active:       {type: enum, values: ["true", "false"], required: true}
  summary:      {type: string}
constraints:
  - "active=true 时 amount_cents 必填"
  - "name 不可为空"
''';

const String samplePayTermOntologyYaml = r'''
# 支付云核心本体之一：术语（标准枚举与系统级规则的清单）
slug: term
domain: pay
entity: 术语
identity: {by: name, on_conflict: quarantine}
id_prefix: MDM-PD-
attributes:
  name:       {type: string, required: true, unique: true}
  kind:       {type: enum, values: [券类型, 券状态, 交易类型, 适用范围, 结算方式, 业务范围, 计费规则, 金额单位, 券状态同义, 订单状态, 支付状态, 渠道], required: true}
  value:      {type: string}
  definition: {type: string}
  source:     {type: string}
constraints:
  - "definition 不可为空"
  - "kind=计费规则 时 value 必填"
''';

const String samplePayTransactionOntologyYaml = r'''
# 支付云核心本体之一：交易（账本流水）
slug: transaction
domain: pay
entity: 交易
identity: {by: transaction_id, on_conflict: quarantine}
id_prefix: MDM-PT-
attributes:
  transaction_id: {type: string, required: true, unique: true}
  account_id:     {type: string, required: true}
  type:           {type: enum, values: [recharge, refund, consume, issue, redeem], required: true}
  amount_cents:   {type: string, pattern: "^[0-9]+$"}
  balance_after_cents: {type: string, pattern: "^[0-9]+$"}
  voucher_no:     {type: string}
  order_id:       {type: string}
  created_at:     {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
constraints:
  - "type=recharge 时 voucher_no 必填"
  - "type=refund 时 voucher_no 必填"
  - "amount_cents 不可为空"
''';

const String samplePayVoucherOntologyYaml = r'''
# 支付云核心本体之一：代金券（固定面值的内部预付凭证）
slug: voucher
domain: pay
entity: 代金券
identity: {by: voucher_id, on_conflict: quarantine}
id_prefix: MDM-PV-
attributes:
  voucher_id:  {type: string, required: true, unique: true}
  amount_cents: {type: string, pattern: "^[1-9][0-9]*$"}
  scope:       {type: enum, values: [all, course, data, cloud, product], required: true}
  product_id:  {type: string}
  status:      {type: enum, values: [issued, used, expired], required: true}
  source:      {type: string}
  expires_at:  {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
  order_id:    {type: string}
  batch_no:    {type: string}
  created_at:  {type: string, required: true, pattern: "^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$"}
constraints:
  - "scope=product 时 product_id 必填"
  - "amount_cents 不可为空"
''';

final Map<String, SampleEntry> sampleObjects = {
  // ─── meta 域：元云自己的三份本体与范畴记录 ───
  'meta/ontology/category.yaml': SampleEntry(
    sampleCategoryOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'meta/ontology/ontology.yaml': SampleEntry(
    sampleOntologyOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'meta/ontology/golden.yaml': SampleEntry(
    sampleGoldenOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'meta/golden/category/index.json': SampleEntry(
    '''{
  "Report": "MDM-F-000001",
  "Journal": "MDM-F-000002",
  "Bylaw": "MDM-F-000003",
  "Context": "MDM-F-000004",
  "Archive": "MDM-F-000005"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'meta/golden/category/MDM-F-000001.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000001",
  "name": "Report",
  "label": "报告",
  "grid": "statement",
  "row": "过去",
  "col": "事件类",
  "sources": [
    {"sys": "gallery", "id": "Report", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'meta/golden/category/MDM-F-000002.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000002",
  "name": "Journal",
  "label": "日志",
  "grid": "statement",
  "row": "现在",
  "col": "事件类",
  "sources": [
    {"sys": "gallery", "id": "Journal", "synced_at": "2026-12-24T09:50:00Z"}
  ],
  "updated_at": "2026-12-24T09:50:00Z"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'meta/golden/category/MDM-F-000003.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000003",
  "name": "Bylaw",
  "label": "章程",
  "grid": "procedural",
  "row": "宪法",
  "col": "规则",
  "sources": [
    {"sys": "gallery", "id": "Bylaw", "synced_at": "2026-12-24T09:40:00Z"}
  ],
  "updated_at": "2026-12-24T09:40:00Z"
}
''',
    _utc(2026, 12, 24, 9, 40, 0),
  ),
  'meta/golden/category/MDM-F-000004.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000004",
  "name": "Context",
  "label": "上下文",
  "grid": "ungridded",
  "role": "九宫格的默认入口：观察与约束从这里进入",
  "sources": [
    {"sys": "gallery", "id": "Context", "synced_at": "2026-12-23T18:30:00Z"}
  ],
  "updated_at": "2026-12-23T18:30:00Z"
}
''',
    _utc(2026, 12, 23, 18, 30, 0),
  ),
  'meta/golden/category/MDM-F-000005.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000005",
  "name": "Archive",
  "label": "归档",
  "grid": "ungridded",
  "role": "过时资产的备份出口：持久化存储与可追溯",
  "sources": [
    {"sys": "gallery", "id": "Archive", "synced_at": "2026-12-23T18:00:00Z"}
  ],
  "updated_at": "2026-12-23T18:00:00Z"
}
''',
    _utc(2026, 12, 23, 18, 0, 0),
  ),
  'meta/mapping/gallery/Report.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000001",
  "source_sys": "gallery",
  "source_id": "Report"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'meta/mapping/gallery/Journal.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000002",
  "source_sys": "gallery",
  "source_id": "Journal"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'meta/mapping/gallery/Bylaw.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000003",
  "source_sys": "gallery",
  "source_id": "Bylaw"
}
''',
    _utc(2026, 12, 24, 9, 40, 0),
  ),
  'inbox/gallery_Library.json': SampleEntry(
    '''{
  "source_sys": "gallery",
  "source_id": "Library",
  "synced_at": "2026-12-24T10:05:00Z",
  "data": {
    "name": "Library",
    "label": "图书馆",
    "grid": "statement",
    "row": "过去",
    "col": "语义类"
  }
}
''',
    _utc(2026, 12, 24, 10, 5, 0),
  ),
  'meta/quarantine/bad_20261224T100000Z.json': SampleEntry(
    '''{
  "source_sys": "gallery",
  "source_id": "History",
  "synced_at": "2026-12-24T09:58:00Z",
  "data": {
    "name": "History",
    "label": "历史",
    "grid": "ungridded"
  }
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'meta/quarantine/bad_20261224T100000Z.error.json': SampleEntry(
    '''{
  "source_object": "inbox/bad.json",
  "failed_at": "2026-12-24T10:00:00Z",
  "source_sys": "gallery",
  "source_id": "History",
  "rule": "constraint",
  "reason": "grid=ungridded 时 role 必填"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),

  // ─── pay 域：支付云九份本体与商品 / 术语记录 ───
  'pay/ontology/account.yaml': SampleEntry(
    samplePayAccountOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/channel.yaml': SampleEntry(
    samplePayChannelOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/coupon.yaml': SampleEntry(
    samplePayCouponOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/order.yaml': SampleEntry(
    samplePayOrderOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/pricing-rule.yaml': SampleEntry(
    samplePayPricingRuleOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/product.yaml': SampleEntry(
    samplePayProductOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/term.yaml': SampleEntry(
    samplePayTermOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/transaction.yaml': SampleEntry(
    samplePayTransactionOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/ontology/voucher.yaml': SampleEntry(
    samplePayVoucherOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'pay/golden/product/index.json': SampleEntry(
    '''{
  "course-ai-programming": "MDM-PG-000001",
  "bundle-ai-programming-vip": "MDM-PG-000002",
  "service-vip-upgrade": "MDM-PG-000003"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'pay/golden/product/MDM-PG-000001.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PG-000001",
  "product_id": "course-ai-programming",
  "name": "AI 编程课程",
  "scope": "course",
  "amount_cents": "9900",
  "active": "true",
  "summary": "AI 编程课程，9900 分",
  "sources": [
    {"sys": "contract", "id": "course-ai-programming", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'pay/golden/product/MDM-PG-000002.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PG-000002",
  "product_id": "bundle-ai-programming-vip",
  "name": "AI 编程 VIP 套餐",
  "scope": "course",
  "amount_cents": "99900",
  "active": "true",
  "summary": "AI 编程课程与会员权益套餐，99900 分",
  "sources": [
    {"sys": "contract", "id": "bundle-ai-programming-vip", "synced_at": "2026-12-24T09:50:00Z"}
  ],
  "updated_at": "2026-12-24T09:50:00Z"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'pay/golden/product/MDM-PG-000003.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PG-000003",
  "product_id": "service-vip-upgrade",
  "name": "VIP 升级服务",
  "scope": "cloud",
  "amount_cents": "90000",
  "active": "true",
  "summary": "VIP 升级服务，90000 分",
  "sources": [
    {"sys": "contract", "id": "service-vip-upgrade", "synced_at": "2026-12-24T09:40:00Z"}
  ],
  "updated_at": "2026-12-24T09:40:00Z"
}
''',
    _utc(2026, 12, 24, 9, 40, 0),
  ),
  'pay/golden/term/index.json': SampleEntry(
    '''{
  "券类型": "MDM-PD-000001",
  "券状态": "MDM-PD-000002",
  "金额单位": "MDM-PD-000003"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'pay/golden/term/MDM-PD-000001.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PD-000001",
  "name": "券类型",
  "kind": "券类型",
  "value": "满减券、折扣券",
  "definition": "优惠券的两种计算方式：按门槛减金额，或按比例打折。",
  "source": "apps/qtcloud-pay/docs/api-reference/coupons.md",
  "sources": [
    {"sys": "spec", "id": "coupon-type", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'pay/golden/term/MDM-PD-000002.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PD-000002",
  "name": "券状态",
  "kind": "券状态",
  "value": "issued、used、expired",
  "definition": "优惠券与代金券的状态：已发放、已使用、已过期。",
  "source": "apps/qtcloud-pay/docs/api-reference/coupons.md",
  "sources": [
    {"sys": "spec", "id": "coupon-status", "synced_at": "2026-12-24T09:50:00Z"}
  ],
  "updated_at": "2026-12-24T09:50:00Z"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'pay/golden/term/MDM-PD-000003.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PD-000003",
  "name": "金额单位",
  "kind": "金额单位",
  "value": "整数分",
  "definition": "事实层金额一律整数分，字段名带 _cents，元只出现在接口边界。",
  "source": "docs/specification/ontology/index.md",
  "sources": [
    {"sys": "spec", "id": "amount-unit", "synced_at": "2026-12-24T09:40:00Z"}
  ],
  "updated_at": "2026-12-24T09:40:00Z"
}
''',
    _utc(2026, 12, 24, 9, 40, 0),
  ),
  'pay/mapping/contract/course-ai-programming.json': SampleEntry(
    '''{
  "mdm_id": "MDM-PG-000001",
  "source_sys": "contract",
  "source_id": "course-ai-programming"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
};
