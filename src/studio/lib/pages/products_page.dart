import 'package:flutter/material.dart';

import '../data/product_repository.dart';
import '../data/recent_visits.dart';
import '../data/repository_exception.dart';
import '../data/workspace_repository.dart';
import '../models/product.dart';
import '../models/tenant.dart';
import '../open_url.dart';
import '../theme/app_theme.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/product_card.dart';
import '../widgets/state_views.dart';

class ProductsPage extends StatefulWidget {
  const ProductsPage({
    super.key,
    required this.tenantId,
    required this.workspaceRepository,
    required this.productRepository,
    required this.recentVisits,
    required this.openUrl,
  });

  final String tenantId;
  final WorkspaceRepository workspaceRepository;
  final ProductRepository productRepository;
  final RecentVisitsController recentVisits;
  final UrlOpener openUrl;

  @override
  State<ProductsPage> createState() => _ProductsPageState();
}

class _ProductsData {
  const _ProductsData({required this.tenant, required this.products});

  final Tenant tenant;
  final List<Product> products;
}

class _ProductsPageState extends State<ProductsPage> {
  late Future<_ProductsData> _future;

  @override
  void initState() {
    super.initState();
    _future = _fetch();
  }

  @override
  void didUpdateWidget(covariant ProductsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.tenantId != widget.tenantId ||
        oldWidget.workspaceRepository != widget.workspaceRepository ||
        oldWidget.productRepository != widget.productRepository) {
      _future = _fetch();
    }
  }

  Future<_ProductsData> _fetch() async {
    final results = await Future.wait<Object?>([
      widget.workspaceRepository.findTenant(widget.tenantId),
      widget.productRepository.listTenantProducts(widget.tenantId),
    ]);
    final tenant = results[0] as Tenant?;
    if (tenant == null) {
      throw const RepositoryException('工作空间不存在');
    }
    return _ProductsData(tenant: tenant, products: results[1] as List<Product>);
  }

  void _reload() {
    setState(() {
      _future = _fetch();
    });
  }

  void _openProduct(Product product) {
    final messenger = ScaffoldMessenger.of(context);
    final url = product.url;
    if (!product.isLive || url == null || url.isEmpty) {
      messenger.showSnackBar(
        SnackBar(content: Text('${product.name} 规划中，暂未开通')),
      );
      return;
    }
    widget.recentVisits.record(widget.tenantId, product);
    widget.openUrl(url);
    messenger.showSnackBar(SnackBar(content: Text('已在新标签页打开 ${product.name}')));
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<_ProductsData>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载管理系统…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载管理系统失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final data = snapshot.data;
        if (data == null) {
          return const AppLoadingView(message: '正在加载管理系统…');
        }
        return _buildContent(context, data);
      },
    );
  }

  Widget _buildContent(BuildContext context, _ProductsData data) {
    final isDemo =
        widget.workspaceRepository.isDemoData ||
        widget.productRepository.isDemoData;
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          DemoDataBanner(visible: isDemo),
          if (isDemo) const SizedBox(height: 20),
          Text('管理系统', style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 6),
          Text(
            '${data.tenant.title} 当前可用的管理系统。',
            style: const TextStyle(
              fontSize: 16,
              color: AppColors.textSecondary,
            ),
          ),
          const SizedBox(height: 24),
          if (data.products.isEmpty)
            const Card(
              child: Padding(
                padding: EdgeInsets.all(20),
                child: Text(
                  '当前工作空间还没有可用的管理系统。',
                  style: TextStyle(
                    fontSize: 14,
                    color: AppColors.textSecondary,
                  ),
                ),
              ),
            )
          else
            LayoutBuilder(
              builder: (context, constraints) {
                final columns = constraints.maxWidth >= 960
                    ? 3
                    : constraints.maxWidth >= 640
                    ? 2
                    : 1;
                final cardWidth =
                    (constraints.maxWidth - (columns - 1) * 16) / columns;
                return Wrap(
                  spacing: 16,
                  runSpacing: 16,
                  children: [
                    for (final product in data.products)
                      SizedBox(
                        width: cardWidth,
                        child: ProductCard(
                          product: product,
                          onOpen: _openProduct,
                        ),
                      ),
                  ],
                );
              },
            ),
          const SizedBox(height: 24),
          const NoticeBanner(
            message: '产品目录来自平台清单，租户可用范围由 Provider 授权投影确定；前端不自行推断。',
          ),
        ],
      ),
    );
  }
}
