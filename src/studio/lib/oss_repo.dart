import 'dart:convert';

import 'package:crypto/crypto.dart';
import 'package:http/http.dart' as http;

import 'repo.dart';

/// 对象存储配置：OSS/S3 兼容读面。凭据与桶名走构建期 --dart-define
/// （桌面/本地可同法注入），变量名沿用 provider 的 QTCLOUD_OSS_* / QTCLOUD_META_STORE_PATH。
class OssConfig {
  const OssConfig({
    required this.endpoint,
    required this.bucket,
    required this.accessKeyId,
    required this.accessKeySecret,
    this.region = 'cn-hangzhou',
    this.prefix = '',
  });

  /// 不带协议的 endpoint（如 oss-cn-hangzhou.aliyuncs.com）或完整 URL。
  final String endpoint;

  /// 桶名。
  final String bucket;

  final String accessKeyId;
  final String accessKeySecret;

  /// SigV4 签名区域，默认 cn-hangzhou。
  final String region;

  /// 数据在桶里的可选根前缀（如 data/）；默认根目录。
  final String prefix;

  bool get isConfigured =>
      endpoint.trim().isNotEmpty &&
      bucket.trim().isNotEmpty &&
      accessKeyId.trim().isNotEmpty &&
      accessKeySecret.trim().isNotEmpty;

  factory OssConfig.fromEnvironment() => const OssConfig(
        endpoint: String.fromEnvironment('QTCLOUD_OSS_ENDPOINT'),
        bucket: String.fromEnvironment('QTCLOUD_META_STORE_PATH'),
        accessKeyId: String.fromEnvironment('QTCLOUD_OSS_ACCESS_KEY_ID'),
        accessKeySecret: String.fromEnvironment('QTCLOUD_OSS_ACCESS_KEY_SECRET'),
        region: String.fromEnvironment(
          'QTCLOUD_OSS_REGION',
          defaultValue: 'cn-hangzhou',
        ),
        prefix: String.fromEnvironment('STUDIO_OBJECT_PREFIX'),
      );
}

/// 对象存储只读实现：S3 兼容 ListObjectsV2 与 GET object，SigV4 签名。
class OssStudioRepo extends StudioRepo {
  OssStudioRepo(this.config, {http.Client? client})
      : _client = client ?? http.Client();

  final OssConfig config;
  final http.Client _client;

  String get _rootPrefix {
    final p = config.prefix.trim();
    if (p.isEmpty) return '';
    return p.endsWith('/') ? p : '$p/';
  }

  String get _baseUrl {
    final e = config.endpoint.trim();
    return (e.contains('://') ? e : 'https://$e').replaceAll(RegExp(r'/+$'), '');
  }

  @override
  String get label => '对象存储 · ${config.bucket}';

  @override
  bool get isSample => false;

  @override
  Future<List<StudioObject>> listObjects(String prefix) async {
    final results = <StudioObject>[];
    String? token;
    // 最多翻 20 页，避免配置错误时无限循环。
    for (var page = 0; page < 20; page++) {
      final query = <String, String>{
        'list-type': '2',
        'prefix': '$_rootPrefix$prefix',
        if (token != null && token.isNotEmpty) 'continuation-token': token,
      };
      final response = await _send('GET', '', query);
      if (response.statusCode != 200) {
        throw StudioRepoException(
          '列举对象失败（HTTP ${response.statusCode}）：${response.body}',
        );
      }
      final body = response.body;
      for (final match
          in RegExp(r'<Contents>([\s\S]*?)</Contents>').allMatches(body)) {
        final block = match.group(1)!;
        final key = _xmlTag(block, 'Key');
        if (key == null) continue;
        final logicalKey =
            _rootPrefix.isNotEmpty && key.startsWith(_rootPrefix)
                ? key.substring(_rootPrefix.length)
                : key;
        final lastModifiedRaw = _xmlTag(block, 'LastModified');
        results.add(StudioObject(
          key: logicalKey,
          lastModified:
              lastModifiedRaw == null ? null : DateTime.tryParse(lastModifiedRaw),
        ));
      }
      final truncated = _xmlTag(body, 'IsTruncated') == 'true';
      token = truncated ? _xmlTag(body, 'NextContinuationToken') : null;
      if (!truncated || token == null || token.isEmpty) break;
    }
    results.sort((a, b) => a.key.compareTo(b.key));
    return results;
  }

  @override
  Future<String?> getObject(String key) async {
    final physicalKey = '$_rootPrefix$key';
    final response = await _send('GET', physicalKey, const {});
    if (response.statusCode == 404) return null;
    if (response.statusCode != 200) {
      throw StudioRepoException(
        '读取对象 $key 失败（HTTP ${response.statusCode}）：${response.body}',
      );
    }
    return utf8.decode(response.bodyBytes);
  }

  Future<http.Response> _send(
    String method,
    String key,
    Map<String, String> query,
  ) async {
    final now = DateTime.now().toUtc();
    final amzDate = _amzDate(now);
    final dateStamp = amzDate.substring(0, 8);

    final encodedPath = key.isEmpty
        ? '/${_uriEncode(config.bucket)}'
        : '/${_uriEncode(config.bucket)}/${key.split('/').map(_uriEncode).join('/')}';

    final base = Uri.parse(_baseUrl);
    final uri = Uri.parse('$_baseUrl$encodedPath').replace(
      queryParameters: query.isEmpty ? null : query,
    );

    final canonicalQuery = _canonicalQuery(query);
    const payloadHash = 'UNSIGNED-PAYLOAD';
    final canonicalHeaders = 'host:${base.host}\n'
        'x-amz-content-sha256:$payloadHash\n'
        'x-amz-date:$amzDate\n';
    const signedHeaders = 'host;x-amz-content-sha256;x-amz-date';
    final canonicalRequest = '$method\n$encodedPath\n$canonicalQuery\n'
        '$canonicalHeaders\n$signedHeaders\n$payloadHash';

    final scope = '$dateStamp/${config.region}/s3/aws4_request';
    final stringToSign = 'AWS4-HMAC-SHA256\n$amzDate\n$scope\n'
        '${sha256.convert(utf8.encode(canonicalRequest))}';

    final signingKey = _signingKey(dateStamp);
    final signature = Hmac(sha256, signingKey)
        .convert(utf8.encode(stringToSign))
        .toString();

    final request = http.Request(method, uri)
      ..headers.addAll({
        'Host': base.host,
        'x-amz-content-sha256': payloadHash,
        'x-amz-date': amzDate,
        'Authorization': 'AWS4-HMAC-SHA256 '
            'Credential:${config.accessKeyId}/$scope, '
            'SignedHeaders:$signedHeaders, '
            'Signature:$signature',
      });

    final streamed = await _client.send(request);
    return http.Response.fromStream(streamed);
  }

  List<int> _signingKey(String dateStamp) {
    List<int> hmac(List<int> key, String data) =>
        Hmac(sha256, key).convert(utf8.encode(data)).bytes;

    final kDate = hmac(utf8.encode('AWS4${config.accessKeySecret}'), dateStamp);
    final kRegion = hmac(kDate, config.region);
    final kService = hmac(kRegion, 's3');
    return hmac(kService, 'aws4_request');
  }

  String _canonicalQuery(Map<String, String> query) {
    if (query.isEmpty) return '';
    final keys = query.keys.toList()..sort();
    return keys
        .map((k) => '${_uriEncode(k)}=${_uriEncode(query[k]!)}')
        .join('&');
  }

  static String _uriEncode(String value) => Uri.encodeComponent(value)
      .replaceAll('+', '%20')
      .replaceAll('%7E', '~')
      .replaceAll('*', '%2A');

  static String _amzDate(DateTime utc) {
    String two(int n) => n.toString().padLeft(2, '0');
    return '${utc.year}${two(utc.month)}${two(utc.day)}'
        'T${two(utc.hour)}${two(utc.minute)}${two(utc.second)}Z';
  }

  static String? _xmlTag(String xml, String tag) {
    final match = RegExp('<$tag>(.*?)</$tag>', dotAll: true).firstMatch(xml);
    if (match == null) return null;
    return match
        .group(1)!
        .replaceAll('&amp;', '&')
        .replaceAll('&lt;', '<')
        .replaceAll('&gt;', '>')
        .replaceAll('&quot;', '"')
        .replaceAll('&apos;', "'");
  }
}

class StudioRepoException implements Exception {
  StudioRepoException(this.message);

  final String message;

  @override
  String toString() => message;
}
