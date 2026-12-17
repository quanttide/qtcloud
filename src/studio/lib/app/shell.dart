import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../data/recent_visits.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/product.dart';
import '../models/tenant.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/app_header.dart';
import '../widgets/app_sidebar.dart';
import '../widgets/state_views.dart';
import 'routes.dart';

class _ShellData {
  const _ShellData({required this.tenant, required this.tenants});

  final Tenant tenant;
  final List<Tenant> tenants;
}

class AppShell extends StatefulWidget {
  const AppShell({
    super.key,
    required this.tenantId,
    required this.currentPath,
    required this.workspaceRepository,
    required this.recentVisits,
    required this.openUrl,
    required this.child,
  });

  final String tenantId;
  final String currentPath;
  final WorkspaceRepository workspaceRepository;
  final RecentVisitsController recentVisits;
  final UrlOpener openUrl;
  final Widget child;

  @override
  State<AppShell> createState() => _AppShellState();
}

class _AppShellState extends State<AppShell> {
  final GlobalKey<ScaffoldState> _scaffoldKey = GlobalKey<ScaffoldState>();
  late Future<_ShellData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant AppShell oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tenantId != widget.tenantId ||
        oldWidget.workspaceRepository != widget.workspaceRepository) {
      _future = _fetch();
    }
  }

  Future<_ShellData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.workspaceRepository.findTenant(widget.tenantId),
      widget.workspaceRepository.listTenants(),
    ]);
    final tenant = results[0] as Tenant?;
    if (tenant == null) {
      throw const RepositoryException('工作空间不存在');
    }
    return _ShellData(tenant: tenant, tenants: results[1] as List<Tenant>);
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  void _navigate(String location) {
    final scaffold = _scaffoldKey.currentState;
    if (scaffold != null && scaffold.isDrawerOpen) {
      scaffold.closeDrawer();
    }
    context.go(location);
  }

  void _openRecent(Product product) {
    final url = product.url;
    if (!product.isLive || url == null || url.isEmpty) {
      return;
    }
    widget.openUrl(url);
    ScaffoldMessenger.of(
      context,
    ).showSnackBar(SnackBar(content: Text('已在新标签页打开 ${product.name}')));
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_ShellData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return Scaffold(
            body: Column(
              children: [
                AppHeader(
                  onGoHome: () => context.go(AppRoutes.home),
                  openUrl: widget.openUrl,
                ),
                const Expanded(child: AppLoadingView(message: '正在加载工作空间…')),
              ],
            ),
          );
        }
        if (snapshot.hasError) {
          return Scaffold(
            body: Column(
              children: [
                AppHeader(
                  onGoHome: () => context.go(AppRoutes.home),
                  openUrl: widget.openUrl,
                ),
                Expanded(
                  child: AppErrorView(
                    title: '加载工作空间失败',
                    message: repositoryErrorMessage(snapshot.error),
                    onRetry: _reload,
                  ),
                ),
              ],
            ),
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return Scaffold(
            body: Column(
              children: [
                AppHeader(
                  onGoHome: () => context.go(AppRoutes.home),
                  openUrl: widget.openUrl,
                ),
                const Expanded(child: AppLoadingView(message: '正在加载工作空间…')),
              ],
            ),
          );
        }
        return _buildShell(context, data);
      },
    );
  }

  Widget _buildShell(BuildContext context, _ShellData data) {
    final isDemo = widget.workspaceRepository.isDemoData;
    return LayoutBuilder(
      builder: (context, constraints) {
        final narrow = constraints.maxWidth < 760;
        final sidebar = AppSidebar(
          tenant: data.tenant,
          currentPath: widget.currentPath,
          recentVisits: widget.recentVisits,
          onNavigate: _navigate,
          onOpenProduct: _openRecent,
          isDemoData: isDemo,
        );
        return Scaffold(
          key: _scaffoldKey,
          drawer: narrow
              ? Drawer(
                  width: AppDimensions.sidebarWidth,
                  child: SafeArea(child: sidebar),
                )
              : null,
          body: Column(
            children: [
              AppHeader(
                onGoHome: () => context.go(AppRoutes.home),
                openUrl: widget.openUrl,
                currentTenant: data.tenant,
                tenants: data.tenants,
                onSelectTenant: (tenant) =>
                    context.go(AppRoutes.overview(tenant.id)),
                leading: narrow
                    ? Builder(
                        builder: (headerContext) => IconButton(
                          tooltip: '打开导航',
                          icon: const Icon(Icons.menu),
                          onPressed: () =>
                              Scaffold.of(headerContext).openDrawer(),
                        ),
                      )
                    : null,
              ),
              Expanded(
                child: Row(
                  children: [
                    if (!narrow) sidebar,
                    if (!narrow) const VerticalDivider(width: 1),
                    Expanded(child: widget.child),
                  ],
                ),
              ),
            ],
          ),
        );
      },
    );
  }
}
