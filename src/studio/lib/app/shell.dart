import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../data/organization_repository.dart';
import '../data/repository_exception.dart';
import '../models/organization.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/app_header.dart';
import '../widgets/app_sidebar.dart';
import '../widgets/state_views.dart';
import 'routes.dart';

class _ShellData {
  const _ShellData({required this.organization, required this.organizations});

  final Organization organization;
  final List<Organization> organizations;
}

class AppShell extends StatefulWidget {
  const AppShell({
    super.key,
    required this.organizationId,
    required this.currentPath,
    required this.organizationRepository,
    required this.openUrl,
    required this.onLogout,
    required this.child,
  });

  final String organizationId;
  final String currentPath;
  final OrganizationRepository organizationRepository;
  final UrlOpener openUrl;
  final VoidCallback onLogout;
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
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.organizationRepository != widget.organizationRepository) {
      _future = _fetch();
    }
  }

  Future<_ShellData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.organizationRepository.findOrganization(widget.organizationId),
      widget.organizationRepository.listOrganizations(),
    ]);
    final organization = results[0] as Organization?;
    if (organization == null) {
      throw const RepositoryException('组织不存在');
    }
    return _ShellData(
      organization: organization,
      organizations: results[1] as List<Organization>,
    );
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
                  onLogout: widget.onLogout,
                ),
                const Expanded(child: AppLoadingView(message: '正在加载组织…')),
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
                  onLogout: widget.onLogout,
                ),
                Expanded(
                  child: AppErrorView(
                    title: '加载组织失败',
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
                  onLogout: widget.onLogout,
                ),
                const Expanded(child: AppLoadingView(message: '正在加载组织…')),
              ],
            ),
          );
        }
        return _buildShell(context, data);
      },
    );
  }

  Widget _buildShell(BuildContext context, _ShellData data) {
    return LayoutBuilder(
      builder: (context, constraints) {
        final narrow = constraints.maxWidth < 760;
        final sidebar = AppSidebar(
          organization: data.organization,
          currentPath: widget.currentPath,
          onNavigate: _navigate,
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
                onLogout: widget.onLogout,
                currentOrganization: data.organization,
                organizations: data.organizations,
                onSelectOrganization: (organization) =>
                    context.go(AppRoutes.overview(organization.id)),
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
