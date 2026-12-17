/// Studio 路由路径集中定义，第一阶段使用 Hash 路由（见 GoRouter 默认策略）。
class AppRoutes {
  const AppRoutes._();

  static const String home = '/';
  static const String organizations = '/organizations';

  static String overview(String organizationId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/overview';

  static String projects(String organizationId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/projects';

  static String projectNew(String organizationId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/projects/new';

  static String project(String organizationId, String projectName) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/projects/'
      '${Uri.encodeComponent(projectName)}';

  static String projectCategories(String organizationId, String projectName) =>
      '${project(organizationId, projectName)}/categories';

  static String projectResources(
    String organizationId,
    String projectName, {
    String? category,
  }) {
    final base = '${project(organizationId, projectName)}/resources';
    if (category == null || category.isEmpty) {
      return base;
    }
    return '$base?category=${Uri.encodeQueryComponent(category)}';
  }

  static String resourceNew(
    String organizationId,
    String projectName, {
    required String category,
  }) {
    return '${project(organizationId, projectName)}/resources/new'
        '?category=${Uri.encodeQueryComponent(category)}';
  }

  static String resourceEdit(
    String organizationId,
    String projectName,
    String category,
    String resource,
  ) {
    return '${project(organizationId, projectName)}/resources/'
        '${Uri.encodeComponent(resource)}/edit'
        '?category=${Uri.encodeQueryComponent(category)}';
  }

  static String products(String organizationId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/products';

  static String product(String organizationId, String productId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/products/'
      '${Uri.encodeComponent(productId)}';

  static String settings(String organizationId) =>
      '/organizations/${Uri.encodeComponent(organizationId)}/settings';
}
