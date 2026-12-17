import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/organization.dart';
import '../models/tenant.dart';
import 'repository_exception.dart';

/// 工作空间数据源。页面只依赖这个接口，后续可直接替换为 Provider 适配实现。
abstract class WorkspaceRepository {
  /// 实现是否来自本地 Mock，界面据此诚实标注演示数据。
  bool get isDemoData => false;

  Future<List<Tenant>> listTenants();

  Future<Tenant?> findTenant(String tenantId);

  Future<List<TenantMember>> listMembers(String tenantId);
}

/// Provider 云 API 2.0 的读接口适配（预留）。
///
/// 当前 Provider 的 `GET /tenants` 只返回 `{name, role}`，且尚无
/// `GET /tenants/{tenant}` 与 `GET /tenants/{tenant}/members`；因此本实现只解析
/// 已有字段，成员接口显式拒绝，待 Provider 按开发者设计补齐扩展后再启用。
class ProviderWorkspaceRepository extends WorkspaceRepository {
  ProviderWorkspaceRepository({
    required this.baseUrl,
    http.Client? client,
    this.authorization,
  }) : _client = client ?? http.Client();

  final String baseUrl;
  final String? authorization;
  final http.Client _client;

  Uri _uri(String path) {
    final normalized = baseUrl.replaceAll(RegExp(r'/+$'), '');
    return Uri.parse('$normalized$path');
  }

  Map<String, String> get _headers => {
    if (authorization != null && authorization!.isNotEmpty)
      'Authorization': authorization!,
  };

  @override
  Future<List<Tenant>> listTenants() async {
    final response = await _client.get(_uri('/tenants'), headers: _headers);
    if (response.statusCode != 200) {
      throw RepositoryException('GET /tenants 返回 ${response.statusCode}');
    }
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic> || decoded['tenants'] is! List) {
      throw const RepositoryException('GET /tenants 响应格式不合法');
    }
    return (decoded['tenants'] as List).whereType<Map<String, dynamic>>().map((
      item,
    ) {
      final name = (item['name'] ?? '').toString();
      final rawOrganization = item['organization'];
      final organization = rawOrganization is Map<String, dynamic>
          ? Organization.fromJson(rawOrganization)
          : const Organization(id: 'unassigned', name: '未归属组织');
      final rawProducts = item['products'];
      return Tenant(
        id: name,
        title: (item['title'] ?? name).toString(),
        description: item['description']?.toString(),
        organization: organization,
        role: (item['role'] ?? 'member').toString(),
        status: (item['status'] ?? 'active').toString(),
        productIds: rawProducts is List
            ? rawProducts.map((item) => item.toString()).toList()
            : const [],
      );
    }).toList();
  }

  @override
  Future<Tenant?> findTenant(String tenantId) async {
    final tenants = await listTenants();
    for (final tenant in tenants) {
      if (tenant.id == tenantId) {
        return tenant;
      }
    }
    return null;
  }

  @override
  Future<List<TenantMember>> listMembers(String tenantId) async {
    throw UnsupportedError(
      'Provider v2.0 尚无 GET /tenants/{tenant}/members，成员数据待接口补齐',
    );
  }

  void close() => _client.close();
}

/// 本地 Mock 工作空间实现，供 0.1.0-alpha.3 跑通界面与交互闭环。
class MockWorkspaceRepository extends WorkspaceRepository {
  MockWorkspaceRepository({
    List<Tenant>? tenants,
    Map<String, List<TenantMember>>? members,
  }) : _tenants = List.unmodifiable(tenants ?? _defaultTenants),
       _members = Map.unmodifiable(members ?? _defaultMembers());

  final List<Tenant> _tenants;
  final Map<String, List<TenantMember>> _members;

  @override
  bool get isDemoData => true;

  @override
  Future<List<Tenant>> listTenants() async => List.unmodifiable(_tenants);

  @override
  Future<Tenant?> findTenant(String tenantId) async {
    for (final tenant in _tenants) {
      if (tenant.id == tenantId) {
        return tenant;
      }
    }
    return null;
  }

  @override
  Future<List<TenantMember>> listMembers(String tenantId) async {
    return List.unmodifiable(_members[tenantId] ?? const <TenantMember>[]);
  }

  static const List<Tenant> _defaultTenants = <Tenant>[
    Tenant(
      id: 'example-tenant',
      title: '创始团队',
      description: '示例工作空间：演示多工作空间界面与产品入口',
      organization: Organization(id: 'example-org', name: '示例组织'),
      role: 'owner',
      status: 'active',
      productIds: ['auth', 'course'],
    ),
    Tenant(
      id: 'example-internal',
      title: '内部研发',
      description: '示例工作空间：只启用身份云管理后台',
      organization: Organization(id: 'example-org', name: '示例组织'),
      role: 'member',
      status: 'active',
      productIds: ['auth'],
    ),
  ];

  static Map<String, List<TenantMember>> _defaultMembers() {
    List<TenantMember> buildMembers(String tenantId, int total) {
      final admins = <TenantMember>[
        TenantMember(
          id: '$tenantId-owner',
          name: '负责人',
          email: 'owner@example.com',
          role: 'owner',
        ),
        TenantMember(
          id: '$tenantId-admin',
          name: '管理员',
          email: 'admin@example.com',
          role: 'admin',
        ),
      ];
      final ordinary = <TenantMember>[
        for (var index = 1; index <= total - admins.length; index++)
          TenantMember(
            id: '$tenantId-member-$index',
            name: '成员 ${index.toString().padLeft(2, '0')}',
            email: 'member${index.toString().padLeft(2, '0')}@example.com',
            role: 'member',
          ),
      ];
      return [...admins, ...ordinary];
    }

    return {
      'example-tenant': buildMembers('example-tenant', 12),
      'example-internal': buildMembers('example-internal', 5),
    };
  }
}
