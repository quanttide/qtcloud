import 'package:flutter/material.dart';

import '../theme/app_theme.dart';

enum AppBadgeTone { neutral, primary, success, warning }

class AppBadge extends StatelessWidget {
  const AppBadge({
    super.key,
    required this.label,
    this.tone = AppBadgeTone.neutral,
  });

  final String label;
  final AppBadgeTone tone;

  Color get _background => switch (tone) {
    AppBadgeTone.primary => AppColors.infoBackground,
    AppBadgeTone.success => AppColors.successBackground,
    AppBadgeTone.warning => AppColors.warningBackground,
    AppBadgeTone.neutral => const Color(0xFFF3F4F6),
  };

  Color get _foreground => switch (tone) {
    AppBadgeTone.primary => AppColors.primary,
    AppBadgeTone.success => AppColors.success,
    AppBadgeTone.warning => AppColors.warning,
    AppBadgeTone.neutral => AppColors.textSecondary,
  };

  @override
  Widget build(BuildContext context) {
    return Container(
      padding: const EdgeInsets.symmetric(horizontal: 8, vertical: 4),
      decoration: BoxDecoration(
        color: _background,
        borderRadius: BorderRadius.circular(999),
      ),
      child: Text(
        label,
        style: TextStyle(
          fontSize: 12,
          fontWeight: FontWeight.w600,
          height: 1.2,
          color: _foreground,
        ),
      ),
    );
  }
}
