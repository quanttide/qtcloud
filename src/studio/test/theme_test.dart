import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/theme/app_theme.dart';

void main() {
  test('全局尺寸常量符合交互设计约束', () {
    expect(AppDimensions.headerHeight, 56);
    expect(AppDimensions.sidebarWidth, 224);
    expect(AppDimensions.maxContentWidth, 1440);
  });

  test('中文正文与辅助文字字号不小于 12px', () {
    final theme = AppTheme.lightTheme;
    final textTheme = theme.textTheme;
    final requiredStyles = <String, double>{
      'displaySmall': 28,
      'headlineSmall': 22,
      'titleLarge': 18,
      'titleMedium': 16,
      'titleSmall': 14,
      'bodyLarge': 16,
      'bodyMedium': 14,
      'bodySmall': 12,
      'labelLarge': 14,
      'labelMedium': 12,
      'labelSmall': 12,
    };
    for (final entry in requiredStyles.entries) {
      final style = switch (entry.key) {
        'displaySmall' => textTheme.displaySmall,
        'headlineSmall' => textTheme.headlineSmall,
        'titleLarge' => textTheme.titleLarge,
        'titleMedium' => textTheme.titleMedium,
        'titleSmall' => textTheme.titleSmall,
        'bodyLarge' => textTheme.bodyLarge,
        'bodyMedium' => textTheme.bodyMedium,
        'bodySmall' => textTheme.bodySmall,
        'labelLarge' => textTheme.labelLarge,
        'labelMedium' => textTheme.labelMedium,
        _ => textTheme.labelSmall,
      };
      expect(style?.fontSize, entry.value, reason: entry.key);
      expect(style!.fontSize!, greaterThanOrEqualTo(12), reason: entry.key);
    }
  });

  test('卡片、背景与主题色符合设计', () {
    final theme = AppTheme.lightTheme;
    expect(theme.scaffoldBackgroundColor, AppColors.pageBackground);
    expect(theme.useMaterial3, isTrue);
    expect(theme.cardTheme.color, AppColors.cardBackground);
    expect(theme.appBarTheme.toolbarHeight, 56);
  });
}
