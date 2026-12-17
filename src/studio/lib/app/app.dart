import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../data/product_repository.dart';
import '../data/recent_visits.dart';
import '../data/workspace_repository.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import 'router.dart';

class QtCloudApp extends StatefulWidget {
  const QtCloudApp({
    super.key,
    this.workspaceRepository,
    this.productRepository,
    this.urlOpener,
  });

  final WorkspaceRepository? workspaceRepository;
  final ProductRepository? productRepository;
  final UrlOpener? urlOpener;

  @override
  State<QtCloudApp> createState() => _QtCloudAppState();
}

class _QtCloudAppState extends State<QtCloudApp> {
  late final WorkspaceRepository _workspaceRepository =
      widget.workspaceRepository ?? MockWorkspaceRepository();
  late final ProductRepository _productRepository =
      widget.productRepository ?? MockProductRepository();
  late final UrlOpener _urlOpener = widget.urlOpener ?? openUrl;
  final RecentVisitsController _recentVisits = RecentVisitsController();
  late final GoRouter _router = createRouter(
    workspaceRepository: _workspaceRepository,
    productRepository: _productRepository,
    recentVisits: _recentVisits,
    openUrl: _urlOpener,
  );

  @override
  void dispose() {
    _router.dispose();
    _recentVisits.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: '量潮云工作台',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.lightTheme,
      routerConfig: _router,
    );
  }
}
