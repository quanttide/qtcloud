import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/tenant.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/app_header.dart';
import '../widgets/badges.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/state_views.dart';

class WorkspaceSelectPage extends StatefulWidget {
  const WorkspaceSelectPage({
    super.key,
    required this.workspaceRepository,
    required this.openUrl,
  });

  final WorkspaceRepository workspaceRepository;
  final UrlOpener openUrl;

  @override
  State<WorkspaceSelectPage> createState() => _WorkspaceSelectPageState();
}

class _WorkspaceSelectPageState extends State<WorkspaceSelectPage> {
  late Future<List<Tenant>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.workspaceRepository.listTenants();
  }

  void _reload() {
    setState(() {
      _future = widget.workspaceRepository.listTenants();
    });
  }

  @override
  Widget build(BuildContext context) {
    return Scaffold(
      body: Column(
        children: [
          AppHeader(
            onGoHome: () => context.go(AppRoutes.home),
            openUrl: widget.openUrl,
          ),
          Expanded(
            child: FutureBuilder<List<Tenant>>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done &&
                    !snapshot.hasError) {
                  return const AppLoadingView(message: '正在加载工作空间…');
                }
                if (snapshot.hasError) {
                  return AppErrorView(
                    title: '加载工作空间失败',
                    message: repositoryErrorMessage(snapshot.error),
                    onRetry: _reload,
                  );
                }
                final tenants = snapshot.data ?? const <Tenant>[];
                if (tenants.isEmpty) {
                  return Column(
                    children: [
                      if (widget.workspaceRepository.isDemoData)
                        const Padding(
                          padding: EdgeInsets.fromLTRB(24, 24, 24, 0),
                          child: DemoDataBanner(visible: true),
                        ),
                      Expanded(
                        child: AppEmptyView(
                          icon: Icons.workspaces_outline,
                          title: '没有可访问的工作空间',
                          message: '当前账号还没有被授权管理任何工作空间。请联系组织管理员开通。',
                          actionLabel: '重新加载',
                          onAction: _reload,
                        ),
                      ),
                    ],
                  );
                }
                return _WorkspaceList(
                  tenants: tenants,
                  isDemoData: widget.workspaceRepository.isDemoData,
                );
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _WorkspaceList extends StatelessWidget {
  const _WorkspaceList({required this.tenants, required this.isDemoData});

  final List<Tenant> tenants;
  final bool isDemoData;

  @override
  Widget build(BuildContext context) {
    final groups = <String, List<Tenant>>{};
    for (final tenant in tenants) {
      groups.putIfAbsent(tenant.organization.id, () => <Tenant>[]).add(tenant);
    }
    return PageContainer(
      maxWidth: 960,
      padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          DemoDataBanner(visible: isDemoData),
          if (isDemoData) const SizedBox(height: 24),
          Text('选择工作空间', style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 8),
          const Text(
            '选择你要管理的工作空间。',
            style: TextStyle(fontSize: 16, color: AppColors.textSecondary),
          ),
          const SizedBox(height: 24),
          for (final entry in groups.entries) ...[
            Row(
              children: [
                Text(
                  entry.value.first.organization.name,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textPrimary,
                  ),
                ),
                const SizedBox(width: 8),
                Text(
                  entry.key,
                  style: const TextStyle(
                    fontSize: 12,
                    color: AppColors.textSecondary,
                  ),
                ),
              ],
            ),
            const SizedBox(height: 12),
            for (final tenant in entry.value)
              Padding(
                padding: const EdgeInsets.only(bottom: 12),
                child: _TenantCard(
                  tenant: tenant,
                  onEnter: () => context.go(AppRoutes.overview(tenant.id)),
                ),
              ),
            const SizedBox(height: 12),
          ],
        ],
      ),
    );
  }
}

class _TenantCard extends StatelessWidget {
  const _TenantCard({required this.tenant, required this.onEnter});

  final Tenant tenant;
  final VoidCallback onEnter;

  @override
  Widget build(BuildContext context) {
    final description = tenant.description;
    return Card(
      child: InkWell(
        borderRadius: BorderRadius.circular(AppDimensions.cardRadius),
        onTap: onEnter,
        child: Padding(
          padding: const EdgeInsets.all(20),
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Row(
                children: [
                  Expanded(
                    child: Text(
                      tenant.title,
                      style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.w600,
                        color: AppColors.textPrimary,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  AppBadge(
                    label: tenant.roleLabel,
                    tone: tenant.role == 'owner'
                        ? AppBadgeTone.primary
                        : AppBadgeTone.neutral,
                  ),
                ],
              ),
              const SizedBox(height: 4),
              Text(
                '${tenant.id} · ${tenant.productCount} 个管理系统',
                style: const TextStyle(
                  fontSize: 14,
                  color: AppColors.textSecondary,
                ),
              ),
              if (description != null && description.isNotEmpty) ...[
                const SizedBox(height: 4),
                Text(
                  description,
                  style: const TextStyle(
                    fontSize: 14,
                    height: 1.5,
                    color: AppColors.textBody,
                  ),
                ),
              ],
              const SizedBox(height: 14),
              Align(
                alignment: Alignment.centerLeft,
                child: OutlinedButton.icon(
                  onPressed: onEnter,
                  icon: const Icon(Icons.arrow_forward, size: 16),
                  label: const Text('进入工作空间'),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
