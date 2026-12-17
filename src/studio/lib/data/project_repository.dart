import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/category.dart';
import '../models/project.dart';
import '../models/resource.dart';
import 'repository_exception.dart';

/// 写入资源时 ETag 与当前对象不符。
class ResourceConflictException extends RepositoryException {
  const ResourceConflictException(super.message);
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

  Future<List<Category>> listCategories(String organizationId, String projectName);

  Future<List<CategoryVocabulary>> listCategoryVocabulary();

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
  }) : _client = client ?? http.Client();

  final String baseUrl;
  final String? authorization;
  final http.Client _client;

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
      if (authorization != null && authorization!.isNotEmpty)
        'Authorization': authorization!,
      if (organizationId != null && organizationId.isNotEmpty) 'X-Qtcloud-Tenant': organizationId,
      'Content-Type': ?contentType,
      if (ifMatch != null && ifMatch.isNotEmpty) 'If-Match': ifMatch,
    };
  }

  String _errorMessage(http.Response response) {
    try {
      final decoded = jsonDecode(utf8.decode(response.bodyBytes));
      if (decoded is Map<String, dynamic>) {
        final error = decoded['error'];
        if (error is Map<String, dynamic> && error['message'] != null) {
          return error['message'].toString();
        }
      }
    } catch (_) {
      // 回落到状态码说明。
    }
    return '请求失败，状态码 ${response.statusCode}';
  }

  void _expectStatus(http.Response response, Set<int> expected, String action) {
    if (!expected.contains(response.statusCode)) {
      throw RepositoryException('$action失败：${_errorMessage(response)}');
    }
  }

  @override
  Future<List<Project>> listProjects(String organizationId) async {
    final response = await _client.get(
      _uri('/projects', {'withCounts': '1'}),
      headers: _headers(organizationId),
    );
    _expectStatus(response, {200}, '获取项目列表');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic> || decoded['projects'] is! List) {
      throw const RepositoryException('GET /projects 响应格式不合法');
    }
    return (decoded['projects'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Project.fromJson)
        .toList();
  }

  @override
  Future<Project?> findProject(String organizationId, String projectName) async {
    final response = await _client.get(
      _uri('/projects/${Uri.encodeComponent(projectName)}', {
        'withCounts': '1',
      }),
      headers: _headers(organizationId),
    );
    if (response.statusCode == 404) {
      return null;
    }
    _expectStatus(response, {200}, '获取项目');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic>) {
      throw const RepositoryException('GET /projects/{project} 响应格式不合法');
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
    final response = await _client.post(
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
    );
    _expectStatus(response, {200, 201}, '创建项目');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic>) {
      throw const RepositoryException('POST /projects 响应格式不合法');
    }
    return Project.fromJson(decoded);
  }

  @override
  Future<List<Category>> listCategories(
    String organizationId,
    String projectName,
  ) async {
    final response = await _client.get(
      _uri('/projects/${Uri.encodeComponent(projectName)}/categories', {
        'withCounts': '1',
      }),
      headers: _headers(organizationId),
    );
    _expectStatus(response, {200}, '获取项目分类');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic> || decoded['categories'] is! List) {
      throw const RepositoryException(
        'GET /projects/{project}/categories 响应格式不合法',
      );
    }
    return (decoded['categories'] as List)
        .whereType<Map<String, dynamic>>()
        .map(Category.fromJson)
        .toList();
  }

  @override
  Future<List<CategoryVocabulary>> listCategoryVocabulary() async {
    final response = await _client.get(
      _uri('/metadata'),
      headers: _headers(null),
    );
    _expectStatus(response, {200}, '获取结构清单');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic> || decoded['categories'] is! List) {
      throw const RepositoryException('GET /metadata 响应格式不合法');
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
    final response = await _client.put(
      _uri(
        '/projects/${Uri.encodeComponent(projectName)}/categories/'
        '${Uri.encodeComponent(categoryName)}',
      ),
      headers: _headers(organizationId),
    );
    _expectStatus(response, {200}, '启用分类');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic>) {
      throw const RepositoryException(
        'PUT /projects/{project}/categories 响应格式不合法',
      );
    }
    return Category.fromJson(decoded);
  }

  @override
  Future<void> disableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  ) async {
    final response = await _client.delete(
      _uri(
        '/projects/${Uri.encodeComponent(projectName)}/categories/'
        '${Uri.encodeComponent(categoryName)}',
      ),
      headers: _headers(organizationId),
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
    final response = await _client.get(
      _uri(
        '/projects/${Uri.encodeComponent(projectName)}/categories/'
        '${Uri.encodeComponent(categoryName)}/resources',
        query,
      ),
      headers: _headers(organizationId),
    );
    _expectStatus(response, {200}, '获取资源列表');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic> || decoded['resources'] is! List) {
      throw const RepositoryException('资源列表响应格式不合法');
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
    final response = await _client.get(
      _uri(
        '/projects/${Uri.encodeComponent(projectName)}/categories/'
        '${Uri.encodeComponent(categoryName)}/resources/'
        '${Uri.encodeComponent(resourceName)}',
      ),
      headers: _headers(organizationId),
    );
    _expectStatus(response, {200}, '获取资源');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic>) {
      throw const RepositoryException('资源详情响应格式不合法');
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
    final response = await _client.put(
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
    );
    if (response.statusCode == 409) {
      throw ResourceConflictException(_errorMessage(response));
    }
    _expectStatus(response, {200}, '保存资源');
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! Map<String, dynamic>) {
      throw const RepositoryException('保存资源响应格式不合法');
    }
    return Resource.fromJson(decoded);
  }

  void close() => _client.close();
}
