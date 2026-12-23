import 'oss_repo.dart';
import 'repo.dart';

export 'repo.dart';
export 'oss_repo.dart' show OssConfig, OssStudioRepo;

/// 默认数据源：配置了对象存储凭据就走对象存储，否则用内置样例。
StudioRepo createDefaultStudioRepo() {
  final config = OssConfig.fromEnvironment();
  if (config.isConfigured) {
    return OssStudioRepo(config);
  }
  return SampleStudioRepo();
}
