import 'dart:convert';

import 'package:flutter/material.dart';

import '../formats.dart';
import '../repo.dart';
import '../widgets/object_dialog.dart';

class OverviewPage extends StatefulWidget {
  const OverviewPage({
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
  State<OverviewPage> createState() => _OverviewPageState();
}

class _InboxItem {
  const _InboxItem({
    required this.key,
    required this.sourceSys,
    required this.sourceId,
    required this.syncedAt,
  });

  final String key;
  final String sourceSys;
  final String sourceId;
  final DateTime? syncedAt;

  String get name => key.split('/').last;
}

class _QuarantineItem {
  const _QuarantineItem({
    required this.key,
    required this.rule,
    required this.reason,
  });

  final String key;
  final String rule;
  final String reason;

  String get name => key.split('/').last;
}

class _OverviewData {
  const _OverviewData({
    required this.goldenCount,
    required this.mappingCount,
    required this.inboxCount,
    required this.quarantineCount,
    required this.recentGolden,
    required this.recentInbox,
    required this.recentQuarantine,
  });

  final int goldenCount;
  final int mappingCount;
  final int inboxCount;
  final int quarantineCount;
  final List<StudioObject> recentGolden;
  final List<_InboxItem> recentInbox;
  final List<_QuarantineItem> recentQuarantine;
}

class _OverviewPageState extends State<OverviewPage> {
  late final Future<_OverviewData> _future;

  @override
  void initState() {
    super.initState();
    _future = _load();
  }

  Future<_OverviewData> _load() async {
    final repo = widget.repo;
    final goldenAll =
        await repo.listObjects('${widget.domain}/golden/${widget.slug}/');
    final mappingAll = await repo.listObjects('${widget.domain}/mapping/');
    // inbox/ 是根下的待消费区，不属任何域（见 provider 对象布局）。
    final inboxAll = await repo.listObjects('inbox/');
    final quarantineAll =
        await repo.listObjects('${widget.domain}/quarantine/');

    // 黄金记录计数排除 index.json。
    final golden = goldenAll.where((o) => o.name != 'index.json').toList()
      ..sort((a, b) => _compareDesc(a.lastModified, b.lastModified));
    final quarantined = quarantineAll
        .where((o) => !o.key.endsWith('.error.json'))
        .toList()
      ..sort((a, b) => _compareDesc(a.lastModified, b.lastModified));
    final inbox = inboxAll.toList()
      ..sort((a, b) => _compareDesc(a.lastModified, b.lastModified));

    final recentGolden = golden.take(5).toList();

    final recentInbox = <_InboxItem>[];
    for (final o in inbox.take(5)) {
      final raw = await repo.getObject(o.key);
      final data = _tryDecode(raw);
      recentInbox.add(_InboxItem(
        key: o.key,
        sourceSys: data?['source_sys']?.toString() ?? '—',
        sourceId: data?['source_id']?.toString() ?? '—',
        syncedAt: DateTime.tryParse(data?['synced_at']?.toString() ?? ''),
      ));
    }

    final recentQuarantine = <_QuarantineItem>[];
    for (final o in quarantined.take(5)) {
      final errorKey = o.key.endsWith('.json')
          ? '${o.key.substring(0, o.key.length - 5)}.error.json'
          : '${o.key}.error.json';
      final errorRaw = await repo.getObject(errorKey);
      final error = _tryDecode(errorRaw);
      recentQuarantine.add(_QuarantineItem(
        key: o.key,
        rule: error?['rule']?.toString() ?? '—',
        reason: error?['reason']?.toString() ?? '原因未知',
      ));
    }

    return _OverviewData(
      goldenCount: golden.length,
      mappingCount: mappingAll.length,
      inboxCount: inboxAll.length,
      quarantineCount: quarantined.length,
      recentGolden: recentGolden,
      recentInbox: recentInbox,
      recentQuarantine: recentQuarantine,
    );
  }

  static int _compareDesc(DateTime? a, DateTime? b) {
    if (a == null && b == null) return 0;
    if (a == null) return 1;
    if (b == null) return -1;
    return b.compareTo(a);
  }

  static Map<String, dynamic>? _tryDecode(String? raw) {
    if (raw == null) return null;
    try {
      final decoded = jsonDecode(raw);
      if (decoded is Map<String, dynamic>) return decoded;
    } catch (_) {
      // 原文不是合法 JSON 时不阻断概览渲染。
    }
    return null;
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return FutureBuilder<_OverviewData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done) {
          return const Center(child: CircularProgressIndicator());
        }
        if (snapshot.hasError) {
          return Padding(
            padding: const EdgeInsets.all(20),
            child: SelectableText('读取失败：${snapshot.error}'),
          );
        }
        final data = snapshot.data!;
        return SingleChildScrollView(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text('概览', style: theme.textTheme.titleLarge),
              const SizedBox(height: 16),
              Wrap(
                spacing: 12,
                runSpacing: 12,
                children: [
                  _CountCard(
                    label: '黄金记录',
                    value: data.goldenCount,
                    valueKey: const ValueKey('count-golden'),
                  ),
                  _CountCard(
                    label: '映射对象',
                    value: data.mappingCount,
                    valueKey: const ValueKey('count-mapping'),
                  ),
                  _CountCard(
                    label: 'Inbox 待处理',
                    value: data.inboxCount,
                    valueKey: const ValueKey('count-inbox'),
                  ),
                  _CountCard(
                    label: '隔离区',
                    value: data.quarantineCount,
                    valueKey: const ValueKey('count-quarantine'),
                  ),
                ],
              ),
              const SizedBox(height: 8),
              Text(
                '计数来自对象列举（ListObjects），非实时。',
                style: theme.textTheme.bodySmall
                    ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
              ),
              const SizedBox(height: 24),
              _SectionTitle(
                '最近黄金记录（List ${widget.domain}/golden/${widget.slug}/）',
              ),
              if (data.recentGolden.isEmpty)
                const _EmptyHint('暂无黄金记录')
              else
                ...data.recentGolden.map((o) => _ObjectRow(
                      title: o.name,
                      subtitle: formatIso(o.lastModified),
                      onView: () =>
                          showObjectDialog(context, widget.repo, o.key),
                    )),
              const SizedBox(height: 24),
              _SectionTitle('待处理 Inbox（最多 5 条）'),
              if (data.recentInbox.isEmpty)
                const _EmptyHint('暂无待处理对象')
              else
                ...data.recentInbox.map((item) => _ObjectRow(
                      title: item.name,
                      subtitle: '${item.sourceSys}:${item.sourceId}'
                          ' · 等待 ${formatWaiting(item.syncedAt)}',
                      onView: () =>
                          showObjectDialog(context, widget.repo, item.key),
                    )),
              const SizedBox(height: 24),
              _SectionTitle('隔离区（最多 5 条）'),
              if (data.recentQuarantine.isEmpty)
                const _EmptyHint('暂无隔离对象')
              else
                ...data.recentQuarantine.map((item) => _ObjectRow(
                      title: item.name,
                      subtitle: '${item.rule}: ${item.reason}',
                      onView: () =>
                          showObjectDialog(context, widget.repo, item.key),
                    )),
            ],
          ),
        );
      },
    );
  }
}

class _CountCard extends StatelessWidget {
  const _CountCard({
    required this.label,
    required this.value,
    required this.valueKey,
  });

  final String label;
  final int value;
  final Key valueKey;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return SizedBox(
      width: 150,
      child: Card(
        margin: EdgeInsets.zero,
        child: Padding(
          padding: const EdgeInsets.all(14),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                label,
                style: theme.textTheme.bodySmall
                    ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
              ),
              const SizedBox(height: 6),
              Text(
                '$value',
                key: valueKey,
                style: theme.textTheme.headlineSmall,
              ),
            ],
          ),
        ),
      ),
    );
  }
}

class _SectionTitle extends StatelessWidget {
  const _SectionTitle(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 8),
      child: Text(text, style: Theme.of(context).textTheme.titleMedium),
    );
  }
}

class _EmptyHint extends StatelessWidget {
  const _EmptyHint(this.text);

  final String text;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.symmetric(vertical: 8),
      child: Text(
        text,
        style: Theme.of(context)
            .textTheme
            .bodyMedium
            ?.copyWith(color: Theme.of(context).colorScheme.onSurfaceVariant),
      ),
    );
  }
}

class _ObjectRow extends StatelessWidget {
  const _ObjectRow({
    required this.title,
    required this.subtitle,
    required this.onView,
  });

  final String title;
  final String subtitle;
  final VoidCallback onView;

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Card(
      elevation: 0,
      color: theme.colorScheme.surfaceContainerLow,
      margin: const EdgeInsets.only(bottom: 6),
      child: ListTile(
        dense: true,
        title: Text(title, style: monoStyle),
        subtitle: Text(subtitle),
        trailing: TextButton(
          onPressed: onView,
          child: const Text('查看'),
        ),
      ),
    );
  }
}
