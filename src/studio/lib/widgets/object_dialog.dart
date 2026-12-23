import 'package:flutter/material.dart';

import '../repo.dart';

const TextStyle monoStyle = TextStyle(
  fontFamily: 'monospace',
  fontSize: 13,
  height: 1.45,
);

/// 只读查看对象原始 JSON / YAML 原文。
Future<void> showObjectDialog(
  BuildContext context,
  StudioRepo repo,
  String key,
) {
  return showDialog<void>(
    context: context,
    builder: (_) => ObjectViewerDialog(repo: repo, objectKey: key),
  );
}

class ObjectViewerDialog extends StatefulWidget {
  const ObjectViewerDialog({
    super.key,
    required this.repo,
    required this.objectKey,
  });

  final StudioRepo repo;
  final String objectKey;

  @override
  State<ObjectViewerDialog> createState() => _ObjectViewerDialogState();
}

class _ObjectViewerDialogState extends State<ObjectViewerDialog> {
  late final Future<String?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.repo.getObject(widget.objectKey);
  }

  @override
  Widget build(BuildContext context) {
    return AlertDialog(
      title: Text(widget.objectKey),
      content: SizedBox(
        width: 640,
        height: 360,
        child: FutureBuilder<String?>(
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
              return const SelectableText('对象不存在');
            }
            return SingleChildScrollView(
              child: SelectableText(raw, style: monoStyle),
            );
          },
        ),
      ),
      actions: [
        TextButton(
          onPressed: () => Navigator.of(context).pop(),
          child: const Text('关闭'),
        ),
      ],
    );
  }
}
