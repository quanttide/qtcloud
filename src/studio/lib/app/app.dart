import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../config/app_config.dart';
import '../data/auth_repository.dart';
import '../data/organization_repository.dart';
import '../data/product_repository.dart';
import '../data/project_repository.dart';
import '../open_url.dart';
import '../pages/login_page.dart';
import '../theme/app_theme.dart';
import 'auth_controller.dart';
import 'router.dart';
import 'routes.dart';

class QtCloudApp extends StatefulWidget {
  const QtCloudApp({
    super.key,
    this.organizationRepository,
    this.projectRepository,
    this.productRepository,
    this.urlOpener,
    this.authRepository,
    this.authController,
  });

  final OrganizationRepository? organizationRepository;
  final ProjectRepository? projectRepository;
  final ProductRepository? productRepository;
  final UrlOpener? urlOpener;
  final AuthRepository? authRepository;
  final AuthController? authController;

  @override
  State<QtCloudApp> createState() => _QtCloudAppState();
}

class _QtCloudAppState extends State<QtCloudApp> {
  late final AuthController _auth = widget.authController ?? AuthController();
  late final AuthRepository _authRepository =
      widget.authRepository ??
      ProviderAuthRepository(baseUrl: AppConfig.authBaseUrl);
  late final OrganizationRepository _organizationRepository =
      widget.organizationRepository ??
      ProviderOrganizationRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorizationProvider: () => _auth.authorizationHeader,
        onUnauthorized: _auth.expire,
      );
  late final ProjectRepository _projectRepository =
      widget.projectRepository ??
      ProviderProjectRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorizationProvider: () => _auth.authorizationHeader,
        onUnauthorized: _auth.expire,
      );
  late final ProductRepository _productRepository =
      widget.productRepository ??
      ProviderProductRepository(
        baseUrl: AppConfig.apiBaseUrl,
        authorizationProvider: () => _auth.authorizationHeader,
        onUnauthorized: _auth.expire,
      );
  late final UrlOpener _urlOpener = widget.urlOpener ?? openUrl;
  late final GoRouter _router = createRouter(
    organizationRepository: _organizationRepository,
    projectRepository: _projectRepository,
    productRepository: _productRepository,
    openUrl: _urlOpener,
    onLogout: _handleLogout,
  );

  @override
  void initState() {
    super.initState();
    _auth.addListener(_handleAuthChanged);
  }

  @override
  void dispose() {
    _auth.removeListener(_handleAuthChanged);
    _router.dispose();
    super.dispose();
  }

  void _handleAuthChanged() {
    if (!mounted) {
      return;
    }
    if (!_auth.isAuthenticated) {
      _router.go(AppRoutes.home);
    }
    setState(() {});
  }

  void _handleLogout() {
    _auth.logout();
  }

  @override
  Widget build(BuildContext context) {
    if (!_auth.isAuthenticated) {
      return MaterialApp(
        title: '量潮云 Studio',
        debugShowCheckedModeBanner: false,
        theme: AppTheme.lightTheme,
        home: LoginPage(
          authRepository: _authRepository,
          notice: _auth.notice,
          onLoggedIn: _auth.login,
        ),
      );
    }
    return MaterialApp.router(
      title: '量潮云 Studio',
      debugShowCheckedModeBanner: false,
      theme: AppTheme.lightTheme,
      routerConfig: _router,
    );
  }
}
