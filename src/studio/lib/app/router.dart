import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../data/organization_repository.dart';
import '../data/product_repository.dart';
import '../data/project_repository.dart';
import '../open_url.dart';
import '../pages/organization_overview_page.dart';
import '../pages/organization_select_page.dart';
import '../pages/product_detail_page.dart';
import '../pages/products_page.dart';
import '../pages/project_categories_page.dart';
import '../pages/project_form_page.dart';
import '../pages/project_overview_page.dart';
import '../pages/project_resources_page.dart';
import '../pages/projects_page.dart';
import '../pages/resource_editor_page.dart';
import '../pages/settings_page.dart';
import '../pages/startup_gate_page.dart';
import '../widgets/state_views.dart';
import 'routes.dart';
import 'shell.dart';

GoRouter createRouter({
  required OrganizationRepository organizationRepository,
  required ProjectRepository projectRepository,
  required ProductRepository productRepository,
  required UrlOpener openUrl,
  required VoidCallback onLogout,
}) {
  return GoRouter(
    initialLocation: AppRoutes.home,
    routes: [
      GoRoute(
        path: AppRoutes.home,
        builder: (context, state) =>
            StartupGatePage(organizationRepository: organizationRepository),
      ),
      GoRoute(
        path: AppRoutes.organizations,
        builder: (context, state) => OrganizationSelectPage(
          organizationRepository: organizationRepository,
          openUrl: openUrl,
          onLogout: onLogout,
        ),
      ),
      ShellRoute(
        builder: (context, state, child) {
          final organizationId = state.pathParameters['organization'] ?? '';
          return AppShell(
            organizationId: organizationId,
            currentPath: state.uri.path,
            organizationRepository: organizationRepository,
            openUrl: openUrl,
            onLogout: onLogout,
            child: child,
          );
        },
        routes: [
          GoRoute(
            path: '/organizations/:organization/overview',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              return OrganizationOverviewPage(
                organizationId: organizationId,
                organizationRepository: organizationRepository,
                projectRepository: projectRepository,
                productRepository: productRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/projects',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              return ProjectsPage(
                organizationId: organizationId,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/projects/new',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              return ProjectFormPage(
                organizationId: organizationId,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/projects/:project',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final projectName = state.pathParameters['project']!;
              return ProjectOverviewPage(
                organizationId: organizationId,
                projectName: projectName,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/projects/:project/categories',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final projectName = state.pathParameters['project']!;
              return ProjectCategoriesPage(
                organizationId: organizationId,
                projectName: projectName,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/projects/:project/resources',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final projectName = state.pathParameters['project']!;
              final category = state.uri.queryParameters['category'];
              return ProjectResourcesPage(
                organizationId: organizationId,
                projectName: projectName,
                initialCategory: category,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path:
                '/organizations/:organization/projects/:project/resources/new',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final projectName = state.pathParameters['project']!;
              final category = state.uri.queryParameters['category'] ?? '';
              return ResourceEditorPage(
                organizationId: organizationId,
                projectName: projectName,
                categoryName: category,
                resourceName: null,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path:
                '/organizations/:organization/projects/:project/resources/:resource/edit',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final projectName = state.pathParameters['project']!;
              final resourceName = state.pathParameters['resource']!;
              final category = state.uri.queryParameters['category'] ?? '';
              return ResourceEditorPage(
                organizationId: organizationId,
                projectName: projectName,
                categoryName: category,
                resourceName: resourceName,
                projectRepository: projectRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/products',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              return ProductsPage(
                organizationId: organizationId,
                productRepository: productRepository,
              );
            },
          ),

          GoRoute(
            path: '/organizations/:organization/products/:product',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              final productId = state.pathParameters['product']!;
              return ProductDetailPage(
                organizationId: organizationId,
                productId: productId,
                productRepository: productRepository,
              );
            },
          ),
          GoRoute(
            path: '/organizations/:organization/settings',
            builder: (context, state) {
              final organizationId = state.pathParameters['organization']!;
              return SettingsPage(
                organizationId: organizationId,
                organizationRepository: organizationRepository,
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
        message: '找不到地址 ${state.uri.path}，请从组织列表重新进入。',
        actionLabel: '返回组织列表',
        onAction: () => context.go(AppRoutes.organizations),
      ),
    ),
  );
}
