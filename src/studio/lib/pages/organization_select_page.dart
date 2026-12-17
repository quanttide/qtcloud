import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/organization_repository.dart';
import '../data/repository_exception.dart';
import '../models/organization.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/app_header.dart';
import '../widgets/badges.dart';
import '../widgets/page_container.dart';
import '../widgets/state_views.dart';

class OrganizationSelectPage extends StatefulWidget {
  const OrganizationSelectPage({
    super.key,
    required this.organizationRepository,
    required this.openUrl,
    this.onLogout,
  });

  final OrganizationRepository organizationRepository;
  final UrlOpener openUrl;
  final VoidCallback? onLogout;

  @override
  State<OrganizationSelectPage> createState() => _OrganizationSelectPageState();
}

class _OrganizationSelectPageState extends State<OrganizationSelectPage> {
  late Future<List<Organization>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.organizationRepository.listOrganizations();
  }

  void _reload() {
    setState(() {
      _future = widget.organizationRepository.listOrganizations();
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
            onLogout: widget.onLogout,
          ),
          Expanded(
            child: FutureBuilder<List<Organization>>(
              future: _future,
              builder: (context, snapshot) {
                if (snapshot.connectionState != ConnectionState.done &&
                    !snapshot.hasError) {
                  return const AppLoadingView(message: '正在加载组织…');
                }
                if (snapshot.hasError) {
                  return AppErrorView(
                    title: '加载组织失败',
                    message: repositoryErrorMessage(snapshot.error),
                    onRetry: _reload,
                  );
                }
                final organizations = snapshot.data ?? const <Organization>[];
                if (organizations.isEmpty) {
                  return AppEmptyView(
                    icon: Icons.business_outlined,
                    title: '没有可访问的组织',
                    message: '当前账号还没有被授权管理任何组织。请联系管理员开通。',
                    actionLabel: '重新加载',
                    onAction: _reload,
                  );
                }
                return _OrganizationList(organizations: organizations);
              },
            ),
          ),
        ],
      ),
    );
  }
}

class _OrganizationList extends StatelessWidget {
  const _OrganizationList({required this.organizations});

  final List<Organization> organizations;

  @override
  Widget build(BuildContext context) {
    return PageContainer(
      maxWidth: 960,
      padding: const EdgeInsets.symmetric(horizontal: 24, vertical: 32),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Text('选择组织', style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 8),
          const Text(
            '选择你要管理的组织。',
            style: TextStyle(fontSize: 16, color: AppColors.textSecondary),
          ),
          const SizedBox(height: 24),
          for (final organization in organizations)
            Padding(
              padding: const EdgeInsets.only(bottom: 12),
              child: _OrganizationCard(
                organization: organization,
                onEnter: () => context.go(AppRoutes.overview(organization.id)),
              ),
            ),
        ],
      ),
    );
  }
}

class _OrganizationCard extends StatelessWidget {
  const _OrganizationCard({required this.organization, required this.onEnter});

  final Organization organization;
  final VoidCallback onEnter;

  @override
  Widget build(BuildContext context) {
    final description = organization.description;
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
                      organization.name,
                      style: const TextStyle(
                        fontSize: 18,
                        fontWeight: FontWeight.w600,
                        color: AppColors.textPrimary,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  AppBadge(
                    label: organization.roleLabel,
                    tone: organization.role == 'owner'
                        ? AppBadgeTone.primary
                        : AppBadgeTone.neutral,
                  ),
                ],
              ),
              const SizedBox(height: 4),
              Text(
                organization.id,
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
                  label: const Text('进入组织'),
                ),
              ),
            ],
          ),
        ),
      ),
    );
  }
}
