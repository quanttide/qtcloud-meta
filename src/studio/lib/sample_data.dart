/// 内置样例：一小份合规的客户域对象（黄金记录、索引、映射、inbox、隔离区、本体）。
///
/// 字段名与对象路径照 docs/dev-guide/provider.md 第 3–5 节与第 9 节：
/// - ontology/customer.yaml
/// - golden/customer/index.json、golden/customer/{mdm_id}.json
/// - mapping/{source_sys}/{source_id}.json
/// - inbox/*.json
/// - quarantine/{原名}_{UTC}.json 与 .error.json
class SampleEntry {
  const SampleEntry(this.content, this.lastModified);

  final String content;
  final DateTime lastModified;
}

DateTime _utc(int year, int month, int day, int hour, int minute, int second) =>
    DateTime.utc(year, month, day, hour, minute, second);

const String sampleOntologyYaml = '''
entity: 客户
identity:
  by: credit_code
  on_conflict: quarantine
attributes:
  credit_code: {type: string, required: true, unique: true}
  name:         {type: string, required: true}
  cust_type:    {type: enum, values: [企业, 个人]}
  phone:        {type: string, pattern: "^1[0-9]{10}\$"}
relations:
  - 隶属于: 客户
constraints:
  - "cust_type=企业 时 credit_code 必填"
  - "name 不可为空"
''';

final Map<String, SampleEntry> sampleObjects = {
  'ontology/customer.yaml': SampleEntry(
    sampleOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'golden/customer/index.json': SampleEntry(
    '''{
  "91310000MA1KXXXX": "MDM-C-000123",
  "91310000MA1KYYYY": "MDM-C-000124",
  "91310000MA1KZZZZ": "MDM-C-000125"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'golden/customer/MDM-C-000123.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000123",
  "credit_code": "91310000MA1KXXXX",
  "name": "某某科技有限公司",
  "cust_type": "企业",
  "phone": "13800000000",
  "sources": [
    {"sys": "crm", "id": "C100", "synced_at": "2026-12-24T10:00:00Z"}
  ],
  "updated_at": "2026-12-24T10:00:00Z"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'golden/customer/MDM-C-000124.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000124",
  "credit_code": "91310000MA1KYYYY",
  "name": "另一家示例贸易有限公司",
  "cust_type": "企业",
  "phone": "13900000000",
  "sources": [
    {"sys": "crm", "id": "C101", "synced_at": "2026-12-24T09:50:00Z"}
  ],
  "updated_at": "2026-12-24T09:50:00Z"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'golden/customer/MDM-C-000125.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000125",
  "credit_code": "91310000MA1KZZZZ",
  "name": "张三",
  "cust_type": "个人",
  "phone": "13700000000",
  "sources": [
    {"sys": "erp", "id": "E200", "synced_at": "2026-12-23T18:30:00Z"}
  ],
  "updated_at": "2026-12-23T18:30:00Z"
}
''',
    _utc(2026, 12, 23, 18, 30, 0),
  ),
  'mapping/crm/C100.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000123",
  "source_sys": "crm",
  "source_id": "C100"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'mapping/crm/C101.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000124",
  "source_sys": "crm",
  "source_id": "C101"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'mapping/erp/E200.json': SampleEntry(
    '''{
  "mdm_id": "MDM-C-000125",
  "source_sys": "erp",
  "source_id": "E200"
}
''',
    _utc(2026, 12, 23, 18, 30, 0),
  ),
  'inbox/crm_C102.json': SampleEntry(
    '''{
  "source_sys": "crm",
  "source_id": "C102",
  "synced_at": "2026-12-24T10:05:00Z",
  "data": {
    "credit_code": "91310000MA1KAAAA",
    "name": "某某新公司",
    "cust_type": "企业",
    "phone": "13600000000"
  }
}
''',
    _utc(2026, 12, 24, 10, 5, 0),
  ),
  'quarantine/bad_20261224T100000Z.json': SampleEntry(
    '''{
  "source_sys": "crm",
  "source_id": "C103",
  "synced_at": "2026-12-24T09:58:00Z",
  "data": {
    "credit_code": "91310000MA1KBBBB",
    "cust_type": "企业",
    "phone": "13500000000"
  }
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'quarantine/bad_20261224T100000Z.error.json': SampleEntry(
    '''{
  "source_object": "inbox/bad.json",
  "failed_at": "2026-12-24T10:00:00Z",
  "source_sys": "crm",
  "source_id": "C103",
  "rule": "required",
  "reason": "name 不可为空"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
};
