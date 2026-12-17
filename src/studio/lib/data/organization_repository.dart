import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/organization.dart';
import 'repository_exception.dart';

/// 组织数据源。
abstract class OrganizationRepository {
  Future<List<Organization>> listOrganizations();

  Future<Organization?> findOrganization(String organizationId);
}

/// Provider 云 API 2.0 读接口适配。
///
/// Provider 当前以租户（`GET /tenants`、`X-Qtcloud-Tenant`）作为隔离单位，
/// Studio 暂将租户映射为组织。
class ProviderOrganizationRepository extends OrganizationRepository {
  ProviderOrganizationRepository({
    required this.baseUrl,
    http.Client? client,
    this.authorization,
    this.authorizationProvider,
    this.onUnauthorized,
  }) : _client = client ?? http.Client();

  final String baseUrl;
  final String? authorization;
  final String? Function()? authorizationProvider;
  final void Function()? onUnauthorized;
  final http.Client _client;

  String? get _authorizationHeader {
    final provided = authorizationProvider?.call();
    if (provided != null && provided.isNotEmpty) {
      return provided;
    }
    if (authorization != null && authorization!.isNotEmpty) {
      return authorization;
    }
    return null;
  }

  Uri _uri(String path) {
    final normalized = baseUrl.replaceAll(RegExp(r'/+$'), '');
    return Uri.parse('$normalized$path');
  }

  Map<String, String> get _headers => {'Authorization': ?_authorizationHeader};

  @override
  Future<List<Organization>> listOrganizations() async {
    final http.Response response;
    try {
      response = await _client.get(_uri('/tenants'), headers: _headers);
    } catch (error) {
      throw repositoryExceptionFromError(error, action: '获取组织列表');
    }
    if (response.statusCode != 200) {
      if (response.statusCode == 401) {
        onUnauthorized?.call();
      }
      throw repositoryExceptionForStatus(response.statusCode, action: '获取组织列表');
    }
    final Object? decoded;
    try {
      decoded = jsonDecode(utf8.decode(response.bodyBytes));
    } catch (_) {
      throw repositoryMalformedError(action: '获取组织列表');
    }
    if (decoded is! Map<String, dynamic> || decoded['tenants'] is! List) {
      throw repositoryMalformedError(action: '获取组织列表');
    }
    return (decoded['tenants'] as List).whereType<Map<String, dynamic>>().map((
      item,
    ) {
      final name = (item['name'] ?? '').toString();
      return Organization(
        id: name,
        name: (item['title'] ?? name).toString(),
        description: item['description']?.toString(),
        role: (item['role'] ?? 'member').toString(),
        status: (item['status'] ?? 'active').toString(),
      );
    }).toList();
  }

  @override
  Future<Organization?> findOrganization(String organizationId) async {
    final organizations = await listOrganizations();
    for (final organization in organizations) {
      if (organization.id == organizationId) {
        return organization;
      }
    }
    return null;
  }

  void close() => _client.close();
}
