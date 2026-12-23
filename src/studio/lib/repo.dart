import 'sample_data.dart';

/// 对象清单里的一项：键与最后修改时间（来自 ListObjects）。
class StudioObject {
  const StudioObject({required this.key, this.lastModified});

  final String key;
  final DateTime? lastModified;

  String get name => key.split('/').last;
}

/// 工作台只读数据源：文件级读面（ListObjects 与 GET object）。
///
/// provider 规格明确不提供同步查询 API，工作台只走对象存储的文件级接口。
abstract class StudioRepo {
  const StudioRepo();

  /// 页头展示的数据源名称。
  String get label;

  /// 是否为内置样例（true 时页头标明演示数据）。
  bool get isSample;

  /// 列举前缀下的对象，按 key 升序返回。
  Future<List<StudioObject>> listObjects(String prefix);

  /// 读取对象原文；对象不存在返回 null。
  Future<String?> getObject(String key);
}

/// 内置样例数据源：不联网，供 Web 构建与无凭据演示，也供测试使用。
class SampleStudioRepo extends StudioRepo {
  SampleStudioRepo({Map<String, SampleEntry>? objects})
      : _objects = objects ?? sampleObjects;

  final Map<String, SampleEntry> _objects;

  @override
  String get label => '内置样例';

  @override
  bool get isSample => true;

  @override
  Future<List<StudioObject>> listObjects(String prefix) async {
    final keys = _objects.keys.where((k) => k.startsWith(prefix)).toList()
      ..sort();
    return keys
        .map((k) => StudioObject(
              key: k,
              lastModified: _objects[k]!.lastModified,
            ))
        .toList();
  }

  @override
  Future<String?> getObject(String key) async => _objects[key]?.content;
}
