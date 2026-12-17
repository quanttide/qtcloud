import 'package:flutter/material.dart';

import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/tenant.dart';
import '../theme/app_theme.dart';
import '../widgets/badges.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/state_views.dart';

class MembersPage extends StatefulWidget {
  const MembersPage({
    super.key,
    required this.tenantId,
    required this.workspaceRepository,
  });

  final String tenantId;
  final WorkspaceRepository workspaceRepository;

  @override
  State<MembersPage> createState() => _MembersPageState();
}

class _MembersData {
  const _MembersData({required this.tenant, required this.members});

  final Tenant tenant;
  final List<TenantMember> members;
}

class _MembersPageState extends State<MembersPage> {
  late Future<_MembersData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant MembersPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tenantId != widget.tenantId ||
        oldWidget.workspaceRepository != widget.workspaceRepository) {
      _future = _fetch();
    }
  }

  Future<_MembersData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.workspaceRepository.findTenant(widget.tenantId),
      widget.workspaceRepository.listMembers(widget.tenantId),
    ]);
    final tenant = results[0] as Tenant?;
    if (tenant == null) {
      throw const RepositoryException('工作空间不存在');
    }
    return _MembersData(
      tenant: tenant,
      members: results[1] as List<TenantMember>,
    );
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_MembersData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载成员…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载成员失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return const AppLoadingView(message: '正在加载成员…');
        }
        return _buildContent(context, data);
      },
    );
  }

  Widget _buildContent(BuildContext context, _MembersData data) {
    final adminCount = data.members.where((member) => member.isAdmin).length;
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          DemoDataBanner(visible: widget.workspaceRepository.isDemoData),
          if (widget.workspaceRepository.isDemoData) const SizedBox(height: 20),
          Text('成员管理', style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 6),
          Text(
            '${data.tenant.title} 当前已授权的成员与角色。',
            style: const TextStyle(
              fontSize: 16,
              color: AppColors.textSecondary,
            ),
          ),
          const SizedBox(height: 12),
          const NoticeBanner(
            message: '只读展示：Provider 成员接口接入后在此切换为真实数据，本版不提供成员变更操作。',
          ),
          const SizedBox(height: 20),
          Text(
            '共 ${data.members.length} 名成员 · $adminCount 名管理员',
            style: const TextStyle(
              fontSize: 14,
              fontWeight: FontWeight.w500,
              color: AppColors.textBody,
            ),
          ),
          const SizedBox(height: 12),
          Card(
            child: data.members.isEmpty
                ? const Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      '暂无成员',
                      style: TextStyle(
                        fontSize: 14,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  )
                : Column(
                    children: [
                      for (
                        var index = 0;
                        index < data.members.length;
                        index++
                      ) ...[
                        if (index > 0) const Divider(height: 1),
                        _MemberRow(member: data.members[index]),
                      ],
                    ],
                  ),
          ),
        ],
      ),
    );
  }
}

class _MemberRow extends StatelessWidget {
  const _MemberRow({required this.member});

  final TenantMember member;

  @override
  Widget build(BuildContext context) {
    final initial = member.name.isEmpty ? '?' : member.name.substring(0, 1);
    final tone = switch (member.role) {
      'owner' => AppBadgeTone.primary,
      'admin' => AppBadgeTone.success,
      _ => AppBadgeTone.neutral,
    };
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 20, vertical: 14),
      child: Row(
        children: [
          CircleAvatar(
            radius: 18,
            backgroundColor: AppColors.infoBackground,
            child: Text(
              initial,
              style: const TextStyle(
                fontSize: 14,
                fontWeight: FontWeight.w600,
                color: AppColors.primary,
              ),
            ),
          ),
          const SizedBox(width: 12),
          Expanded(
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                Text(
                  member.name,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textPrimary,
                  ),
                ),
                if (member.email.isNotEmpty) ...[
                  const SizedBox(height: 2),
                  Text(
                    member.email,
                    style: const TextStyle(
                      fontSize: 12,
                      color: AppColors.textSecondary,
                    ),
                  ),
                ],
              ],
            ),
          ),
          const SizedBox(width: 12),
          AppBadge(label: member.roleLabel, tone: tone),
        ],
      ),
    );
  }
}
