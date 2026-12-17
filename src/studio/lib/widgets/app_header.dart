import 'package:flutter/material.dart';

import '../app/app_links.dart';
import '../models/organization.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import 'organization_switcher.dart';

class AppHeader extends StatelessWidget {
  const AppHeader({
    super.key,
    required this.onGoHome,
    required this.openUrl,
    this.currentOrganization,
    this.organizations = const [],
    this.onSelectOrganization,
    this.leading,
    this.onLogout,
  });

  final VoidCallback onGoHome;
  final UrlOpener openUrl;
  final Organization? currentOrganization;
  final List<Organization> organizations;
  final ValueChanged<Organization>? onSelectOrganization;
  final Widget? leading;
  final VoidCallback? onLogout;

  @override
  Widget build(BuildContext context) {
    final organization = currentOrganization;
    final selectOrganization = onSelectOrganization;
    return Container(
      height: AppDimensions.headerHeight,
      padding: const EdgeInsets.symmetric(horizontal: 16),
      decoration: const BoxDecoration(
        color: AppColors.cardBackground,
        border: Border(bottom: BorderSide(color: AppColors.border)),
      ),
      child: Row(
        children: [
          if (leading != null) ...[leading!, const SizedBox(width: 4)],
          InkWell(
            borderRadius: BorderRadius.circular(8),
            onTap: onGoHome,
            child: Padding(
              padding: const EdgeInsets.symmetric(horizontal: 4, vertical: 6),
              child: Row(
                mainAxisSize: MainAxisSize.min,
                children: [
                  Container(
                    width: 28,
                    height: 28,
                    alignment: Alignment.center,
                    decoration: BoxDecoration(
                      color: AppColors.primary,
                      borderRadius: BorderRadius.circular(8),
                    ),
                    child: const Text(
                      'Q',
                      style: TextStyle(
                        fontSize: 15,
                        fontWeight: FontWeight.w700,
                        color: Colors.white,
                        height: 1,
                      ),
                    ),
                  ),
                  const SizedBox(width: 8),
                  const Text(
                    '量潮云 Studio',
                    style: TextStyle(
                      fontSize: 16,
                      fontWeight: FontWeight.w700,
                      color: AppColors.textPrimary,
                    ),
                  ),
                ],
              ),
            ),
          ),
          if (organization != null && selectOrganization != null) ...[
            const SizedBox(width: 12),
            Container(width: 1, height: 20, color: AppColors.border),
            const SizedBox(width: 12),
            Expanded(
              child: Align(
                alignment: Alignment.centerLeft,
                child: OrganizationSwitcher(
                  currentOrganization: organization,
                  organizations: organizations,
                  onSelect: selectOrganization,
                ),
              ),
            ),
          ] else
            const Spacer(),
          const SizedBox(width: 8),
          _PersonalMenu(openUrl: openUrl, onLogout: onLogout),
        ],
      ),
    );
  }
}

class _PersonalMenu extends StatelessWidget {
  const _PersonalMenu({required this.openUrl, this.onLogout});

  final UrlOpener openUrl;
  final VoidCallback? onLogout;

  @override
  Widget build(BuildContext context) {
    return PopupMenuButton<String>(
      tooltip: '个人菜单',
      onSelected: (value) {
        if (value == 'account') {
          openUrl(AppLinks.personalAccount);
          ScaffoldMessenger.of(context).showSnackBar(
            const SnackBar(content: Text('已在新标签页打开身份云 Lite 查看个人账号')),
          );
        } else if (value == 'logout') {
          onLogout?.call();
        }
      },
      itemBuilder: (context) => [
        const PopupMenuItem<String>(
          value: 'account',
          child: Text('个人账号', style: TextStyle(fontSize: 14)),
        ),
        if (onLogout != null) ...const [
          PopupMenuDivider(),
          PopupMenuItem<String>(
            value: 'logout',
            child: Text('退出登录', style: TextStyle(fontSize: 14)),
          ),
        ],
      ],
      child: const Padding(
        padding: EdgeInsets.symmetric(horizontal: 8, vertical: 6),
        child: Row(
          mainAxisSize: MainAxisSize.min,
          children: [
            Icon(
              Icons.account_circle_outlined,
              size: 20,
              color: AppColors.textSecondary,
            ),
            SizedBox(width: 6),
            Text(
              '个人菜单',
              style: TextStyle(fontSize: 14, color: AppColors.textBody),
            ),
            Icon(Icons.expand_more, size: 18, color: AppColors.textSecondary),
          ],
        ),
      ),
    );
  }
}
