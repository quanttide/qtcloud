String _roleLabel(String role) {
  return switch (role) {
    'owner' => '所有者',
    'admin' => '管理员',
    'member' => '成员',
    _ => role,
  };
}

/// 组织（Organization）是 Studio 的第一层组织单位，下方挂项目看板与产品看板。
///
/// 在 Provider 中对应租户（`X-Qtcloud-Tenant`），当前版本将租户映射为组织。
class Organization {
  const Organization({
    required this.id,
    required this.name,
    this.description,
    this.role = 'member',
    this.status = 'active',
  });

  final String id;
  final String name;
  final String? description;
  final String role;
  final String status;

  String get roleLabel => _roleLabel(role);

  String get statusLabel => switch (status) {
    'active' => '正常',
    _ => status,
  };

  factory Organization.fromJson(Map<String, dynamic> json) {
    final id = (json['id'] ?? json['name'] ?? '').toString();
    return Organization(
      id: id,
      name: (json['name'] ?? json['title'] ?? id).toString(),
      description: json['description']?.toString(),
      role: (json['role'] ?? 'member').toString(),
      status: (json['status'] ?? 'active').toString(),
    );
  }

  Map<String, dynamic> toJson() => {'id': id, 'name': name};
}
