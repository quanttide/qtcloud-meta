import 'package:flutter/material.dart';

import '../repo.dart';
import '../widgets/object_dialog.dart';

class OntologyPage extends StatefulWidget {
  const OntologyPage({
    super.key,
    required this.repo,
    this.domain = 'meta',
    this.slug = 'category',
  });

  final StudioRepo repo;

  /// 域：对象键首段（`{domain}/…`）。
  final String domain;

  /// 实体 slug：本体按 `{domain}/ontology/{slug}.yaml` 分片。
  final String slug;

  @override
  State<OntologyPage> createState() => _OntologyPageState();
}

class _OntologyPageState extends State<OntologyPage> {
  String get ontologyKey => '${widget.domain}/ontology/${widget.slug}.yaml';

  late final Future<String?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.repo.getObject(ontologyKey);
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return SingleChildScrollView(
      padding: const EdgeInsets.all(20),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('本体', style: theme.textTheme.titleLarge),
          const SizedBox(height: 12),
          Text('文件：$ontologyKey', style: theme.textTheme.bodyMedium),
          const SizedBox(height: 16),
          FutureBuilder<String?>(
            future: _future,
            builder: (context, snapshot) {
              if (snapshot.connectionState != ConnectionState.done) {
                return const Center(child: CircularProgressIndicator());
              }
              if (snapshot.hasError) {
                return SelectableText('读取失败：${snapshot.error}');
              }
              final raw = snapshot.data;
              if (raw == null) {
                return Text(
                  '本体文件缺失',
                  key: const ValueKey('ontology-missing'),
                  style: theme.textTheme.bodyLarge,
                );
              }
              return Card(
                elevation: 0,
                color: theme.colorScheme.surfaceContainerLow,
                margin: EdgeInsets.zero,
                child: Padding(
                  padding: const EdgeInsets.all(16),
                  child: SizedBox(
                    width: double.infinity,
                    child: SelectableText(
                      raw,
                      key: const ValueKey('ontology-raw'),
                      style: monoStyle,
                    ),
                  ),
                ),
              );
            },
          ),
          const SizedBox(height: 16),
          Text(
            '说明：本体由人工维护；工作台只读，不提供编辑。',
            style: theme.textTheme.bodySmall
                ?.copyWith(color: theme.colorScheme.onSurfaceVariant),
          ),
        ],
      ),
    );
  }
}
