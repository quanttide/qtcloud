import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../config/app_config.dart';
import '../data/organization_repository.dart';
import '../data/product_repository.dart';
import '../data/project_repository.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import 'router.dart';

class QtCloudApp extends StatefulWidget {
  const QtCloudApp({
    super.key,
    this.organizationRepository,
    this.projectRepository,
    this.productRepository,
    this.urlOpener,
  });

  final OrganizationRepository? organizationRepository;
  final ProjectRepository? projectRepository;
  final ProductRepository? productRepository;
  final UrlOpener? urlOpener;

  @override
  State<QtCloudApp> createState() => _QtCloudAppState();
}

class _QtCloudAppState extends State<QtCloudApp> {
  late final OrganizationRepository _organizationRepository =
      widget.organizationRepository ??
      ProviderOrganizationRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorization: AppConfig.authorizationHeader,
      );
  late final ProjectRepository _projectRepository =
      widget.projectRepository ??
      ProviderProjectRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorization: AppConfig.authorizationHeader,
      );
  late final ProductRepository _productRepository =
      widget.productRepository ??
      ProviderProductRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorization: AppConfig.authorizationHeader,
      );
  late final UrlOpener _urlOpener = widget.urlOpener ?? openUrl;
  late final GoRouter _router = createRouter(
    organizationRepository: _organizationRepository,
    projectRepository: _projectRepository,
    productRepository: _productRepository,
    openUrl: _urlOpener,
  );

  @override
  void dispose() {
    _router.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    return MaterialApp.router(
      title: '量潮云 Studio',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.lightTheme,
      routerConfig: _router,
    );
  }
}
