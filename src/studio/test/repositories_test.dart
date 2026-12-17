import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_studio/data/auth_repository.dart';
import 'package:qtcloud_studio/data/product_repository.dart';
import 'package:qtcloud_studio/data/project_repository.dart';
import 'package:qtcloud_studio/data/repository_exception.dart';
import 'package:qtcloud_studio/data/organization_repository.dart';

http.Response _jsonResponse(Object body, int statusCode) {
  return http.Response.bytes(
    utf8.encode(jsonEncode(body)),
    statusCode,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );
}

void main() {
  group('ProviderProjectRepository', () {
    test('GET /projects 携带鉴权与租户头并解析计数', () async {
      late http.Request captured;
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com/',
        authorization: 'Bearer demo',
        client: MockClient((request) async {
          captured = request;
          return _jsonResponse({
            'tenant': 'example-tenant',
            'projects': [
              {
                'name': 'identity',
                'title': '身份云',
                'description': '账号与认证',
                'categories': ['docs'],
                'createdAt': '2026-11-02T10:00:00+08:00',
                'resources': 7,
                'updatedAt': '2026-12-17T10:00:00+08:00',
                'counted': true,
              },
            ],
          }, 200);
        }),
      );

      final projects = await repository.listProjects('example-tenant');
      expect(
        captured.url.toString(),
        'https://provider.example.com/projects?withCounts=1',
      );
      expect(captured.headers['Authorization'], 'Bearer demo');
      expect(captured.headers['X-Qtcloud-Tenant'], 'example-tenant');
      expect(projects, hasLength(1));
      expect(projects.first.resourceCount, 7);
    });

    test('findProject 404 返回 null，其余错误抛出可读信息', () async {
      final notFound = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({
            'error': {'code': 'not_found', 'message': '项目不存在'},
          }, 404),
        ),
      );
      expect(await notFound.findProject('example-tenant', 'demo'), isNull);

      final malformed = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient((request) async => _jsonResponse({'x': 1}, 200)),
      );
      await expectLater(
        malformed.listProjects('example-tenant'),
        throwsA(isA<RepositoryException>()),
      );
    });

    test('POST /projects 发送请求体并解析返回项目', () async {
      late http.Request captured;
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient((request) async {
          captured = request;
          return _jsonResponse({
            'name': 'new-project',
            'title': '新项目',
            'description': '说明',
            'categories': [],
            'createdAt': '2026-12-17T10:00:00+08:00',
            'updatedAt': '2026-12-17T10:00:00+08:00',
          }, 201);
        }),
      );
      final created = await repository.createProject(
        'example-tenant',
        name: 'new-project',
        title: '新项目',
        description: '说明',
      );
      expect(captured.method, 'POST');
      expect(captured.headers['X-Qtcloud-Tenant'], 'example-tenant');
      expect(jsonDecode(captured.body)['name'], 'new-project');
      expect(created.title, '新项目');
    });

    test('类别列表、词表与启停端点', () async {
      final requests = <String>[];
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient((request) async {
          requests.add('${request.method} ${request.url.path}');
          if (request.url.path.endsWith('/categories/available')) {
            return _jsonResponse({
              'categories': [
                {'name': 'docs', 'title': '文档', 'description': '产品文档'},
              ],
            }, 200);
          }
          if (request.url.path.endsWith('/categories') &&
              request.method == 'GET') {
            return _jsonResponse({
              'categories': [
                {
                  'name': 'docs',
                  'title': '文档',
                  'resources': 6,
                  'updatedAt': '2026-12-17T10:00:00+08:00',
                  'counted': true,
                },
              ],
            }, 200);
          }
          if (request.method == 'PUT') {
            return _jsonResponse({
              'name': 'roadmap',
              'title': '路线',
              'resources': 0,
            }, 200);
          }
          return http.Response('', 204);
        }),
      );

      final categories = await repository.listCategories(
        'example-tenant',
        'identity',
      );
      expect(categories.single.resourceCount, 6);
      expect(requests.first, 'GET /projects/identity/categories');

      final vocabulary = await repository.listCategoryVocabulary(
        'example-tenant',
        'identity',
      );
      expect(vocabulary.single.name, 'docs');

      final enabled = await repository.enableCategory(
        'example-tenant',
        'identity',
        'roadmap',
      );
      expect(enabled.name, 'roadmap');
      await repository.disableCategory('example-tenant', 'identity', 'roadmap');
      expect(
        requests,
        contains('DELETE /projects/identity/categories/roadmap'),
      );
    });

    test('资源列表、详情与带 If-Match 的写入', () async {
      http.Request? putRequest;
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient((request) async {
          if (request.method == 'PUT') {
            putRequest = request;
            return _jsonResponse({
              'name': 'getting-started.md',
              'size': 20,
              'etag': 'E2',
              'updatedAt': '2026-12-17T15:02:00+08:00',
            }, 200);
          }
          if (request.url.path.endsWith('/resources/getting-started.md')) {
            return _jsonResponse({
              'name': 'getting-started.md',
              'size': 20,
              'etag': 'E1',
              'updatedAt': '2026-12-17T09:12:00+08:00',
              'contentType': 'text/markdown; charset=utf-8',
              'content': '# 快速开始\n',
            }, 200);
          }
          return _jsonResponse({
            'resources': [
              {
                'name': 'getting-started.md',
                'size': 20,
                'etag': 'E1',
                'updatedAt': '2026-12-17T09:12:00+08:00',
              },
            ],
            'nextCursor': 'cursor-2',
          }, 200);
        }),
      );

      final page = await repository.listResources(
        'example-tenant',
        'identity',
        'docs',
        cursor: 'cursor-1',
        limit: 5,
      );
      expect(page.resources.single.name, 'getting-started.md');
      expect(page.nextCursor, 'cursor-2');

      final resource = await repository.getResource(
        'example-tenant',
        'identity',
        'docs',
        'getting-started.md',
      );
      expect(resource.content, '# 快速开始\n');

      final saved = await repository.putResource(
        'example-tenant',
        'identity',
        'docs',
        'getting-started.md',
        '# 新内容\n',
        ifMatch: 'E1',
      );
      expect(saved.etag, 'E2');
      expect(putRequest?.headers['If-Match'], 'E1');
      expect(
        putRequest?.headers['Content-Type'],
        'text/markdown; charset=utf-8',
      );
      expect(utf8.decode(putRequest!.bodyBytes), '# 新内容\n');
    });

    test('写入冲突 409 抛出 ResourceConflictException', () async {
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({
            'error': {'code': 'etag_mismatch', 'message': 'etag 不匹配'},
          }, 409),
        ),
      );
      await expectLater(
        repository.putResource(
          'example-tenant',
          'identity',
          'docs',
          'faq.md',
          '# x',
          ifMatch: 'old',
        ),
        throwsA(isA<ResourceConflictException>()),
      );
    });

    test('409 冲突展示可读提示且不泄露上游原文', () async {
      final repository = ProviderProjectRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({
            'error': {
              'code': 'etag_mismatch',
              'message': 'raw upstream detail',
            },
          }, 409),
        ),
      );
      try {
        await repository.putResource(
          'example-tenant',
          'identity',
          'docs',
          'faq.md',
          '# x',
          ifMatch: 'old',
        );
        fail('应当抛出 ResourceConflictException');
      } on ResourceConflictException catch (error) {
        expect(error.message, contains('已被其他人修改'));
        expect(error.message, isNot(contains('raw upstream detail')));
        expect(error.message, isNot(contains('409')));
      }
    });
  });

  group('ProviderProductRepository', () {
    test('GET /products?surface=studio 解析产品入口清单', () async {
      late http.Request captured;
      final repository = ProviderProductRepository(
        baseUrl: 'https://provider.example.com/',
        authorization: 'Bearer demo',
        client: MockClient((request) async {
          captured = request;
          return _jsonResponse([
            {
              'id': 'auth',
              'name': '身份云 · 管理后台',
              'description': '账号管理',
              'url': 'https://studio.auth.cloud.quanttide.com/',
              'status': 'live',
            },
          ], 200);
        }),
      );

      final products = await repository.listProducts('example-tenant');
      expect(
        captured.url.toString(),
        'https://provider.example.com/products?surface=studio',
      );
      expect(captured.headers['Authorization'], 'Bearer demo');
      expect(products, hasLength(1));
      expect(products.first.id, 'auth');
      expect(products.first.statusLabel, '可访问');
      expect(products.first.url, 'https://studio.auth.cloud.quanttide.com/');

      final found = await repository.findProduct('example-tenant', 'auth');
      expect(found?.name, '身份云 · 管理后台');
      expect(await repository.findProduct('example-tenant', 'missing'), isNull);
    });

    test('非 200 与格式错误均抛 RepositoryException', () async {
      final unavailable = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 500),
        ),
      );
      await expectLater(
        unavailable.listProducts('example-tenant'),
        throwsA(isA<RepositoryException>()),
      );

      final malformed = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'not': 'a list'}, 200),
        ),
      );
      await expectLater(
        malformed.listProducts('example-tenant'),
        throwsA(isA<RepositoryException>()),
      );
    });

    test('非 200 状态映射为可读提示', () async {
      final unavailable = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 500),
        ),
      );
      try {
        await unavailable.listProducts('example-tenant');
        fail('应当抛出 RepositoryException');
      } on RepositoryException catch (error) {
        expect(error.message, contains('服务'));
        expect(error.message, isNot(contains('GET')));
        expect(error.message, isNot(contains('500')));
      }
    });
  });

  group('ProviderOrganizationRepository', () {
    test('解析 GET /tenants 并补齐缺省字段', () async {
      late http.Request captured;
      final client = MockClient((request) async {
        captured = request;
        return _jsonResponse({
          'tenants': [
            {'name': 'example-tenant', 'role': 'owner'},
          ],
        }, 200);
      });
      final repository = ProviderOrganizationRepository(
        baseUrl: 'https://provider.example.com/',
        client: client,
        authorization: 'Bearer demo',
      );

      final organizations = await repository.listOrganizations();
      expect(captured.url.toString(), 'https://provider.example.com/tenants');
      expect(captured.headers['Authorization'], 'Bearer demo');
      expect(organizations.first.id, 'example-tenant');
      expect(organizations.first.name, 'example-tenant');
      expect(organizations.first.roleLabel, '所有者');
    });

    test('非 200 与格式错误均抛 RepositoryException', () async {
      final unauthorized = ProviderOrganizationRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 401),
        ),
      );
      await expectLater(
        unauthorized.listOrganizations(),
        throwsA(isA<RepositoryException>()),
      );

      final malformed = ProviderOrganizationRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'tenants': 'x'}, 200),
        ),
      );
      await expectLater(
        malformed.listOrganizations(),
        throwsA(isA<RepositoryException>()),
      );
    });

    test('401 展示可读提示且不泄露端点与状态码', () async {
      final repository = ProviderOrganizationRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 401),
        ),
      );
      try {
        await repository.listOrganizations();
        fail('应当抛出 RepositoryException');
      } on RepositoryException catch (error) {
        expect(error.kind, RepositoryErrorKind.unauthorized);
        expect(error.message, contains('登录'));
        expect(error.message, isNot(contains('GET')));
        expect(error.message, isNot(contains('/tenants')));
        expect(error.message, isNot(contains('401')));
      }
    });

    test('401 触发会话失效回调', () async {
      var expired = 0;
      final repository = ProviderOrganizationRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 401),
        ),
        onUnauthorized: () => expired++,
      );
      await expectLater(
        repository.listOrganizations(),
        throwsA(isA<RepositoryException>()),
      );
      expect(expired, 1);
    });

    test('未知异常折叠为通用提示', () {
      expect(
        repositoryErrorMessage(StateError('raw internals')),
        '操作未能完成，请稍后重试。',
      );
      expect(repositoryErrorMessage(Exception('boom')), '操作未能完成，请稍后重试。');
      expect(repositoryErrorMessage(null), '操作未能完成，请稍后重试。');
    });
  });

  group('ProviderAuthRepository', () {
    test('密码登录提交表单并返回令牌', () async {
      late http.Request captured;
      final repository = ProviderAuthRepository(
        baseUrl: 'https://auth.example.com/',
        client: MockClient((request) async {
          captured = request;
          return _jsonResponse({'access_token': 'jwt-token'}, 200);
        }),
      );

      final token = await repository.login(
        username: 'alice',
        password: 'secret',
      );
      expect(token, 'jwt-token');
      expect(captured.url.toString(), 'https://auth.example.com/oauth/token');
      expect(
        captured.headers['Content-Type'],
        startsWith('application/x-www-form-urlencoded'),
      );
      expect(captured.body, contains('grant_type=password'));
      expect(captured.body, contains('username=alice'));
    });

    test('登录失败给出可读提示且不泄露响应原文', () async {
      final repository = ProviderAuthRepository(
        baseUrl: 'https://auth.example.com',
        client: MockClient(
          (request) async => _jsonResponse({
            'error': 'invalid_grant',
            'error_description': 'raw upstream detail',
          }, 400),
        ),
      );
      try {
        await repository.login(username: 'alice', password: 'wrong');
        fail('应当抛出 AuthException');
      } on AuthException catch (error) {
        expect(error.message, contains('账号或密码不正确'));
        expect(error.message, isNot(contains('invalid_grant')));
        expect(error.message, isNot(contains('raw upstream detail')));
        expect(error.message, isNot(contains('400')));
      }
    });
  });
}
