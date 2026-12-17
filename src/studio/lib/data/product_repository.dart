import 'dart:convert';

import 'package:http/http.dart' as http;

import '../models/product.dart';
import 'repository_exception.dart';

/// 产品数据源，读取 Provider 的产品入口清单（`surface=studio`）。
abstract class ProductRepository {
  Future<List<Product>> listProducts(String organizationId);

  Future<Product?> findProduct(String organizationId, String productId);
}

/// Provider 产品入口清单读接口适配。
class ProviderProductRepository extends ProductRepository {
  ProviderProductRepository({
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
  Future<List<Product>> listProducts(String organizationId) async {
    final http.Response response;
    try {
      response = await _client.get(
        _uri('/products?surface=studio'),
        headers: _headers,
      );
    } catch (error) {
      throw repositoryExceptionFromError(error, action: '获取产品入口');
    }
    if (response.statusCode != 200) {
      if (response.statusCode == 401) {
        onUnauthorized?.call();
      }
      throw repositoryExceptionForStatus(response.statusCode, action: '获取产品入口');
    }
    final Object? decoded;
    try {
      decoded = jsonDecode(utf8.decode(response.bodyBytes));
    } catch (_) {
      throw repositoryMalformedError(action: '获取产品入口');
    }
    if (decoded is! List) {
      throw repositoryMalformedError(action: '获取产品入口');
    }
    return decoded
        .whereType<Map<String, dynamic>>()
        .map(Product.fromJson)
        .toList();
  }

  @override
  Future<Product?> findProduct(String organizationId, String productId) async {
    final products = await listProducts(organizationId);
    for (final product in products) {
      if (product.id == productId) {
        return product;
      }
    }
    return null;
  }

  void close() => _client.close();
}
