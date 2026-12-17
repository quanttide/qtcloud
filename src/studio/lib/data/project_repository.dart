import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/category.dart';
import '../models/project.dart';
import '../models/resource.dart';
import 'repository_exception.dart';

/// 写入资源时 ETag 与当前对象不符。
class ResourceConflictException extends RepositoryException {
  const ResourceConflictException(super.message, {super.statusCode = 409})
    : super(kind: RepositoryErrorKind.conflict);
}

/// 项目、类别与资源数据源，对应 Provider 云 API 2.0 第 6 至 8 节。
abstract class ProjectRepository {
  Future<List<Project>> listProjects(String organizationId);

  Future<Project?> findProject(String organizationId, String projectName);

  Future<Project> createProject(
    String organizationId, {
    required String name,
    required String title,
    required String description,
  });

  Future<List<Category>> listCategories(
    String organizationId,
    String projectName,
  );

  Future<List<CategoryVocabulary>> listCategoryVocabulary(
    String organizationId,
    String projectName,
  );

  Future<Category> enableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  );

  Future<void> disableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  );

  Future<ResourcePage> listResources(
    String organizationId,
    String projectName,
    String categoryName, {
    String? cursor,
    int limit = 5,
  });

  Future<Resource> getResource(
    String organizationId,
    String projectName,
    String categoryName,
    String resourceName,
  );

  Future<Resource> putResource(
    String organizationId,
    String projectName,
    String categoryName,
    String resourceName,
    String content, {
    String? ifMatch,
  });
}

/// Provider 项目 / 类别 / 资源接口适配。
class ProviderProjectRepository extends ProjectRepository {
  ProviderProjectRepository({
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

  Uri _uri(String path, [Map<String, String>? query]) {
    final normalized = baseUrl.replaceAll(RegExp(r'/+$'), '');
    final uri = Uri.parse('$normalized$path');
    if (query == null || query.isEmpty) {
      return uri;
    }
    return uri.replace(queryParameters: query);
  }

  Map<String, String> _headers(
    String? organizationId, {
    String? contentType,
    String? ifMatch,
  }) {
    return {
      'Authorization': ?_authorizationHeader,
      if (organizationId != null && organizationId.isNotEmpty)
        'X-Qtcloud-Tenant': organizationId,
      'Content-Type': ?contentType,
      if (ifMatch != null && ifMatch.isNotEmpty) 'If-Match': ifMatch,
    };
  }

  Future<http.Response> _send(
    String action,
    Future<http.Response> Function() request,
  ) async {
    try {
      return await request();
    } catch (error) {
      throw repositoryExceptionFromError(error, action: action);
    }
  }

  Object? _decode(http.Response response, String action) {
    try {
      return jsonDecode(utf8.decode(response.bodyBytes));
    } catch (_) {
      throw repositoryMalformedError(action: action);
    }
  }

  void _expectStatus(http.Response response, Set<int> expected, String action) {
    if (!expected.contains(response.statusCode)) {
      if (response.statusCode == 401) {
        onUnauthorized?.call();
      }
      throw repositoryExceptionForStatus(response.statusCode, action: action);
    }
  }

  @override
  Future<List<Project>> listProjects(String organizationId) async {
    final response = await _send(
      '获取项目列表',
      () => _client.get(
        _uri('/projects', {'withCounts': '1'}),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '获取项目列表');
    final decoded = _decode(response, '获取项目列表');
    if (decoded is! Map<String, dynamic> || decoded['projects'] is! List) {
      throw repositoryMalformedError(action: '获取项目列表');
    }
    return (decoded['projects'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Project.fromJson)
        .toList();
  }

  @override
  Future<Project?> findProject(
    String organizationId,
    String projectName,
  ) async {
    final response = await _send(
      '获取项目',
      () => _client.get(
        _uri('/projects/${Uri.encodeComponent(projectName)}', {
          'withCounts': '1',
        }),
        headers: _headers(organizationId),
      ),
    );
    if (response.statusCode == 404) {
      return null;
    }
    _expectStatus(response, {200}, '获取项目');
    final decoded = _decode(response, '获取项目');
    if (decoded is! Map<String, dynamic>) {
      throw repositoryMalformedError(action: '获取项目');
    }
    return Project.fromJson(decoded);
  }

  @override
  Future<Project> createProject(
    String organizationId, {
    required String name,
    required String title,
    required String description,
  }) async {
    final response = await _send(
      '创建项目',
      () => _client.post(
        _uri('/projects'),
        headers: _headers(
          organizationId,
          contentType: 'application/json; charset=utf-8',
        ),
        body: jsonEncode({
          'name': name,
          'title': title,
          'description': description,
        }),
      ),
    );
    _expectStatus(response, {200, 201}, '创建项目');
    final decoded = _decode(response, '创建项目');
    if (decoded is! Map<String, dynamic>) {
      throw repositoryMalformedError(action: '创建项目');
    }
    return Project.fromJson(decoded);
  }

  @override
  Future<List<Category>> listCategories(
    String organizationId,
    String projectName,
  ) async {
    final response = await _send(
      '获取项目分类',
      () => _client.get(
        _uri('/projects/${Uri.encodeComponent(projectName)}/categories', {
          'withCounts': '1',
        }),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '获取项目分类');
    final decoded = _decode(response, '获取项目分类');
    if (decoded is! Map<String, dynamic> || decoded['categories'] is! List) {
      throw repositoryMalformedError(action: '获取项目分类');
    }
    return (decoded['categories'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Category.fromJson)
        .toList();
  }

  @override
  Future<List<CategoryVocabulary>> listCategoryVocabulary(
    String organizationId,
    String projectName,
  ) async {
    final response = await _send(
      '获取类别词表',
      () => _client.get(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/available',
        ),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '获取类别词表');
    final decoded = _decode(response, '获取类别词表');
    if (decoded is! Map<String, dynamic> || decoded['categories'] is! List) {
      throw repositoryMalformedError(action: '获取类别词表');
    }
    return (decoded['categories'] as List)
        .whereType<Map<String, dynamic>>()
        .map(CategoryVocabulary.fromJson)
        .toList();
  }

  @override
  Future<Category> enableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  ) async {
    final response = await _send(
      '启用分类',
      () => _client.put(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/'
          '${Uri.encodeComponent(categoryName)}',
        ),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '启用分类');
    final decoded = _decode(response, '启用分类');
    if (decoded is! Map<String, dynamic>) {
      throw repositoryMalformedError(action: '启用分类');
    }
    return Category.fromJson(decoded);
  }

  @override
  Future<void> disableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  ) async {
    final response = await _send(
      '停用分类',
      () => _client.delete(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/'
          '${Uri.encodeComponent(categoryName)}',
        ),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200, 204}, '停用分类');
  }

  @override
  Future<ResourcePage> listResources(
    String organizationId,
    String projectName,
    String categoryName, {
    String? cursor,
    int limit = 5,
  }) async {
    final query = <String, String>{'limit': '$limit'};
    if (cursor != null && cursor.isNotEmpty) {
      query['cursor'] = cursor;
    }
    final response = await _send(
      '获取资源列表',
      () => _client.get(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/'
          '${Uri.encodeComponent(categoryName)}/resources',
          query,
        ),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '获取资源列表');
    final decoded = _decode(response, '获取资源列表');
    if (decoded is! Map<String, dynamic> || decoded['resources'] is! List) {
      throw repositoryMalformedError(action: '获取资源列表');
    }
    final resources = (decoded['resources'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Resource.fromJson)
        .toList();
    final nextCursor = decoded['nextCursor']?.toString();
    return ResourcePage(
      resources: resources,
      nextCursor: nextCursor == null || nextCursor.isEmpty ? null : nextCursor,
    );
  }

  @override
  Future<Resource> getResource(
    String organizationId,
    String projectName,
    String categoryName,
    String resourceName,
  ) async {
    final response = await _send(
      '获取资源',
      () => _client.get(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/'
          '${Uri.encodeComponent(categoryName)}/resources/'
          '${Uri.encodeComponent(resourceName)}',
        ),
        headers: _headers(organizationId),
      ),
    );
    _expectStatus(response, {200}, '获取资源');
    final decoded = _decode(response, '获取资源');
    if (decoded is! Map<String, dynamic>) {
      throw repositoryMalformedError(action: '获取资源');
    }
    return Resource.fromJson(decoded);
  }

  @override
  Future<Resource> putResource(
    String organizationId,
    String projectName,
    String categoryName,
    String resourceName,
    String content, {
    String? ifMatch,
  }) async {
    final response = await _send(
      '保存资源',
      () => _client.put(
        _uri(
          '/projects/${Uri.encodeComponent(projectName)}/categories/'
          '${Uri.encodeComponent(categoryName)}/resources/'
          '${Uri.encodeComponent(resourceName)}',
        ),
        headers: _headers(
          organizationId,
          contentType: 'text/markdown; charset=utf-8',
          ifMatch: ifMatch,
        ),
        body: utf8.encode(content),
      ),
    );
    if (response.statusCode == 409) {
      throw const ResourceConflictException('资源已被其他人修改，请重新加载后再保存。');
    }
    _expectStatus(response, {200}, '保存资源');
    final decoded = _decode(response, '保存资源');
    if (decoded is! Map<String, dynamic>) {
      throw repositoryMalformedError(action: '保存资源');
    }
    return Resource.fromJson(decoded);
  }

  void close() => _client.close();
}
