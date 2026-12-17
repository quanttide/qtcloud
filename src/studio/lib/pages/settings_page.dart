import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/tenant.dart';
import '../theme/app_theme.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/state_views.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({
    super.key,
    required this.tenantId,
    required this.workspaceRepository,
  });

  final String tenantId;
  final WorkspaceRepository workspaceRepository;

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  late Future<Tenant?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.workspaceRepository.findTenant(widget.tenantId);
  }

  @override
  void didUpdateWidget(covariant SettingsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tenantId != widget.tenantId ||
        oldWidget.workspaceRepository != widget.workspaceRepository) {
      _future = widget.workspaceRepository.findTenant(widget.tenantId);
    }
  }

  void _reload() {
    setState(() {
      _future = widget.workspaceRepository.findTenant(widget.tenantId);
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<Tenant?>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载工作空间设置…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载工作空间设置失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final tenant = snapshot.data;
        if (tenant == null) {
          return const AppEmptyView(
            icon: Icons.workspaces_outline,
            title: '工作空间不存在',
            message: '未找到对应的租户，请从顶栏切换到可见的工作空间。',
          );
        }
        return _buildContent(context, tenant);
      },
    );
  }

  Widget _buildContent(BuildContext context, Tenant tenant) {
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          DemoDataBanner(visible: widget.workspaceRepository.isDemoData),
          if (widget.workspaceRepository.isDemoData) const SizedBox(height: 20),
          Text('工作空间设置', style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 6),
          Text(
            '${tenant.title} 的基本信息与状态。',
            style: const TextStyle(
              fontSize: 16,
              color: AppColors.textSecondary,
            ),
          ),
          const SizedBox(height: 12),
          const NoticeBanner(
            message: '只读展示：工作空间设置的写入能力待 Provider 接口就绪后接入，本版不提供修改操作。',
          ),
          const SizedBox(height: 20),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    '基本信息',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  const SizedBox(height: 16),
                  Wrap(
                    spacing: 40,
                    runSpacing: 16,
                    children: [
                      _InfoField(label: '名称', value: tenant.title),
                      _InfoField(label: '标识', value: tenant.id),
                      _InfoField(
                        label: '所属组织',
                        value:
                            '${tenant.organization.name} (${tenant.organization.id})',
                      ),
                      _InfoField(label: '我的角色', value: tenant.roleLabel),
                      _InfoField(label: '状态', value: tenant.statusLabel),
                      _InfoField(
                        label: '可用管理系统',
                        value: '${tenant.productCount} 个',
                      ),
                    ],
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 20),
          const Card(
            child: Padding(
              padding: EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    '权限说明',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  SizedBox(height: 8),
                  Text(
                    'URL 中的工作空间标识仅用于路由定位，不作为授权凭据；访问控制由 Provider 校验租户成员关系。',
                    style: TextStyle(
                      fontSize: 14,
                      height: 1.5,
                      color: AppColors.textBody,
                    ),
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          OutlinedButton.icon(
            onPressed: () => context.go(AppRoutes.products(tenant.id)),
            icon: const Icon(Icons.apps_outlined, size: 18),
            label: const Text('查看管理系统'),
          ),
        ],
      ),
    );
  }
}

class _InfoField extends StatelessWidget {
  const _InfoField({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          label,
          style: const TextStyle(fontSize: 12, color: AppColors.textSecondary),
        ),
        const SizedBox(height: 4),
        Text(
          value,
          style: const TextStyle(
            fontSize: 14,
            fontWeight: FontWeight.w500,
            color: AppColors.textBody,
          ),
        ),
      ],
    );
  }
}
