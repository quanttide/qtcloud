import 'package:flutter/material.dart';

import '../models/organization.dart';
import '../theme/app_theme.dart';

class OrganizationSwitcher extends StatelessWidget {
  const OrganizationSwitcher({
    super.key,
    required this.currentOrganization,
    required this.organizations,
    required this.onSelect,
  });

  final Organization currentOrganization;
  final List<Organization> organizations;
  final ValueChanged<Organization> onSelect;

  @override
  Widget build(BuildContext context) {
    return PopupMenuButton<String>(
      tooltip: '切换组织',
      onSelected: (organizationId) {
        for (final organization in organizations) {
          if (organization.id == organizationId) {
            if (organization.id != currentOrganization.id) {
              onSelect(organization);
            }
            return;
          }
        }
      },
      itemBuilder: (context) => [
        for (final organization in organizations)
          PopupMenuItem<String>(
            value: organization.id,
            child: Column(
              crossAxisAlignment: CrossAxisAlignment.start,
              mainAxisSize: MainAxisSize.min,
              children: [
                Text(
                  organization.name,
                  style: const TextStyle(
                    fontSize: 14,
                    fontWeight: FontWeight.w600,
                    color: AppColors.textPrimary,
                  ),
                ),
                const SizedBox(height: 2),
                Text(
                  '${organization.id} · ${organization.roleLabel}',
                  style: const TextStyle(
                    fontSize: 12,
                    color: AppColors.textSecondary,
                  ),
                ),
              ],
            ),
          ),
      ],
      child: Container(
        padding: const EdgeInsets.symmetric(horizontal: 10, vertical: 6),
        decoration: BoxDecoration(
          border: Border.all(color: AppColors.border),
          borderRadius: BorderRadius.circular(8),
        ),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            const Icon(
              Icons.business_outlined,
              size: 18,
              color: AppColors.primary,
            ),
            const SizedBox(width: 8),
            Flexible(
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                mainAxisSize: MainAxisSize.min,
                children: [
                  Text(
                    currentOrganization.name,
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 14,
                      fontWeight: FontWeight.w600,
                      height: 1.2,
                      color: AppColors.textPrimary,
                    ),
                  ),
                  Text(
                    '${currentOrganization.id} · ${currentOrganization.roleLabel}',
                    overflow: TextOverflow.ellipsis,
                    style: const TextStyle(
                      fontSize: 12,
                      height: 1.2,
                      color: AppColors.textSecondary,
                    ),
                  ),
                ],
              ),
            ),
            const SizedBox(width: 4),
            const Icon(
              Icons.expand_more,
              size: 18,
              color: AppColors.textSecondary,
            ),
          ],
        ),
      ),
    );
  }
}
