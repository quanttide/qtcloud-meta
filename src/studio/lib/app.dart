import 'package:flutter/material.dart';

import 'pages/instances_page.dart';
import 'pages/ontology_page.dart';
import 'pages/overview_page.dart';
import 'repo.dart';

class StudioApp extends StatelessWidget {
  const StudioApp({super.key, required this.repo});

  final StudioRepo repo;

  @override
  Widget build(BuildContext context) {
    return MaterialApp(
      title: 'MDM 工作台',
      debugShowCheckedModeBanner: false,
      theme: ThemeData(
        colorScheme: ColorScheme.fromSeed(seedColor: const Color(0xFF1677FF)),
        useMaterial3: true,
      ),
      home: StudioHome(repo: repo),
    );
  }
}

class StudioHome extends StatefulWidget {
  const StudioHome({super.key, required this.repo});

  final StudioRepo repo;

  @override
  State<StudioHome> createState() => _StudioHomeState();
}

class _StudioHomeState extends State<StudioHome> {
  int _index = 0;
  int _refreshTick = 0;
  String _domain = 'meta';

  // 每域默认看的实体 slug：meta 看范畴，pay 看商品。
  static const _domainSlugs = <String, String>{
    'meta': 'category',
    'pay': 'product',
  };

  String get _slug => _domainSlugs[_domain] ?? 'category';

  static const _destinations = <NavigationRailDestination>[
    NavigationRailDestination(
      icon: Icon(Icons.dashboard_outlined),
      selectedIcon: Icon(Icons.dashboard),
      label: Text('概览'),
    ),
    NavigationRailDestination(
      icon: Icon(Icons.inventory_2_outlined),
      selectedIcon: Icon(Icons.inventory_2),
      label: Text('实例'),
    ),
    NavigationRailDestination(
      icon: Icon(Icons.description_outlined),
      selectedIcon: Icon(Icons.description),
      label: Text('本体'),
    ),
  ];

  Widget _buildPage() {
    final key = ValueKey('page-$_index-$_refreshTick-$_domain');
    switch (_index) {
      case 0:
        return OverviewPage(
          key: key,
          repo: widget.repo,
          domain: _domain,
          slug: _slug,
        );
      case 1:
        return InstancesPage(
          key: key,
          repo: widget.repo,
          domain: _domain,
          slug: _slug,
        );
      default:
        return OntologyPage(
          key: key,
          repo: widget.repo,
          domain: _domain,
          slug: _slug,
        );
    }
  }

  @override
  Widget build(BuildContext context) {
    final theme = Theme.of(context);
    return Scaffold(
      body: SafeArea(
        child: Row(
          children: [
            NavigationRail(
              selectedIndex: _index,
              onDestinationSelected: (i) => setState(() {
                _index = i;
              }),
              labelType: NavigationRailLabelType.all,
              destinations: _destinations,
            ),
            const VerticalDivider(width: 1),
            Expanded(
              child: Column(
                children: [
                  Container(
                    color: theme.colorScheme.surfaceContainerLow,
                    padding: const EdgeInsets.symmetric(
                      horizontal: 20,
                      vertical: 12,
                    ),
                    child: Row(
                      children: [
                        Flexible(
                          child: Text(
                            'MDM 工作台',
                            style: theme.textTheme.titleMedium,
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        const SizedBox(width: 12),
                        Flexible(
                          child: Text(
                            '元云 · qtcloud-meta-provider · 只读',
                            style: theme.textTheme.bodySmall?.copyWith(
                              color: theme.colorScheme.onSurfaceVariant,
                            ),
                            overflow: TextOverflow.ellipsis,
                          ),
                        ),
                        const SizedBox(width: 12),
                        Text(
                          '域：',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                        DropdownButton<String>(
                          key: const ValueKey('domain-selector'),
                          value: _domain,
                          isDense: true,
                          onChanged: (value) {
                            if (value == null) return;
                            setState(() => _domain = value);
                          },
                          items: const [
                            DropdownMenuItem(
                                value: 'meta', child: Text('meta')),
                            DropdownMenuItem(value: 'pay', child: Text('pay')),
                          ],
                        ),
                        const SizedBox(width: 12),
                        Text(
                          '数据源：${widget.repo.label}',
                          style: theme.textTheme.bodySmall?.copyWith(
                            color: theme.colorScheme.onSurfaceVariant,
                          ),
                        ),
                        const SizedBox(width: 8),
                        OutlinedButton.icon(
                          key: const ValueKey('refresh-button'),
                          onPressed: () => setState(() => _refreshTick += 1),
                          icon: const Icon(Icons.refresh, size: 18),
                          label: const Text('刷新'),
                        ),
                      ],
                    ),
                  ),
                  const Divider(height: 1),
                  Expanded(child: _buildPage()),
                ],
              ),
            ),
          ],
        ),
      ),
    );
  }
}
