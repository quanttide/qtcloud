import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/product_repository.dart';
import '../data/recent_visits.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/product.dart';
import '../models/tenant.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/badges.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/product_card.dart';
import '../widgets/state_views.dart';

class WorkspaceOverviewPage extends StatefulWidget {
  const WorkspaceOverviewPage({
    super.key,
    required this.tenantId,
    required this.workspaceRepository,
    required this.productRepository,
    required this.recentVisits,
    required this.openUrl,
  });

  final String tenantId;
  final WorkspaceRepository workspaceRepository;
  final ProductRepository productRepository;
  final RecentVisitsController recentVisits;
  final UrlOpener openUrl;

  @override
  State<WorkspaceOverviewPage> createState() => _WorkspaceOverviewPageState();
}

class _OverviewData {
  const _OverviewData({
    required this.tenant,
    required this.members,
    required this.products,
  });

  final Tenant tenant;
  final List<TenantMember> members;
  final List<Product> products;
}

class _WorkspaceOverviewPageState extends State<WorkspaceOverviewPage> {
  late Future<_OverviewData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant WorkspaceOverviewPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tenantId != widget.tenantId ||
        oldWidget.workspaceRepository != widget.workspaceRepository ||
        oldWidget.productRepository != widget.productRepository) {
      _future = _fetch();
    }
  }

  Future<_OverviewData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.workspaceRepository.findTenant(widget.tenantId),
      widget.workspaceRepository.listMembers(widget.tenantId),
      widget.productRepository.listTenantProducts(widget.tenantId),
    ]);
    final tenant = results[0] as Tenant?;
    if (tenant == null) {
      throw const RepositoryException('工作空间不存在');
    }
    return _OverviewData(
      tenant: tenant,
      members: results[1] as List<TenantMember>,
      products: results[2] as List<Product>,
    );
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  void _openProduct(Product product) {
    final messenger = ScaffoldMessenger.of(context);
    final url = product.url;
    if (!product.isLive || url == null || url.isEmpty) {
      messenger.showSnackBar(
        SnackBar(content: Text('${product.name} 规划中，暂未开通')),
      );
      return;
    }
    widget.recentVisits.record(widget.tenantId, product);
    widget.openUrl(url);
    messenger.showSnackBar(SnackBar(content: Text('已在新标签页打开 ${product.name}')));
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_OverviewData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载工作空间总览…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载工作空间总览失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return const AppLoadingView(message: '正在加载工作空间总览…');
        }
        return _buildContent(context, data);
      },
    );
  }

  Widget _buildContent(BuildContext context, _OverviewData data) {
    final tenant = data.tenant;
    final adminCount = data.members.where((member) => member.isAdmin).length;
    final memberCount = data.members.where((member) => !member.isAdmin).length;
    final isDemo =
        widget.workspaceRepository.isDemoData ||
        widget.productRepository.isDemoData;

    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          DemoDataBanner(visible: isDemo),
          if (isDemo) const SizedBox(height: 20),
          Row(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Expanded(
                child: Column(
                  crossAxisAlignment: CrossAxisAlignment.start,
                  children: [
                    Text(
                      '工作空间总览',
                      style: Theme.of(context).textTheme.displaySmall,
                    ),
                    const SizedBox(height: 6),
                    const Text(
                      '管理当前工作空间中的业务系统与成员。',
                      style: TextStyle(
                        fontSize: 16,
                        color: AppColors.textSecondary,
                      ),
                    ),
                    const SizedBox(height: 8),
                    Text(
                      '${tenant.organization.name} / ${tenant.title}',
                      style: const TextStyle(
                        fontSize: 12,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  ],
                ),
              ),
              const SizedBox(width: 16),
              AppBadge(
                label: tenant.statusLabel,
                tone: tenant.status == 'active'
                    ? AppBadgeTone.success
                    : AppBadgeTone.neutral,
              ),
            ],
          ),
          const SizedBox(height: 24),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Row(
                    children: [
                      const Expanded(
                        child: Text(
                          '工作空间信息',
                          style: TextStyle(
                            fontSize: 16,
                            fontWeight: FontWeight.w600,
                            color: AppColors.textPrimary,
                          ),
                        ),
                      ),
                      TextButton.icon(
                        onPressed: () =>
                            context.go(AppRoutes.settings(tenant.id)),
                        icon: const Icon(Icons.arrow_forward, size: 16),
                        label: const Text('查看详情'),
                      ),
                    ],
                  ),
                  const SizedBox(height: 8),
                  Wrap(
                    spacing: 40,
                    runSpacing: 16,
                    children: [
                      _InfoField(
                        label: '工作空间',
                        value: '${tenant.title} (${tenant.id})',
                      ),
                      _InfoField(
                        label: '所属组织',
                        value: tenant.organization.name,
                      ),
                      _InfoField(label: '我的角色', value: tenant.roleLabel),
                    ],
                  ),
                ],
              ),
            ),
          ),
          const SizedBox(height: 28),
          _SectionHeader(
            title: '管理系统',
            subtitle: '当前工作空间可用的系统',
            actionLabel: '查看全部',
            onAction: () => context.go(AppRoutes.products(tenant.id)),
          ),
          const SizedBox(height: 12),
          if (data.products.isEmpty)
            const Card(
              child: Padding(
                padding: EdgeInsets.all(20),
                child: Text(
                  '当前工作空间还没有可用的管理系统。',
                  style: TextStyle(
                    fontSize: 14,
                    color: AppColors.textSecondary,
                  ),
                ),
              ),
            )
          else
            LayoutBuilder(
              builder: (context, constraints) {
                final columns = constraints.maxWidth >= 680 ? 2 : 1;
                final cardWidth =
                    (constraints.maxWidth - (columns - 1) * 16) / columns;
                return Wrap(
                  spacing: 16,
                  runSpacing: 16,
                  children: [
                    for (final product in data.products)
                      SizedBox(
                        width: cardWidth,
                        child: ProductCard(
                          product: product,
                          onOpen: _openProduct,
                        ),
                      ),
                  ],
                );
              },
            ),
          const SizedBox(height: 28),
          _SectionHeader(
            title: '工作空间成员',
            subtitle: '当前工作空间已授权的成员',
            actionLabel: '管理成员',
            onAction: () => context.go(AppRoutes.members(tenant.id)),
          ),
          const SizedBox(height: 12),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: data.members.isEmpty
                  ? const Text(
                      '暂无成员',
                      style: TextStyle(
                        fontSize: 14,
                        color: AppColors.textSecondary,
                      ),
                    )
                  : Wrap(
                      spacing: 48,
                      runSpacing: 16,
                      children: [
                        _MemberStat(count: data.members.length, label: '成员'),
                        _MemberStat(count: adminCount, label: '管理员'),
                        _MemberStat(count: memberCount, label: '普通成员'),
                      ],
                    ),
            ),
          ),
          const SizedBox(height: 28),
          const Text(
            '最近访问',
            style: TextStyle(
              fontSize: 18,
              fontWeight: FontWeight.w600,
              color: AppColors.textPrimary,
            ),
          ),
          const SizedBox(height: 4),
          const Text(
            '仅记录本次会话内打开过的管理系统。',
            style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
          ),
          const SizedBox(height: 12),
          ListenableBuilder(
            listenable: widget.recentVisits,
            builder: (context, _) {
              final visits = widget.recentVisits.forTenant(tenant.id);
              if (visits.isEmpty) {
                return const Card(
                  child: Padding(
                    padding: EdgeInsets.all(20),
                    child: Text(
                      '还没有访问记录。打开某个管理系统后会显示在这里。',
                      style: TextStyle(
                        fontSize: 14,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  ),
                );
              }
              return Card(
                child: Column(
                  children: [
                    for (var index = 0; index < visits.length; index++) ...[
                      if (index > 0) const Divider(height: 1),
                      Padding(
                        padding: const EdgeInsets.symmetric(
                          horizontal: 20,
                          vertical: 14,
                        ),
                        child: Row(
                          children: [
                            const Icon(
                              Icons.open_in_new,
                              size: 18,
                              color: AppColors.textSecondary,
                            ),
                            const SizedBox(width: 12),
                            Expanded(
                              child: Column(
                                crossAxisAlignment: CrossAxisAlignment.start,
                                children: [
                                  Text(
                                    visits[index].product.name,
                                    style: const TextStyle(
                                      fontSize: 14,
                                      fontWeight: FontWeight.w600,
                                      color: AppColors.textPrimary,
                                    ),
                                  ),
                                  const SizedBox(height: 2),
                                  Text(
                                    '上次打开 ${_formatTime(visits[index].visitedAt)}',
                                    style: const TextStyle(
                                      fontSize: 12,
                                      color: AppColors.textSecondary,
                                    ),
                                  ),
                                ],
                              ),
                            ),
                            TextButton(
                              onPressed: () =>
                                  _openProduct(visits[index].product),
                              child: const Text('再次打开'),
                            ),
                          ],
                        ),
                      ),
                    ],
                  ],
                ),
              );
            },
          ),
        ],
      ),
    );
  }

  String _formatTime(DateTime time) {
    final hour = time.hour.toString().padLeft(2, '0');
    final minute = time.minute.toString().padLeft(2, '0');
    return '$hour:$minute';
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

class _MemberStat extends StatelessWidget {
  const _MemberStat({required this.count, required this.label});

  final int count;
  final String label;

  @override
  Widget build(BuildContext context) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      mainAxisSize: MainAxisSize.min,
      children: [
        Text(
          '$count',
          style: const TextStyle(
            fontSize: 24,
            fontWeight: FontWeight.w700,
            color: AppColors.textPrimary,
          ),
        ),
        const SizedBox(height: 2),
        Text(
          label,
          style: const TextStyle(fontSize: 12, color: AppColors.textSecondary),
        ),
      ],
    );
  }
}

class _SectionHeader extends StatelessWidget {
  const _SectionHeader({
    required this.title,
    required this.subtitle,
    required this.actionLabel,
    required this.onAction,
  });

  final String title;
  final String subtitle;
  final String actionLabel;
  final VoidCallback onAction;

  @override
  Widget build(BuildContext context) {
    return Row(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Expanded(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              Text(
                title,
                style: const TextStyle(
                  fontSize: 18,
                  fontWeight: FontWeight.w600,
                  color: AppColors.textPrimary,
                ),
              ),
              const SizedBox(height: 2),
              Text(
                subtitle,
                style: const TextStyle(
                  fontSize: 12,
                  color: AppColors.textSecondary,
                ),
              ),
            ],
          ),
        ),
        const SizedBox(width: 8),
        TextButton(onPressed: onAction, child: Text(actionLabel)),
      ],
    );
  }
}
