import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/organization_repository.dart';
import '../data/product_repository.dart';
import '../data/project_repository.dart';
import '../data/repository_exception.dart';
import '../models/organization.dart';
import '../models/product.dart';
import '../models/project.dart';
import '../theme/app_theme.dart';
import '../utils/format.dart';

import '../widgets/page_container.dart';
import '../widgets/page_header.dart';
import '../widgets/state_views.dart';

class OrganizationOverviewPage extends StatefulWidget {
  const OrganizationOverviewPage({
    super.key,
    required this.organizationId,
    required this.organizationRepository,
    required this.projectRepository,
    required this.productRepository,
  });

  final String organizationId;
  final OrganizationRepository organizationRepository;
  final ProjectRepository projectRepository;
  final ProductRepository productRepository;

  @override
  State<OrganizationOverviewPage> createState() =>
      _OrganizationOverviewPageState();
}

class _OverviewData {
  const _OverviewData({
    required this.organization,
    required this.projects,
    required this.products,
  });

  final Organization organization;
  final List<Project> projects;
  final List<Product> products;
}

class _OrganizationOverviewPageState extends State<OrganizationOverviewPage> {
  late Future<_OverviewData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant OrganizationOverviewPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.organizationRepository != widget.organizationRepository ||
        oldWidget.projectRepository != widget.projectRepository ||
        oldWidget.productRepository != widget.productRepository) {
      _future = _fetch();
    }
  }

  Future<_OverviewData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.organizationRepository.findOrganization(widget.organizationId),
      widget.projectRepository.listProjects(widget.organizationId),
      widget.productRepository.listProducts(widget.organizationId),
    ]);
    final organization = results[0] as Organization?;
    if (organization == null) {
      throw const RepositoryException('组织不存在');
    }
    return _OverviewData(
      organization: organization,
      projects: results[1] as List<Project>,
      products: results[2] as List<Product>,
    );
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_OverviewData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载概览…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载概览失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return const AppLoadingView(message: '正在加载概览…');
        }
        return _buildContent(context, data);
      },
    );
  }

  Widget _buildContent(BuildContext context, _OverviewData data) {
    final recentProjects = data.projects.take(3).toList();
    final recentProducts = data.products.take(3).toList();
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          const PageHeader(title: '概览', subtitle: '当前组织的业务概览。'),
          const SizedBox(height: 24),
          _CurrentOrganizationCard(organization: data.organization),
          const SizedBox(height: 24),
          _SummarySection(
            title: '项目看板',
            count: data.projects.length,
            items: [
              for (final project in recentProjects)
                _SummaryItem(
                  title: project.title,
                  subtitle:
                      '${project.name} · ${project.description.isEmpty ? '暂无说明' : project.description}',
                  meta:
                      '${project.categoryCount} 个分类 · ${formatDateTime(project.updatedAt)}',
                  onTap: () => context.go(
                    AppRoutes.project(widget.organizationId, project.name),
                  ),
                ),
            ],
            emptyMessage: '当前组织还没有项目。',
            onViewAll: () =>
                context.go(AppRoutes.projects(widget.organizationId)),
          ),
          const SizedBox(height: 24),
          _SummarySection(
            title: '产品看板',
            count: data.products.length,
            items: [
              for (final product in recentProducts)
                _SummaryItem(
                  title: product.name,
                  subtitle: product.description.isEmpty
                      ? '暂无说明'
                      : product.description,
                  meta: product.statusLabel,
                  onTap: () => context.go(
                    AppRoutes.product(widget.organizationId, product.id),
                  ),
                ),
            ],
            emptyMessage: '当前组织还没有产品。',
            onViewAll: () =>
                context.go(AppRoutes.products(widget.organizationId)),
          ),
          const SizedBox(height: 24),
          const _SectionCard(
            title: '最近活动',
            child: Text(
              '操作记录待接入真实数据后展示。',
              style: TextStyle(
                fontSize: 14,
                height: 1.5,
                color: AppColors.textSecondary,
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _CurrentOrganizationCard extends StatelessWidget {
  const _CurrentOrganizationCard({required this.organization});

  final Organization organization;

  @override
  Widget build(BuildContext context) {
    return _SectionCard(
      title: '当前组织',
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text(
            organization.name,
            style: const TextStyle(
              fontSize: 18,
              fontWeight: FontWeight.w600,
              color: AppColors.textPrimary,
            ),
          ),
          if (organization.description != null &&
              organization.description!.isNotEmpty) ...[
            const SizedBox(height: 6),
            Text(
              organization.description!,
              style: const TextStyle(
                fontSize: 14,
                height: 1.5,
                color: AppColors.textBody,
              ),
            ),
          ],
          const SizedBox(height: 12),
          Wrap(
            spacing: 32,
            runSpacing: 8,
            children: [
              _MetaField(label: '组织标识', value: organization.id),
              _MetaField(label: '我的角色', value: organization.roleLabel),
            ],
          ),
        ],
      ),
    );
  }
}

class _MetaField extends StatelessWidget {
  const _MetaField({required this.label, required this.value});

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

class _SummarySection extends StatelessWidget {
  const _SummarySection({
    required this.title,
    required this.count,
    required this.items,
    required this.emptyMessage,
    required this.onViewAll,
  });

  final String title;
  final int count;
  final List<Widget> items;
  final String emptyMessage;
  final VoidCallback onViewAll;

  @override
  Widget build(BuildContext context) {
    return _SectionCard(
      title: title,
      trailing: Row(
        mainAxisSize: MainAxisSize.min,
        children: [
          Text(
            '$count 个',
            style: const TextStyle(
              fontSize: 12,
              color: AppColors.textSecondary,
            ),
          ),
          const SizedBox(width: 8),
          TextButton(onPressed: onViewAll, child: const Text('查看全部')),
        ],
      ),
      child: items.isEmpty
          ? Text(
              emptyMessage,
              style: const TextStyle(
                fontSize: 14,
                height: 1.5,
                color: AppColors.textSecondary,
              ),
            )
          : Column(
              children: [
                for (var index = 0; index < items.length; index++) ...[
                  if (index > 0) const Divider(height: 1),
                  items[index],
                ],
              ],
            ),
    );
  }
}

class _SummaryItem extends StatelessWidget {
  const _SummaryItem({
    required this.title,
    required this.subtitle,
    required this.meta,
    required this.onTap,
  });

  final String title;
  final String subtitle;
  final String meta;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    return InkWell(
      onTap: onTap,
      child: Padding(
        padding: const EdgeInsets.symmetric(vertical: 10),
        child: Row(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Expanded(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: const TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  const SizedBox(height: 2),
                  Text(
                    subtitle,
                    maxLines: 2,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 14,
                      height: 1.5,
                      color: AppColors.textBody,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 16),
            Text(
              meta,
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
            const SizedBox(width: 4),
            const Icon(
              Icons.chevron_right,
              size: 18,
              color: AppColors.textSecondary,
            ),
          ],
        ),
      ),
    );
  }
}

class _SectionCard extends StatelessWidget {
  const _SectionCard({required this.title, required this.child, this.trailing});

  final String title;
  final Widget child;
  final Widget? trailing;

  @override
  Widget build(BuildContext context) {
    return Card(
      child: Padding(
        padding: const EdgeInsets.all(20),
        child: Column(
          crossAxisAlignment: CrossAxisAlignment.start,
          children: [
            Row(
              children: [
                Expanded(
                  child: Text(
                    title,
                    style: const TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w600,
                      color: AppColors.textPrimary,
                    ),
                  ),
                ),
                ?trailing,
              ],
            ),
            const SizedBox(height: 12),
            child,
          ],
        ),
      ),
    );
  }
}
