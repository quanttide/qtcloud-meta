import 'package:flutter/material.dart';
import 'package:flutter_test/flutter_test.dart';

import 'package:qtcloud_meta_studio/app.dart';
import 'package:qtcloud_meta_studio/repo.dart';
import 'package:qtcloud_meta_studio/sample_data.dart';

Future<void> _pumpStudio(WidgetTester tester, {StudioRepo? repo}) async {
  await tester.pumpWidget(
    StudioApp(key: UniqueKey(), repo: repo ?? SampleStudioRepo()),
  );
  await tester.pumpAndSettle();
}

Future<void> _goTo(WidgetTester tester, String label) async {
  final railLabel = find.descendant(
    of: find.byType(NavigationRail),
    matching: find.text(label),
  );
  await tester.tap(railLabel);
  await tester.pumpAndSettle();
}

void main() {
  testWidgets('三页导航都能渲染', (tester) async {
    await _pumpStudio(tester);

    // 概览
    expect(find.text('概览'), findsWidgets);
    expect(
      find.text('最近黄金记录（List meta/golden/category/）'),
      findsOneWidget,
    );
    expect(find.byKey(const ValueKey('count-golden')), findsOneWidget);

    // 实例
    await _goTo(tester, '实例');
    expect(find.byKey(const ValueKey('instance-search-field')), findsOneWidget);
    expect(find.text('查询结果'), findsOneWidget);
    expect(
      find.text('黄金记录列表（List meta/golden/category/）'),
      findsOneWidget,
    );

    // 本体
    await _goTo(tester, '本体');
    expect(find.text('文件：meta/ontology/category.yaml'), findsOneWidget);
    expect(find.byKey(const ValueKey('ontology-raw')), findsOneWidget);
    expect(find.text('说明：本体由人工维护；工作台只读，不提供编辑。'), findsOneWidget);
  });

  testWidgets('域选择切到 pay，三页读面跟着变', (tester) async {
    await _pumpStudio(tester);
    String countOf(String key) =>
        tester.widget<Text>(find.byKey(ValueKey(key))).data!;

    // 默认 meta 域
    expect(countOf('count-golden'), '5');

    await tester.tap(find.byKey(const ValueKey('domain-selector')));
    await tester.pumpAndSettle();
    await tester.tap(find.text('pay').last);
    await tester.pumpAndSettle();

    // pay 域默认看 product slug，样件 3 条商品记录 + 1 条映射。
    expect(
      find.text('最近黄金记录（List pay/golden/product/）'),
      findsOneWidget,
    );
    expect(countOf('count-golden'), '3');
    expect(countOf('count-mapping'), '1');

    await _goTo(tester, '实例');
    expect(
      find.text('黄金记录列表（List pay/golden/product/）'),
      findsOneWidget,
    );

    await _goTo(tester, '本体');
    expect(find.text('文件：pay/ontology/product.yaml'), findsOneWidget);
    final raw = tester.widget<SelectableText>(
      find.byKey(const ValueKey('ontology-raw')),
    );
    expect(raw.data, contains('slug: product'));
    expect(raw.data, contains('domain: pay'));
  });

  testWidgets('概览计数从 repo 取数且标出非实时', (tester) async {
    await _pumpStudio(tester);

    // 默认样例：5 条范畴黄金记录、3 条映射、1 条 inbox、1 条隔离。
    String countOf(String key) =>
        tester.widget<Text>(find.byKey(ValueKey(key))).data!;
    expect(countOf('count-golden'), '5');
    expect(countOf('count-mapping'), '3');
    expect(countOf('count-inbox'), '1');
    expect(countOf('count-quarantine'), '1');
    expect(find.text('计数来自对象列举（ListObjects），非实时。'), findsOneWidget);

    // 换一份自定义 repo，计数随 repo 变，确认不是写死的。
    final now = DateTime.utc(2026, 12, 24, 10);
    final custom = SampleStudioRepo(objects: {
      'meta/golden/category/index.json': SampleEntry('{}', now),
      'meta/golden/category/MDM-F-000001.json': SampleEntry('{}', now),
      'meta/golden/category/MDM-F-000002.json': SampleEntry('{}', now),
      'meta/mapping/gallery/Report.json': SampleEntry('{}', now),
      'inbox/a.json': SampleEntry('{}', now),
      'meta/quarantine/b.json': SampleEntry('{}', now),
      'meta/quarantine/b.error.json': SampleEntry('{}', now),
    });
    await _pumpStudio(tester, repo: custom);
    expect(countOf('count-golden'), '2');
    expect(countOf('count-mapping'), '1');
    expect(countOf('count-inbox'), '1');
    expect(countOf('count-quarantine'), '1');
  });

  testWidgets('实例页按 mdm_id 搜索命中一条', (tester) async {
    await _pumpStudio(tester);
    await _goTo(tester, '实例');

    await tester.enterText(
      find.byKey(const ValueKey('instance-search-field')),
      'MDM-F-000001',
    );
    await tester.tap(find.byKey(const ValueKey('instance-search-button')));
    await tester.pumpAndSettle();

    final result = tester.widget<SelectableText>(
      find.byKey(const ValueKey('search-result')),
    );
    expect(result.data, contains('"mdm_id": "MDM-F-000001"'));
    expect(result.data, contains('Report'));
    expect(find.byKey(const ValueKey('not-found')), findsNothing);
  });

  testWidgets('实例页按识别字段 name 与 source_sys:source_id 搜索命中', (tester) async {
    await _pumpStudio(tester);
    await _goTo(tester, '实例');

    // name → golden/category/index.json → mdm_id
    await tester.enterText(
      find.byKey(const ValueKey('instance-search-field')),
      'Journal',
    );
    await tester.tap(find.byKey(const ValueKey('instance-search-button')));
    await tester.pumpAndSettle();
    var result = tester.widget<SelectableText>(
      find.byKey(const ValueKey('search-result')),
    );
    expect(result.data, contains('MDM-F-000002'));
    expect(result.data, contains('日志'));

    // gallery:Report → mapping/gallery/Report.json → mdm_id
    await tester.enterText(
      find.byKey(const ValueKey('instance-search-field')),
      'gallery:Report',
    );
    await tester.tap(find.byKey(const ValueKey('instance-search-button')));
    await tester.pumpAndSettle();
    result = tester.widget<SelectableText>(
      find.byKey(const ValueKey('search-result')),
    );
    expect(result.data, contains('MDM-F-000001'));

    // 未命中显示“未找到”，不报错
    await tester.enterText(
      find.byKey(const ValueKey('instance-search-field')),
      'MDM-F-999999',
    );
    await tester.tap(find.byKey(const ValueKey('instance-search-button')));
    await tester.pumpAndSettle();
    expect(find.byKey(const ValueKey('not-found')), findsOneWidget);
    expect(find.text('未找到'), findsOneWidget);
  });

  testWidgets('本体页展示 ontology/category.yaml 原文', (tester) async {
    await _pumpStudio(tester);
    await _goTo(tester, '本体');

    final raw = tester.widget<SelectableText>(
      find.byKey(const ValueKey('ontology-raw')),
    );
    expect(raw.data, contains('domain: meta'));
    expect(raw.data, contains('slug: category'));
    expect(raw.data, contains('entity: 范畴'));
    expect(raw.data, contains('identity: {by: name, on_conflict: quarantine}'));
    expect(raw.data, contains('label 不可为空'));
  });

  testWidgets('本体缺失时显示“本体文件缺失”', (tester) async {
    final repo = SampleStudioRepo(objects: {
      'meta/golden/category/index.json': SampleEntry('{}', DateTime.utc(2026)),
    });
    await _pumpStudio(tester, repo: repo);
    await _goTo(tester, '本体');
    expect(find.byKey(const ValueKey('ontology-missing')), findsOneWidget);
    expect(find.text('本体文件缺失'), findsOneWidget);
  });

  testWidgets('概览点击查看打开只读对象对话框', (tester) async {
    await _pumpStudio(tester);
    await tester.tap(find.text('查看').first);
    await tester.pumpAndSettle();
    expect(find.byType(AlertDialog), findsOneWidget);
    expect(find.text('关闭'), findsOneWidget);
  });
}
