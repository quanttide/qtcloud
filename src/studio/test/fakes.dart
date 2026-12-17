import 'dart:convert';

import 'package:qtcloud_studio/data/organization_repository.dart';
import 'package:qtcloud_studio/data/product_repository.dart';
import 'package:qtcloud_studio/data/project_repository.dart';
import 'package:qtcloud_studio/data/repository_exception.dart';
import 'package:qtcloud_studio/models/category.dart';
import 'package:qtcloud_studio/models/organization.dart';
import 'package:qtcloud_studio/models/product.dart';
import 'package:qtcloud_studio/models/project.dart';
import 'package:qtcloud_studio/models/resource.dart';

class FakeOrganizationRepository extends OrganizationRepository {
  FakeOrganizationRepository({List<Organization>? organizations})
    : _organizations = List.unmodifiable(organizations ?? _defaults);

  final List<Organization> _organizations;

  static const List<Organization> _defaults = [
    Organization(
      id: 'example-tenant',
      name: '创始团队',
      description: '示例组织：演示组织内的项目看板与产品看板',
      role: 'owner',
    ),
    Organization(
      id: 'example-internal',
      name: '内部研发',
      description: '示例组织：只包含内部工具项目',
      role: 'member',
    ),
  ];

  @override
  Future<List<Organization>> listOrganizations() async => _organizations;

  @override
  Future<Organization?> findOrganization(String organizationId) async {
    for (final organization in _organizations) {
      if (organization.id == organizationId) {
        return organization;
      }
    }
    return null;
  }
}

class FakeProductRepository extends ProductRepository {
  final Map<String, List<Product>> _products = {
    'example-tenant': [
      Product(
        id: 'identity-suite',
        name: '身份云套件',
        description: '面向企业客户的账号、角色与认证服务',
        url: 'https://studio.auth.cloud.quanttide.com/',
        status: 'live',
        updatedAt: DateTime(2026, 12, 17, 9, 30),
      ),
      Product(
        id: 'course-suite',
        name: '课程云套件',
        description: '课程、课时与学习进度管理服务',
        status: 'planned',
        updatedAt: DateTime(2026, 12, 16, 15, 10),
      ),
    ],
    'example-internal': [
      Product(
        id: 'internal-tools',
        name: '内部工具',
        description: '团队内部使用的效率工具集合',
        status: 'live',
        url: 'https://tools.example.com/',
      ),
    ],
  };

  @override
  Future<List<Product>> listProducts(String organizationId) async {
    return List.unmodifiable(_products[organizationId] ?? const <Product>[]);
  }

  @override
  Future<Product?> findProduct(String organizationId, String productId) async {
    for (final product in _products[organizationId] ?? const <Product>[]) {
      if (product.id == productId) {
        return product;
      }
    }
    return null;
  }
}

class _FakeResource {
  _FakeResource(this.name, this.content, this.etag, this.updatedAt);

  final String name;
  String content;
  String etag;
  DateTime updatedAt;
}

class _FakeCategory {
  _FakeCategory(this.name, this.title, this.updatedAt);

  final String name;
  final String title;
  DateTime updatedAt;
  final Map<String, _FakeResource> resources = {};
}

class _FakeProject {
  _FakeProject({
    required this.name,
    required this.title,
    required this.description,
    required this.updatedAt,
    this.metadata = const {},
  });

  final String name;
  final String title;
  final String description;
  DateTime updatedAt;
  final Map<String, String> metadata;
  final Map<String, _FakeCategory> categories = {};
}

class FakeProjectRepository extends ProjectRepository {
  FakeProjectRepository() {
    _seed();
  }

  final Map<String, Map<String, _FakeProject>> _projects = {};
  int _etag = 200;

  static const List<CategoryVocabulary> _vocabulary = [
    CategoryVocabulary(name: 'docs', title: '文档', description: '产品与开发文档'),
    CategoryVocabulary(name: 'decisions', title: '决策', description: '项目决策记录'),
    CategoryVocabulary(name: 'roadmap', title: '路线', description: '规划与路线图'),
  ];

  _FakeProject? _record(String organizationId, String projectName) {
    return _projects[organizationId]?[projectName];
  }

  _FakeCategory _category(
    String organizationId,
    String projectName,
    String categoryName,
  ) {
    final project = _record(organizationId, projectName);
    if (project == null) {
      throw const RepositoryException('项目不存在');
    }
    final category = project.categories[categoryName];
    if (category == null) {
      throw RepositoryException('项目未启用分类 $categoryName');
    }
    return category;
  }

  Project _toProject(_FakeProject record) {
    final resourceCount = record.categories.values.fold<int>(
      0,
      (total, category) => total + category.resources.length,
    );
    return Project(
      name: record.name,
      title: record.title,
      description: record.description,
      categories: record.categories.keys.toList(),
      createdAt: record.updatedAt,
      updatedAt: record.updatedAt,
      resourceCount: resourceCount,
      counted: true,
      metadata: record.metadata,
    );
  }

  Resource _toResource(_FakeResource resource, {bool withContent = false}) {
    return Resource(
      name: resource.name,
      size: utf8.encode(resource.content).length,
      etag: resource.etag,
      updatedAt: resource.updatedAt,
      content: withContent ? resource.content : null,
    );
  }

  @override
  Future<List<Project>> listProjects(String organizationId) async {
    final projects =
        _projects[organizationId]?.values.toList() ?? <_FakeProject>[];
    projects.sort((left, right) => right.updatedAt.compareTo(left.updatedAt));
    return projects.map(_toProject).toList();
  }

  @override
  Future<Project?> findProject(
    String organizationId,
    String projectName,
  ) async {
    final record = _record(organizationId, projectName);
    return record == null ? null : _toProject(record);
  }

  @override
  Future<Project> createProject(
    String organizationId, {
    required String name,
    required String title,
    required String description,
  }) async {
    final trimmed = name.trim();
    if (!RegExp(r'^[a-z0-9][a-z0-9-]*$').hasMatch(trimmed)) {
      throw const RepositoryException('项目名称不合法');
    }
    final projects = _projects.putIfAbsent(
      organizationId,
      () => <String, _FakeProject>{},
    );
    if (projects.containsKey(trimmed)) {
      throw RepositoryException('项目 $trimmed 已存在');
    }
    final now = DateTime.now();
    final record = _FakeProject(
      name: trimmed,
      title: title.trim().isEmpty ? trimmed : title.trim(),
      description: description.trim(),
      updatedAt: now,
    );
    projects[trimmed] = record;
    return _toProject(record);
  }

  @override
  Future<List<Category>> listCategories(
    String organizationId,
    String projectName,
  ) async {
    final project = _record(organizationId, projectName);
    if (project == null) {
      throw const RepositoryException('项目不存在');
    }
    return project.categories.values
        .map(
          (category) => Category(
            name: category.name,
            title: category.title,
            resourceCount: category.resources.length,
            updatedAt: category.updatedAt,
            counted: true,
          ),
        )
        .toList();
  }

  @override
  Future<List<CategoryVocabulary>> listCategoryVocabulary(
    String organizationId,
    String projectName,
  ) async {
    return _vocabulary;
  }

  @override
  Future<Category> enableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  ) async {
    final project = _record(organizationId, projectName);
    if (project == null) {
      throw const RepositoryException('项目不存在');
    }
    CategoryVocabulary? vocabulary;
    for (final item in _vocabulary) {
      if (item.name == categoryName) {
        vocabulary = item;
        break;
      }
    }
    if (vocabulary == null) {
      throw RepositoryException('类别不在词表中：$categoryName');
    }
    final existing = project.categories[categoryName];
    if (existing != null) {
      return Category(
        name: existing.name,
        title: existing.title,
        resourceCount: existing.resources.length,
        updatedAt: existing.updatedAt,
        counted: true,
      );
    }
    final now = DateTime.now();
    final category = _FakeCategory(vocabulary.name, vocabulary.title, now);
    project.categories[vocabulary.name] = category;
    return Category(
      name: category.name,
      title: category.title,
      resourceCount: 0,
      updatedAt: now,
      counted: true,
    );
  }

  @override
  Future<void> disableCategory(
    String organizationId,
    String projectName,
    String categoryName,
  ) async {
    final project = _record(organizationId, projectName);
    if (project == null) {
      throw const RepositoryException('项目不存在');
    }
    final category = project.categories[categoryName];
    if (category == null) {
      throw RepositoryException('项目未启用分类 $categoryName');
    }
    if (category.resources.isNotEmpty) {
      throw const RepositoryException('分类下仍有资源，先删除资源后再停用。');
    }
    project.categories.remove(categoryName);
  }

  @override
  Future<ResourcePage> listResources(
    String organizationId,
    String projectName,
    String categoryName, {
    String? cursor,
    int limit = 5,
  }) async {
    final category = _category(organizationId, projectName, categoryName);
    final resources = category.resources.values.toList()
      ..sort((left, right) => left.name.compareTo(right.name));
    var offset = 0;
    if (cursor != null && cursor.startsWith('offset:')) {
      offset = int.tryParse(cursor.substring(7)) ?? 0;
    }
    final end = (offset + limit).clamp(offset, resources.length);
    final items = resources
        .sublist(offset, end)
        .map((resource) => _toResource(resource))
        .toList();
    return ResourcePage(
      resources: items,
      nextCursor: end < resources.length ? 'offset:$end' : null,
    );
  }

  @override
  Future<Resource> getResource(
    String organizationId,
    String projectName,
    String categoryName,
    String resourceName,
  ) async {
    final category = _category(organizationId, projectName, categoryName);
    final resource = category.resources[resourceName];
    if (resource == null) {
      throw const RepositoryException('资源不存在');
    }
    return _toResource(resource, withContent: true);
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
    final project = _record(organizationId, projectName);
    if (project == null) {
      throw const RepositoryException('项目不存在');
    }
    final category = _category(organizationId, projectName, categoryName);
    final existing = category.resources[resourceName];
    final now = DateTime.now();
    if (existing == null) {
      final resource = _FakeResource(resourceName, content, 'E${++_etag}', now);
      category.resources[resourceName] = resource;
      project.updatedAt = now;
      return _toResource(resource);
    }
    if (ifMatch != null && ifMatch.isNotEmpty && ifMatch != existing.etag) {
      throw const ResourceConflictException('资源已被其他人修改，请重新加载后再保存。');
    }
    existing.content = content;
    existing.etag = 'E${++_etag}';
    existing.updatedAt = now;
    project.updatedAt = now;
    return _toResource(existing);
  }

  void _seed() {
    final identity = _FakeProject(
      name: 'identity',
      title: '身份云',
      description: '账号、角色与认证相关的文档与资源',
      updatedAt: DateTime(2026, 12, 17, 10),
      metadata: const {'owner': '平台团队'},
    );
    final docs = _FakeCategory('docs', '文档', DateTime(2026, 12, 17, 10));
    for (final entry in <String, String>{
      'api-reference.md': '# 接口参考\n',
      'audit-log.md': '# 审计日志\n',
      'faq.md': '# 常见问题\n',
      'getting-started.md': '# 快速开始\n\n欢迎使用身份云。\n',
      'roles.md': '# 角色模型\n',
      'sso.md': '# 单点登录\n',
    }.entries) {
      docs.resources[entry.key] = _FakeResource(
        entry.key,
        entry.value,
        'E${++_etag}',
        DateTime(2026, 12, 17, 9),
      );
    }
    identity.categories['docs'] = docs;
    final decisions = _FakeCategory(
      'decisions',
      '决策',
      DateTime(2026, 12, 12, 9),
    );
    decisions.resources['tenant-boundary.md'] = _FakeResource(
      'tenant-boundary.md',
      '# 组织边界\n',
      'E${++_etag}',
      DateTime(2026, 12, 12, 9),
    );
    identity.categories['decisions'] = decisions;

    final course = _FakeProject(
      name: 'course',
      title: '课程云',
      description: '课程、课时与学习进度相关文档',
      updatedAt: DateTime(2026, 12, 16, 15),
    );
    final courseDocs = _FakeCategory('docs', '文档', DateTime(2026, 12, 16, 15));
    courseDocs.resources['overview.md'] = _FakeResource(
      'overview.md',
      '# 课程云概览\n',
      'E${++_etag}',
      DateTime(2026, 12, 16, 15),
    );
    course.categories['docs'] = courseDocs;

    final recruitment = _FakeProject(
      name: 'recruitment',
      title: '招聘云',
      description: '招聘流程与候选人管理',
      updatedAt: DateTime(2026, 12, 15, 11),
    );
    final recruitmentDocs = _FakeCategory(
      'docs',
      '文档',
      DateTime(2026, 12, 15, 11),
    );
    recruitmentDocs.resources['hiring-flow.md'] = _FakeResource(
      'hiring-flow.md',
      '# 招聘流程\n',
      'E${++_etag}',
      DateTime(2026, 12, 15, 11),
    );
    recruitment.categories['docs'] = recruitmentDocs;

    _projects['example-tenant'] = {
      identity.name: identity,
      course.name: course,
      recruitment.name: recruitment,
    };

    final internal = _FakeProject(
      name: 'internal-tools',
      title: '内部工具',
      description: '团队内部工具说明与运行手册',
      updatedAt: DateTime(2026, 12, 14, 14),
    );
    final internalDocs = _FakeCategory(
      'docs',
      '文档',
      DateTime(2026, 12, 14, 14),
    );
    internalDocs.resources['runbook.md'] = _FakeResource(
      'runbook.md',
      '# 运行手册\n',
      'E${++_etag}',
      DateTime(2026, 12, 14, 14),
    );
    internal.categories['docs'] = internalDocs;
    _projects['example-internal'] = {internal.name: internal};
  }
}
