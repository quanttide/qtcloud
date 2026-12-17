import 'package:flutter/material.dart';

import '../data/organization_repository.dart';
import '../data/repository_exception.dart';
import '../models/organization.dart';
import '../theme/app_theme.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/page_header.dart';
import '../widgets/state_views.dart';

class SettingsPage extends StatefulWidget {
  const SettingsPage({
    super.key,
    required this.organizationId,
    required this.organizationRepository,
  });

  final String organizationId;
  final OrganizationRepository organizationRepository;

  @override
  State<SettingsPage> createState() => _SettingsPageState();
}

class _SettingsPageState extends State<SettingsPage> {
  late Future<Organization?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.organizationRepository.findOrganization(
      widget.organizationId,
    );
  }

  @override
  void didUpdateWidget(covariant SettingsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.organizationRepository != widget.organizationRepository) {
      _future = widget.organizationRepository.findOrganization(
        widget.organizationId,
      );
    }
  }

  void _reload() {
    setState(() {
      _future = widget.organizationRepository.findOrganization(
        widget.organizationId,
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<Organization?>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载设置…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载设置失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final organization = snapshot.data;
        if (organization == null) {
          return const AppEmptyView(
            icon: Icons.business_outlined,
            title: '组织不存在',
            message: '未找到对应的组织，请从顶栏切换到可见的组织。',
          );
        }
        return _buildContent(context, organization);
      },
    );
  }

  Widget _buildContent(BuildContext context, Organization organization) {
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const PageHeader(title: '设置', subtitle: '当前组织的基本信息。'),
          const SizedBox(height: 24),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  const Text(
                    '组织信息',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  const SizedBox(height: 16),
                  _InfoField(label: '名称', value: organization.name),
                  _InfoField(label: '标识', value: organization.id),
                  _InfoField(label: '我的角色', value: organization.roleLabel),
                  _InfoField(label: '状态', value: organization.statusLabel),
                ],
              ),
            ),
          ),
          const SizedBox(height: 16),
          const NoticeBanner(
            message: 'URL 中的组织标识仅用于路由定位，不作为授权凭据；访问控制由 Provider 校验组织对应的租户成员关系。',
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
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 120,
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
          ),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(
                fontSize: 14,
                fontWeight: FontWeight.w500,
                color: AppColors.textBody,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
