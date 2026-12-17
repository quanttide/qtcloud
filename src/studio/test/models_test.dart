import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/models/organization.dart';
import 'package:qtcloud_studio/models/product.dart';
import 'package:qtcloud_studio/models/tenant.dart';

void main() {
  group('Organization', () {
    test('fromJson/toJson round-trip', () {
      final organization = Organization.fromJson({
        'id': 'example-org',
        'name': '示例组织',
      });
      expect(organization.id, 'example-org');
      expect(organization.name, '示例组织');
      expect(organization.toJson(), {'id': 'example-org', 'name': '示例组织'});
    });

    test('fromJson 缺 name 时回落到 id', () {
      final organization = Organization.fromJson({'id': 'example-org'});
      expect(organization.name, 'example-org');
    });
  });

  group('Tenant', () {
    test('fromJson 解析完整字段', () {
      final tenant = Tenant.fromJson({
        'id': 'example-tenant',
        'title': '创始团队',
        'description': '示例工作空间',
        'organization': {'id': 'example-org', 'name': '示例组织'},
        'role': 'owner',
        'status': 'active',
        'products': ['auth', 'course'],
      });
      expect(tenant.id, 'example-tenant');
      expect(tenant.title, '创始团队');
      expect(tenant.organization.name, '示例组织');
      expect(tenant.roleLabel, '所有者');
      expect(tenant.statusLabel, '正常');
      expect(tenant.productIds, ['auth', 'course']);
      expect(tenant.productCount, 2);
    });

    test('fromJson 兼容 provider GET /tenants 的简化字段', () {
      final tenant = Tenant.fromJson({
        'name': 'example-tenant',
        'role': 'member',
      });
      expect(tenant.id, 'example-tenant');
      expect(tenant.title, 'example-tenant');
      expect(tenant.organization.id, '');
      expect(tenant.roleLabel, '成员');
      expect(tenant.statusLabel, '正常');
      expect(tenant.productIds, isEmpty);
    });

    test('未知角色与状态原样展示', () {
      final tenant = Tenant.fromJson({
        'id': 'demo',
        'role': 'auditor',
        'status': 'paused',
      });
      expect(tenant.roleLabel, 'auditor');
      expect(tenant.statusLabel, 'paused');
    });
  });

  group('TenantMember', () {
    test('owner 与 admin 都算管理员', () {
      const owner = TenantMember(
        id: 'u1',
        name: '负责人',
        email: 'owner@example.com',
        role: 'owner',
      );
      const admin = TenantMember(
        id: 'u2',
        name: '管理员',
        email: 'admin@example.com',
        role: 'admin',
      );
      const member = TenantMember(
        id: 'u3',
        name: '成员',
        email: 'member@example.com',
        role: 'member',
      );
      expect(owner.isAdmin, isTrue);
      expect(owner.roleLabel, '所有者');
      expect(admin.isAdmin, isTrue);
      expect(admin.roleLabel, '管理员');
      expect(member.isAdmin, isFalse);
      expect(member.roleLabel, '成员');
    });

    test('fromJson 支持 sub 字段', () {
      final member = TenantMember.fromJson({
        'sub': 'user-1',
        'name': '成员',
        'email': 'member@example.com',
        'role': 'member',
      });
      expect(member.id, 'user-1');
    });
  });

  group('Product', () {
    test('fromJson 解析 provider 投影条目', () {
      final product = Product.fromJson({
        'id': 'auth',
        'name': '身份云 · 管理后台',
        'description': '账号管理',
        'url': 'https://studio.auth.cloud.quanttide.com/',
        'status': 'live',
      });
      expect(product.id, 'auth');
      expect(product.isLive, isTrue);
      expect(product.statusLabel, '可访问');
      expect(product.url, 'https://studio.auth.cloud.quanttide.com/');
    });

    test('planned 或缺少 url 时不可访问', () {
      final planned = Product.fromJson({
        'id': 'course',
        'name': '课程云',
        'description': '规划中',
        'status': 'planned',
      });
      final liveWithoutUrl = Product.fromJson({
        'id': 'x',
        'name': 'X',
        'description': '缺少地址',
        'status': 'live',
      });
      expect(planned.isLive, isFalse);
      expect(planned.statusLabel, '规划中');
      expect(liveWithoutUrl.isLive, isFalse);
      expect(liveWithoutUrl.statusLabel, '规划中');
    });
  });
}
