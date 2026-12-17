import 'package:flutter/material.dart';

import '../app/routes.dart';
import '../data/recent_visits.dart';
import '../models/product.dart';
import '../models/tenant.dart';
import '../theme/app_theme.dart';

class AppSidebar extends StatelessWidget {
  const AppSidebar({
    super.key,
    required this.tenant,
    required this.currentPath,
    required this.recentVisits,
    required this.onNavigate,
    required this.onOpenProduct,
    this.isDemoData = false,
  });

  final Tenant tenant;
  final String currentPath;
  final RecentVisitsController recentVisits;
  final ValueChanged<String> onNavigate;
  final ValueChanged<Product> onOpenProduct;
  final bool isDemoData;

  @override
  Widget build(BuildContext context) {
    final section = currentPath.split('/').last;
    return Container(
      width: AppDimensions.sidebarWidth,
      color: AppColors.cardBackground,
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Padding(
            padding: const EdgeInsets.fromLTRB(20, 20, 20, 12),
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              children: [
                const Text(
                  '当前工作空间',
                  style: TextStyle(
                    fontSize: 12,
                    fontWeight: FontWeight.w500,
                    color: AppColors.textSecondary,
                  ),
                ),
                const SizedBox(height: 6),
                Text(
                  tenant.title,
                  style: const TextStyle(
                    fontSize: 16,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textPrimary,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  tenant.id,
                  style: const TextStyle(
                    fontSize: 12,
                    color: AppColors.textSecondary,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  tenant.organization.name,
                  style: const TextStyle(
                    fontSize: 12,
                    color: AppColors.textSecondary,
                  ),
                ),
              ],
            ),
          ),
          const Divider(height: 1),
          const Padding(
            padding: EdgeInsets.fromLTRB(20, 16, 20, 8),
            child: Text(
              '导航',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w500,
                color: AppColors.textSecondary,
              ),
            ),
          ),
          _NavItem(
            icon: Icons.dashboard_outlined,
            label: '总览',
            selected: section == 'overview',
            onTap: () => onNavigate(AppRoutes.overview(tenant.id)),
          ),
          _NavItem(
            icon: Icons.apps_outlined,
            label: '管理系统',
            selected: section == 'products',
            onTap: () => onNavigate(AppRoutes.products(tenant.id)),
          ),
          _NavItem(
            icon: Icons.people_outline,
            label: '成员管理',
            selected: section == 'members',
            onTap: () => onNavigate(AppRoutes.members(tenant.id)),
          ),
          _NavItem(
            icon: Icons.settings_outlined,
            label: '工作空间设置',
            selected: section == 'settings',
            onTap: () => onNavigate(AppRoutes.settings(tenant.id)),
          ),
          const Divider(height: 1),
          const Padding(
            padding: EdgeInsets.fromLTRB(20, 16, 20, 8),
            child: Text(
              '最近访问',
              style: TextStyle(
                fontSize: 12,
                fontWeight: FontWeight.w500,
                color: AppColors.textSecondary,
              ),
            ),
          ),
          Expanded(
            child: ListenableBuilder(
              listenable: recentVisits,
              builder: (context, _) {
                final visits = recentVisits.forTenant(tenant.id);
                if (visits.isEmpty) {
                  return const Padding(
                    padding: EdgeInsets.symmetric(horizontal: 20),
                    child: Text(
                      '还没有打开过管理系统',
                      style: TextStyle(
                        fontSize: 12,
                        color: AppColors.textSecondary,
                      ),
                    ),
                  );
                }
                return ListView(
                  padding: const EdgeInsets.symmetric(
                    horizontal: 8,
                    vertical: 4,
                  ),
                  children: [
                    for (final visit in visits)
                      InkWell(
                        borderRadius: BorderRadius.circular(8),
                        onTap: () => onOpenProduct(visit.product),
                        child: Padding(
                          padding: const EdgeInsets.symmetric(
                            horizontal: 12,
                            vertical: 8,
                          ),
                          child: Row(
                            children: [
                              const Icon(
                                Icons.open_in_new,
                                size: 16,
                                color: AppColors.textSecondary,
                              ),
                              const SizedBox(width: 8),
                              Expanded(
                                child: Text(
                                  visit.product.name,
                                  overflow: TextOverflow.ellipsis,
                                  style: const TextStyle(
                                    fontSize: 14,
                                    color: AppColors.textBody,
                                  ),
                                ),
                              ),
                            ],
                          ),
                        ),
                      ),
                  ],
                );
              },
            ),
          ),
          if (isDemoData)
            const Padding(
              padding: EdgeInsets.all(16),
              child: Text(
                '演示数据模式 · 尚未接入 Provider',
                style: TextStyle(fontSize: 12, color: AppColors.textSecondary),
              ),
            ),
        ],
      ),
    );
  }
}

class _NavItem extends StatelessWidget {
  const _NavItem({
    required this.icon,
    required this.label,
    required this.selected,
    required this.onTap,
  });

  final IconData icon;
  final String label;
  final bool selected;
  final VoidCallback onTap;

  @override
  Widget build(BuildContext context) {
    final color = selected ? AppColors.primary : AppColors.textBody;
    return Padding(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 2),
      child: Material(
        color: selected
            ? AppColors.primary.withValues(alpha: 0.08)
            : Colors.transparent,
        borderRadius: BorderRadius.circular(8),
        child: InkWell(
          borderRadius: BorderRadius.circular(8),
          onTap: onTap,
          child: Container(
            height: 44,
            padding: const EdgeInsets.symmetric(horizontal: 12),
            child: Row(
              children: [
                Icon(
                  icon,
                  size: 20,
                  color: selected ? AppColors.primary : AppColors.textSecondary,
                ),
                const SizedBox(width: 10),
                Text(
                  label,
                  style: TextStyle(
                    fontSize: 14,
                    fontWeight: selected ? FontWeight.w600 : FontWeight.w500,
                    color: color,
                  ),
                ),
              ],
            ),
          ),
        ),
      ),
    );
  }
}
