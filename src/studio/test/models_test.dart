import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/models/category.dart';
import 'package:qtcloud_studio/models/organization.dart';
import 'package:qtcloud_studio/models/product.dart';
import 'package:qtcloud_studio/models/project.dart';
import 'package:qtcloud_studio/models/resource.dart';

void main() {
  group('Organization', () {
    test('fromJson/toJson round-trip', () {
      final organization = Organization.fromJson({
        'id': 'example-org',
        'name': '示例组织',
        'description': '示例描述',
        'role': 'owner',
        'status': 'active',
      });
      expect(organization.id, 'example-org');
      expect(organization.name, '示例组织');
      expect(organization.description, '示例描述');
      expect(organization.roleLabel, '所有者');
      expect(organization.statusLabel, '正常');
      expect(organization.toJson(), {'id': 'example-org', 'name': '示例组织'});
    });

    test('fromJson 兼容 provider GET /tenants 的简化字段', () {
      final organization = Organization.fromJson({
        'name': 'example-tenant',
        'role': 'member',
      });
      expect(organization.id, 'example-tenant');
      expect(organization.name, 'example-tenant');
      expect(organization.roleLabel, '成员');
    });
  });

  group('Project', () {
    test('fromJson 解析项目元数据与统计字段', () {
      final project = Project.fromJson({
        'name': 'identity',
        'title': '身份云',
        'description': '账号与认证',
        'categories': ['docs', 'decisions'],
        'createdAt': '2026-11-02T10:00:00+08:00',
        'updatedAt': '2026-12-17T10:00:00+08:00',
        'resources': 7,
        'counted': true,
        'metadata': {'owner': '平台团队'},
      });
      expect(project.name, 'identity');
      expect(project.title, '身份云');
      expect(project.categories, ['docs', 'decisions']);
      expect(project.categoryCount, 2);
      expect(project.resourceCount, 7);
      expect(project.counted, isTrue);
      expect(project.metadata['owner'], '平台团队');
      expect(project.updatedAt.year, 2026);
    });

    test('缺省标题回退到名称', () {
      final project = Project.fromJson({'name': 'demo'});
      expect(project.title, 'demo');
      expect(project.description, '');
      expect(project.categories, isEmpty);
      expect(project.updatedAt.millisecondsSinceEpoch, 0);
    });
  });

  group('Category', () {
    test('解析项目类别与词表条目', () {
      final category = Category.fromJson({
        'name': 'docs',
        'title': '文档',
        'resources': 6,
        'updatedAt': '2026-12-17T10:00:00+08:00',
        'counted': true,
      });
      expect(category.name, 'docs');
      expect(category.title, '文档');
      expect(category.resourceCount, 6);
      expect(category.counted, isTrue);

      final vocabulary = CategoryVocabulary.fromJson({
        'name': 'roadmap',
        'title': '路线',
        'description': '规划与路线图',
      });
      expect(vocabulary.name, 'roadmap');
      expect(vocabulary.title, '路线');
      expect(vocabulary.description, '规划与路线图');
    });
  });

  group('Resource', () {
    test('解析列表元信息与详情正文', () {
      final metadata = Resource.fromJson({
        'name': 'getting-started.md',
        'size': 1834,
        'etag': 'E101',
        'updatedAt': '2026-12-17T09:12:00+08:00',
      });
      expect(metadata.name, 'getting-started.md');
      expect(metadata.size, 1834);
      expect(metadata.etag, 'E101');
      expect(metadata.hasContent, isFalse);

      final detail = Resource.fromJson({
        ...{
          'name': 'getting-started.md',
          'size': 1834,
          'etag': 'E101',
          'updatedAt': '2026-12-17T09:12:00+08:00',
        },
        'content': '# 快速开始\n',
        'contentType': 'text/markdown; charset=utf-8',
      });
      expect(detail.hasContent, isTrue);
      expect(detail.content, '# 快速开始\n');

      final page = ResourcePage(resources: [metadata], nextCursor: 'offset:5');
      expect(page.hasNext, isTrue);
      expect(const ResourcePage(resources: []).hasNext, isFalse);
    });
  });

  group('Product', () {
    test('解析 Provider 产品入口条目', () {
      final product = Product.fromJson({
        'id': 'auth',
        'name': '身份云 · 管理后台',
        'description': '账号管理',
        'url': 'https://studio.auth.cloud.quanttide.com/',
        'status': 'live',
      });
      expect(product.id, 'auth');
      expect(product.name, '身份云 · 管理后台');
      expect(product.description, '账号管理');
      expect(product.url, 'https://studio.auth.cloud.quanttide.com/');
      expect(product.isLive, isTrue);
      expect(product.statusLabel, '可访问');
      expect(product.updatedAt, isNull);
    });

    test('planned 状态映射为规划中', () {
      final product = Product.fromJson({
        'id': 'course',
        'name': '课程云',
        'description': '规划中',
        'status': 'planned',
        'updatedAt': '2026-12-17T09:30:00+08:00',
      });
      expect(product.isLive, isFalse);
      expect(product.statusLabel, '规划中');
      expect(product.updatedAt?.year, 2026);
    });
  });
}
