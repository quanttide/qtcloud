import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/product.dart';
import 'repository_exception.dart';

/// 管理系统（产品）数据源。租户可用范围由数据层给出，前端不自行推断。
abstract class ProductRepository {
  bool get isDemoData => false;

  Future<List<Product>> listStudioProducts();

  Future<List<Product>> listTenantProducts(String tenantId);
}

/// Provider 云 API 2.0 的 `GET /products?surface=studio` 适配（预留）。
///
/// 租户可用产品尚无对应接口，[listTenantProducts] 显式拒绝而不是回退到平台目录。
class ProviderProductRepository extends ProductRepository {
  ProviderProductRepository({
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
  Future<List<Product>> listStudioProducts() async {
    final response = await _client.get(
      _uri('/products?surface=studio'),
      headers: _headers,
    );
    if (response.statusCode != 200) {
      throw RepositoryException(
        'GET /products?surface=studio 返回 ${response.statusCode}',
      );
    }
    final decoded = jsonDecode(utf8.decode(response.bodyBytes));
    if (decoded is! List) {
      throw const RepositoryException('产品清单响应格式不合法');
    }
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(Product.fromJson)
        .toList();
  }

  @override
  Future<List<Product>> listTenantProducts(String tenantId) async {
    throw UnsupportedError('Provider v2.0 尚无租户产品投影接口，不能按平台目录自行推断');
  }

  void close() => _client.close();
}

/// 本地 Mock 产品目录，供 0.1.0-alpha.3 跑通管理系统页与卡片。
class MockProductRepository extends ProductRepository {
  MockProductRepository({
    List<Product>? products,
    Map<String, List<String>>? tenantProducts,
  }) : _products = List.unmodifiable(products ?? _defaultProducts),
       _tenantProducts = Map.unmodifiable(
         tenantProducts ?? _defaultTenantProducts,
       );

  final List<Product> _products;
  final Map<String, List<String>> _tenantProducts;

  @override
  bool get isDemoData => true;

  @override
  Future<List<Product>> listStudioProducts() async {
    final sorted = [..._products]
      ..sort((left, right) => left.order.compareTo(right.order));
    return List.unmodifiable(sorted);
  }

  @override
  Future<List<Product>> listTenantProducts(String tenantId) async {
    final enabledIds = _tenantProducts[tenantId] ?? const <String>[];
    final sorted =
        _products.where((product) => enabledIds.contains(product.id)).toList()
          ..sort((left, right) => left.order.compareTo(right.order));
    return List.unmodifiable(sorted);
  }

  static const List<Product> _defaultProducts = <Product>[
    Product(
      id: 'auth',
      name: '身份云 · 管理后台',
      subtitle: 'Identity Cloud',
      description: '账号管理：登录后列出系统里的全部账号，含昵称、手机号、邮箱与角色',
      url: 'https://studio.auth.cloud.quanttide.com/',
      status: 'live',
      order: 1,
    ),
    Product(
      id: 'course',
      name: '课程云 · 管理后台',
      subtitle: 'Course Cloud',
      description: '课程、课时与学习进度管理（管理后台规划中）',
      status: 'planned',
      order: 2,
    ),
  ];

  static const Map<String, List<String>> _defaultTenantProducts =
      <String, List<String>>{
        'example-tenant': ['auth', 'course'],
        'example-internal': ['auth'],
      };
}
