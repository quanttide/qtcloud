import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../data/product_repository.dart';
import '../data/recent_visits.dart';
import '../data/workspace_repository.dart';
import '../open_url.dart';
import '../pages/members_page.dart';
import '../pages/products_page.dart';
import '../pages/settings_page.dart';
import '../pages/startup_gate_page.dart';
import '../pages/workspace_overview_page.dart';
import '../pages/workspace_select_page.dart';
import '../widgets/state_views.dart';
import 'routes.dart';
import 'shell.dart';

GoRouter createRouter({
  required WorkspaceRepository workspaceRepository,
  required ProductRepository productRepository,
  required RecentVisitsController recentVisits,
  required UrlOpener openUrl,
}) {
  return GoRouter(
    initialLocation: AppRoutes.home,
    routes: [
      GoRoute(
        path: AppRoutes.home,
        builder: (context, state) =>
            StartupGatePage(workspaceRepository: workspaceRepository),
      ),
      GoRoute(
        path: AppRoutes.workspaces,
        builder: (context, state) => WorkspaceSelectPage(
          workspaceRepository: workspaceRepository,
          openUrl: openUrl,
        ),
      ),
      ShellRoute(
        builder: (context, state, child) {
          final tenantId = state.pathParameters['tenant'] ?? '';
          return AppShell(
            tenantId: tenantId,
            currentPath: state.uri.path,
            workspaceRepository: workspaceRepository,
            recentVisits: recentVisits,
            openUrl: openUrl,
            child: child,
          );
        },
        routes: [
          GoRoute(
            path: '/workspaces/:tenant/overview',
            builder: (context, state) {
              final tenantId = state.pathParameters['tenant']!;
              return WorkspaceOverviewPage(
                tenantId: tenantId,
                workspaceRepository: workspaceRepository,
                productRepository: productRepository,
                recentVisits: recentVisits,
                openUrl: openUrl,
              );
            },
          ),
          GoRoute(
            path: '/workspaces/:tenant/products',
            builder: (context, state) {
              final tenantId = state.pathParameters['tenant']!;
              return ProductsPage(
                tenantId: tenantId,
                workspaceRepository: workspaceRepository,
                productRepository: productRepository,
                recentVisits: recentVisits,
                openUrl: openUrl,
              );
            },
          ),
          GoRoute(
            path: '/workspaces/:tenant/members',
            builder: (context, state) {
              final tenantId = state.pathParameters['tenant']!;
              return MembersPage(
                tenantId: tenantId,
                workspaceRepository: workspaceRepository,
              );
            },
          ),
          GoRoute(
            path: '/workspaces/:tenant/settings',
            builder: (context, state) {
              final tenantId = state.pathParameters['tenant']!;
              return SettingsPage(
                tenantId: tenantId,
                workspaceRepository: workspaceRepository,
              );
            },
          ),
        ],
      ),
    ],
    errorBuilder: (context, state) => Scaffold(
      body: AppEmptyView(
        icon: Icons.error_outline,
        title: '页面不存在',
        message: '找不到地址 ${state.uri.path}，请从工作空间列表重新进入。',
        actionLabel: '返回工作空间列表',
        onAction: () => context.go(AppRoutes.workspaces),
      ),
    ),
  );
}
