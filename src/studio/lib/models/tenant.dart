import 'organization.dart';

String _roleLabel(String role) {
  return switch (role) {
    'owner' => '所有者',
    'admin' => '管理员',
    'member' => '成员',
    _ => role,
  };
}

/// 工作空间（Tenant）是 Studio 的第一层组织单位。
class Tenant {
  const Tenant({
    required this.id,
    required this.title,
    this.description,
    required this.organization,
    required this.role,
    this.status = 'active',
    this.productIds = const [],
  });

  final String id;
  final String title;
  final String? description;
  final Organization organization;
  final String role;
  final String status;
  final List<String> productIds;

  String get roleLabel => _roleLabel(role);

  String get statusLabel => switch (status) {
    'active' => '正常',
    _ => status,
  };

  int get productCount => productIds.length;

  factory Tenant.fromJson(Map<String, dynamic> json) {
    final organizationJson = json['organization'];
    final organization = organizationJson is Map<String, dynamic>
        ? Organization.fromJson(organizationJson)
        : Organization(
            id: json['organizationId']?.toString() ?? '',
            name: (json['organizationName'] ?? json['organizationId'] ?? '')
                .toString(),
          );
    final productsJson = json['products'] ?? json['productIds'];
    return Tenant(
      id: (json['id'] ?? json['name'] ?? '').toString(),
      title: (json['title'] ?? json['name'] ?? json['id'] ?? '').toString(),
      description: json['description']?.toString(),
      organization: organization,
      role: (json['role'] ?? 'member').toString(),
      status: (json['status'] ?? 'active').toString(),
      productIds: productsJson is List
          ? productsJson.map((item) => item.toString()).toList()
          : const [],
    );
  }
}

/// 工作空间成员（Tenant Membership），不含组织级未授权成员。
class TenantMember {
  const TenantMember({
    required this.id,
    required this.name,
    required this.email,
    required this.role,
  });

  final String id;
  final String name;
  final String email;
  final String role;

  String get roleLabel => _roleLabel(role);

  bool get isAdmin => role == 'owner' || role == 'admin';

  factory TenantMember.fromJson(Map<String, dynamic> json) {
    return TenantMember(
      id: (json['id'] ?? json['sub'] ?? '').toString(),
      name: (json['name'] ?? '').toString(),
      email: (json['email'] ?? '').toString(),
      role: (json['role'] ?? 'member').toString(),
    );
  }
}
