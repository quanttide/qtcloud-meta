import 'dart:convert';

import 'package:flutter/material.dart';

import '../formats.dart';
import '../repo.dart';
import '../widgets/object_dialog.dart';

class InstancesPage extends StatefulWidget {
  const InstancesPage({
    super.key,
    required this.repo,
    this.domain = 'meta',
    this.slug = 'category',
  });

  final StudioRepo repo;

  /// 域：对象键首段（`{domain}/…`）。
  final String domain;

  /// 实体 slug：黄金记录按 `{domain}/golden/{slug}/` 分片。
  final String slug;

  @override
  State<InstancesPage> createState() => _InstancesPageState();
}

class _InstancesPageState extends State<InstancesPage> {
  final TextEditingController _controller = TextEditingController();

  List<StudioObject> _records = const [];
  bool _loadingList = true;
  String? _listError;
  int _visible = 10;

  String? _query;
  String? _resultRaw;
  bool _notFound = false;
  String? _searchError;
  bool _searching = false;

  @override
  void initState() {
    super.initState();
    _loadList();
  }

  @override
  void dispose() {
    _controller.dispose();
    super.dispose();
  }

  Future<void> _loadList() async {
    setState(() {
      _loadingList = true;
      _listError = null;
    });
    try {
      final all = await widget.repo
          .listObjects('${widget.domain}/golden/${widget.slug}/');
      final records = all.where((o) => o.name != 'index.json').toList()
        ..sort((a, b) {
          final am = a.lastModified;
          final bm = b.lastModified;
          if (am == null && bm == null) return 0;
          if (am == null) return 1;
          if (bm == null) return -1;
          return bm.compareTo(am);
        });
      if (!mounted) return;
      setState(() {
        _records = records;
        _loadingList = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _listError = '$e';
        _loadingList = false;
      });
    }
  }

  Future<void> _search() async {
    final input = _controller.text.trim();
    if (input.isEmpty) return;
    setState(() {
      _searching = true;
      _query = input;
      _resultRaw = null;
      _notFound = false;
      _searchError = null;
    });
    try {
      final repo = widget.repo;
      final goldenPrefix = '${widget.domain}/golden/${widget.slug}/';
      String? resultKey;

      if (input.startsWith('MDM-')) {
        // MDM-F-000001 → GET golden/{slug}/MDM-F-000001.json
        resultKey = '$goldenPrefix$input.json';
      } else if (input.contains(':')) {
        // gallery:Report → GET mapping/gallery/Report.json → mdm_id → GET 黄金记录
        final idx = input.indexOf(':');
        final sys = input.substring(0, idx).trim();
        final id = input.substring(idx + 1).trim();
        if (sys.isNotEmpty && id.isNotEmpty) {
          final mapRaw =
              await repo.getObject('${widget.domain}/mapping/$sys/$id.json');
          final map = _tryDecode(mapRaw);
          final mdmId = map?['mdm_id']?.toString();
          if (mdmId != null && mdmId.isNotEmpty) {
            resultKey = '$goldenPrefix$mdmId.json';
          }
        }
      } else {
        // 识别字段 name（范畴）→ GET golden/{slug}/index.json → mdm_id → GET 黄金记录
        final indexRaw = await repo.getObject('${goldenPrefix}index.json');
        final index = _tryDecode(indexRaw);
        final mdmId = index?[input]?.toString();
        if (mdmId != null && mdmId.isNotEmpty) {
          resultKey = '$goldenPrefix$mdmId.json';
        }
      }

      String? raw;
      if (resultKey != null) {
        raw = await repo.getObject(resultKey);
      }
      if (!mounted) return;
      setState(() {
        _resultRaw = raw;
        _notFound = raw == null;
        _searching = false;
      });
    } catch (e) {
      if (!mounted) return;
      setState(() {
        _searchError = '$e';
        _searching = false;
      });
    }
  }

  static Map<String, dynamic>? _tryDecode(String? raw) {
    if (raw == null) return null;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is Map<String, dynamic>) return decoded;
    } catch (_) {
      // 非法 JSON 当作未命中。
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    final visible = _records.take(_visible).toList();
    final hasMore = _records.length > _visible;

    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('实例', style: theme.textTheme.titleLarge),
          const SizedBox(height: 16),
          Row(
            children: [
              Expanded(
                child: TextField(
                  controller: _controller,
                  key: const ValueKey('instance-search-field'),
                  decoration: const InputDecoration(
                    labelText: '查询',
                    hintText: 'MDM-F-000001 / Report / gallery:Report',
                    border: OutlineInputBorder(),
                    isDense: true,
                  ),
                  onSubmitted: (_) => _search(),
                ),
              ),
              const SizedBox(width: 12),
              FilledButton(
                key: const ValueKey('instance-search-button'),
                onPressed: _searching ? null : _search,
                child: const Text('查询'),
              ),
            ],
          ),
          const SizedBox(height: 6),
          Text(
            '提示：支持 mdm_id、识别字段 name、source_sys:source_id',
            style: theme.textTheme.bodySmall
                ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
          ),
          const SizedBox(height: 20),
          Text('查询结果', style: theme.textTheme.titleMedium),
          const SizedBox(height: 8),
          if (_query != null)
            Card(
              elevation: 0,
              color: theme.colorScheme.surfaceContainerLow,
              margin: EdgeInsets.zero,
              child: Padding(
                padding: const EdgeInsets.all(14),
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      '输入：$_query',
                      style: theme.textTheme.bodySmall
                          ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
                    ),
                    const SizedBox(height: 8),
                    if (_searching) const LinearProgressIndicator(),
                    if (_searchError != null)
                      SelectableText('读取失败：$_searchError'),
                    if (!_searching && _searchError == null && _notFound)
                      const SelectableText('未找到', key: ValueKey('not-found')),
                    if (_resultRaw != null)
                      SelectableText(
                        _resultRaw!,
                        key: const ValueKey('search-result'),
                        style: monoStyle,
                      ),
                  ],
                ),
              ),
            )
          else
            Text(
              '输入后点击查询',
              style: theme.textTheme.bodyMedium
                  ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
            ),
          const SizedBox(height: 24),
          Row(
            children: [
              Expanded(
                child: Text(
                  '黄金记录列表（List ${widget.domain}/golden/${widget.slug}/）',
                  style: theme.textTheme.titleMedium,
                ),
              ),
              if (hasMore)
                TextButton(
                  key: const ValueKey('load-more-button'),
                  onPressed: () => setState(() => _visible += 10),
                  child: const Text('加载更多'),
                ),
            ],
          ),
          const SizedBox(height: 8),
          if (_loadingList)
            const Center(child: CircularProgressIndicator())
          else if (_listError != null)
            SelectableText('读取失败：$_listError')
          else if (visible.isEmpty)
            Text(
              '暂无黄金记录',
              style: theme.textTheme.bodyMedium
                  ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
            )
          else
            ...visible.map((o) => Card(
                  elevation: 0,
                  color: theme.colorScheme.surfaceContainerLow,
                  margin: const EdgeInsets.only(bottom: 6),
                  child: ListTile(
                    dense: true,
                    title: Text(o.name, style: monoStyle),
                    subtitle:
                        Text('LastModified ${formatDate(o.lastModified)}'),
                    trailing: TextButton(
                      onPressed: () =>
                          showObjectDialog(context, widget.repo, o.key),
                      child: const Text('查看'),
                    ),
                  ),
                )),
        ],
      ),
    );
  }
}
