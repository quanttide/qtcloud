/// 组织是工作空间的归属信息，只用于分组与展示，不隐式产生访问权限。
class Organization {
  const Organization({required this.id, required this.name});

  final String id;
  final String name;

  factory Organization.fromJson(Map<String, dynamic> json) {
    final id = json['id']?.toString() ?? '';
    return Organization(id: id, name: json['name']?.toString() ?? id);
  }

  Map<String, dynamic> toJson() => {'id': id, 'name': name};
}
