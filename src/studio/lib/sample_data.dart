/// 内置样例：元云自己的三份核心本体（范畴、本体、黄金记录）与按实体 slug
/// 分片的范畴黄金记录、索引、映射、inbox、隔离区。
///
/// 字段名与对象路径照冻结后的口径（docs/api-references/provider.md）：
/// - ontology/{slug}.yaml（category / ontology / golden）
/// - golden/{slug}/index.json、golden/{slug}/{mdm_id}.json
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

const String sampleCategoryOntologyYaml = r'''
# examples/ontology/category.yaml —— 元云的核心本体之一：范畴
# 描写元云自己的标准范畴体系（两套九宫格 18 格 + 未入格 2 个）。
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

final Map<String, SampleEntry> sampleObjects = {
  'ontology/category.yaml': SampleEntry(
    sampleCategoryOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'ontology/ontology.yaml': SampleEntry(
    sampleOntologyOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'ontology/golden.yaml': SampleEntry(
    sampleGoldenOntologyYaml,
    _utc(2026, 12, 20, 9, 0, 0),
  ),
  'golden/category/index.json': SampleEntry(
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
  'golden/category/MDM-F-000001.json': SampleEntry(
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
  'golden/category/MDM-F-000002.json': SampleEntry(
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
  'golden/category/MDM-F-000003.json': SampleEntry(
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
  'golden/category/MDM-F-000004.json': SampleEntry(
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
  'golden/category/MDM-F-000005.json': SampleEntry(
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
  'mapping/gallery/Report.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000001",
  "source_sys": "gallery",
  "source_id": "Report"
}
''',
    _utc(2026, 12, 24, 10, 0, 0),
  ),
  'mapping/gallery/Journal.json': SampleEntry(
    '''{
  "mdm_id": "MDM-F-000002",
  "source_sys": "gallery",
  "source_id": "Journal"
}
''',
    _utc(2026, 12, 24, 9, 50, 0),
  ),
  'mapping/gallery/Bylaw.json': SampleEntry(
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
  'quarantine/bad_20261224T100000Z.json': SampleEntry(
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
  'quarantine/bad_20261224T100000Z.error.json': SampleEntry(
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
};
