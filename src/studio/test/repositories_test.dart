import 'dart:convert';

import 'package:flutter_test/flutter_test.dart';
import 'package:http/http.dart' as http;
import 'package:http/testing.dart';
import 'package:qtcloud_studio/data/product_repository.dart';
import 'package:qtcloud_studio/data/recent_visits.dart';
import 'package:qtcloud_studio/data/repository_exception.dart';
import 'package:qtcloud_studio/data/workspace_repository.dart';
import 'package:qtcloud_studio/models/product.dart';

http.Response _jsonResponse(Object body, int statusCode) {
  return http.Response.bytes(
    utf8.encode(jsonEncode(body)),
    statusCode,
    headers: {'content-type': 'application/json; charset=utf-8'},
  );
}

void main() {
  group('MockWorkspaceRepository', () {
    test('默认返回两个同组织的示例工作空间', () async {
      final repository = MockWorkspaceRepository();
      expect(repository.isDemoData, isTrue);

      final tenants = await repository.listTenants();
      expect(tenants.map((tenant) => tenant.id), [
        'example-tenant',
        'example-internal',
      ]);
      expect(tenants.first.organization.id, tenants.last.organization.id);
      expect(tenants.first.productCount, 2);
      expect(tenants.last.productCount, 1);
    });

    test('findTenant 命中与未命中', () async {
      final repository = MockWorkspaceRepository();
      final found = await repository.findTenant('example-tenant');
      expect(found?.title, '创始团队');
      expect(await repository.findTenant('missing'), isNull);
    });

    test('listMembers 返回成员与角色分布', () async {
      final repository = MockWorkspaceRepository();
      final members = await repository.listMembers('example-tenant');
      expect(members, hasLength(12));
      expect(members.where((member) => member.isAdmin), hasLength(2));
      expect(members.where((member) => !member.isAdmin), hasLength(10));
      expect(await repository.listMembers('missing'), isEmpty);
    });

    test('可注入空工作空间列表', () async {
      final repository = MockWorkspaceRepository(tenants: const []);
      expect(await repository.listTenants(), isEmpty);
    });
  });

  group('MockProductRepository', () {
    test('平台目录按 order 升序且仅身份云可访问', () async {
      final repository = MockProductRepository();
      expect(repository.isDemoData, isTrue);
      final products = await repository.listStudioProducts();
      expect(products.map((product) => product.id), ['auth', 'course']);
      expect(products.first.isLive, isTrue);
      expect(products.last.isLive, isFalse);
    });

    test('租户可用范围按注入映射过滤', () async {
      final repository = MockProductRepository();
      final tenantProducts = await repository.listTenantProducts(
        'example-tenant',
      );
      final internalProducts = await repository.listTenantProducts(
        'example-internal',
      );
      expect(tenantProducts.map((product) => product.id), ['auth', 'course']);
      expect(internalProducts.map((product) => product.id), ['auth']);
      expect(await repository.listTenantProducts('missing'), isEmpty);
    });
  });

  group('RecentVisitsController', () {
    const auth = Product(
      id: 'auth',
      name: '身份云',
      description: '账号管理',
      url: 'https://studio.auth.cloud.quanttide.com/',
      status: 'live',
    );
    const course = Product(
      id: 'course',
      name: '课程云',
      description: '规划中',
      status: 'planned',
    );

    test('只记录可访问产品，重复访问去重并置顶', () {
      final controller = RecentVisitsController();
      var notifications = 0;
      controller.addListener(() => notifications++);

      controller.record('t1', course);
      expect(controller.forTenant('t1'), isEmpty);
      expect(notifications, 0);

      controller.record('t1', auth, now: DateTime(2026, 12, 17, 9));
      expect(controller.forTenant('t1'), hasLength(1));
      expect(notifications, 1);

      const other = Product(
        id: 'other',
        name: '其他云',
        description: '说明',
        url: 'https://studio.other.cloud.quanttide.com/',
        status: 'live',
      );
      controller.record('t1', other);
      controller.record('t1', auth);
      final visits = controller.forTenant('t1');
      expect(visits.map((visit) => visit.product.id), ['auth', 'other']);
      expect(controller.forTenant('t2'), isEmpty);
    });

    test('每租户最多保留 8 条', () {
      final controller = RecentVisitsController();
      for (var index = 0; index < 10; index++) {
        controller.record(
          't1',
          Product(
            id: 'p$index',
            name: '产品 $index',
            description: '说明',
            url: 'https://studio.example.com/$index',
            status: 'live',
          ),
        );
      }
      final visits = controller.forTenant('t1');
      expect(visits, hasLength(8));
      expect(visits.first.product.id, 'p9');
    });

    test('clearTenant 清空指定租户', () {
      final controller = RecentVisitsController();
      controller.record('t1', auth);
      controller.clearTenant('t1');
      expect(controller.forTenant('t1'), isEmpty);
    });
  });

  group('ProviderProductRepository', () {
    test('解析 GET /products?surface=studio 并携带鉴权头', () async {
      late http.Request captured;
      final client = MockClient((request) async {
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
      });
      final repository = ProviderProductRepository(
        baseUrl: 'https://provider.example.com/',
        client: client,
        authorization: 'Bearer demo',
      );

      final products = await repository.listStudioProducts();
      expect(
        captured.url.toString(),
        'https://provider.example.com/products?surface=studio',
      );
      expect(captured.headers['Authorization'], 'Bearer demo');
      expect(products, hasLength(1));
      expect(products.first.id, 'auth');
      expect(products.first.isLive, isTrue);
      expect(repository.isDemoData, isFalse);
    });

    test('非 200 与格式错误均抛 RepositoryException', () async {
      final notFound = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 404),
        ),
      );
      await expectLater(
        notFound.listStudioProducts(),
        throwsA(isA<RepositoryException>()),
      );

      final malformed = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'not': 'a list'}, 200),
        ),
      );
      await expectLater(
        malformed.listStudioProducts(),
        throwsA(isA<RepositoryException>()),
      );
    });

    test('租户产品投影缺失时显式拒绝', () async {
      final repository = ProviderProductRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient((request) async => _jsonResponse([], 200)),
      );
      await expectLater(
        repository.listTenantProducts('example-tenant'),
        throwsA(isA<UnsupportedError>()),
      );
    });
  });

  group('ProviderWorkspaceRepository', () {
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
      final repository = ProviderWorkspaceRepository(
        baseUrl: 'https://provider.example.com/',
        client: client,
        authorization: 'Bearer demo',
      );

      final tenants = await repository.listTenants();
      expect(captured.url.toString(), 'https://provider.example.com/tenants');
      expect(captured.headers['Authorization'], 'Bearer demo');
      expect(tenants, hasLength(1));
      expect(tenants.first.id, 'example-tenant');
      expect(tenants.first.title, 'example-tenant');
      expect(tenants.first.organization.id, 'unassigned');
      expect(tenants.first.roleLabel, '所有者');

      final found = await repository.findTenant('example-tenant');
      expect(found?.id, 'example-tenant');
      expect(await repository.findTenant('missing'), isNull);
    });

    test('非 200 与格式错误均抛 RepositoryException', () async {
      final unauthorized = ProviderWorkspaceRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'error': 'x'}, 401),
        ),
      );
      await expectLater(
        unauthorized.listTenants(),
        throwsA(isA<RepositoryException>()),
      );

      final malformed = ProviderWorkspaceRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'tenants': 'x'}, 200),
        ),
      );
      await expectLater(
        malformed.listTenants(),
        throwsA(isA<RepositoryException>()),
      );
    });

    test('成员接口缺失时显式拒绝', () async {
      final repository = ProviderWorkspaceRepository(
        baseUrl: 'https://provider.example.com',
        client: MockClient(
          (request) async => _jsonResponse({'tenants': []}, 200),
        ),
      );
      await expectLater(
        repository.listMembers('example-tenant'),
        throwsA(isA<UnsupportedError>()),
      );
    });
  });
}
