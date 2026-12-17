/// Studio 路由路径集中定义，第一阶段使用 Hash 路由（见 GoRouter 默认策略）。
class AppRoutes {
  const AppRoutes._();

  static const String home = '/';
  static const String workspaces = '/workspaces';

  static String overview(String tenantId) =>
      '/workspaces/${Uri.encodeComponent(tenantId)}/overview';

  static String products(String tenantId) =>
      '/workspaces/${Uri.encodeComponent(tenantId)}/products';

  static String members(String tenantId) =>
      '/workspaces/${Uri.encodeComponent(tenantId)}/members';

  static String settings(String tenantId) =>
      '/workspaces/${Uri.encodeComponent(tenantId)}/settings';
}
