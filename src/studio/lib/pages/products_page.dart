import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/product_repository.dart';
import '../data/repository_exception.dart';
import '../models/product.dart';
import '../theme/app_theme.dart';
import '../widgets/page_container.dart';
import '../widgets/page_header.dart';
import '../widgets/state_views.dart';
import '../widgets/table_card.dart';

class ProductsPage extends StatefulWidget {
  const ProductsPage({
    super.key,
    required this.organizationId,
    required this.productRepository,
  });

  final String organizationId;
  final ProductRepository productRepository;

  @override
  State<ProductsPage> createState() => _ProductsPageState();
}

class _ProductsPageState extends State<ProductsPage> {
  late Future<List<Product>> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.productRepository.listProducts(widget.organizationId);
  }

  @override
  void didUpdateWidget(covariant ProductsPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.productRepository != widget.productRepository) {
      _future = widget.productRepository.listProducts(widget.organizationId);
    }
  }

  void _reload() {
    setState(() {
      _future = widget.productRepository.listProducts(widget.organizationId);
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<List<Product>>(
      future: _future,
      builder: (context, snapshot) {
        if (snapshot.connectionState != ConnectionState.done &&
            !snapshot.hasError) {
          return const AppLoadingView(message: '正在加载产品…');
        }
        if (snapshot.hasError) {
          return AppErrorView(
            title: '加载产品失败',
            message: repositoryErrorMessage(snapshot.error),
            onRetry: _reload,
          );
        }
        final products = snapshot.data ?? const <Product>[];
        return PageContainer(
          child: Column(
            crossAxisAlignment: CrossAxisAlignment.start,
            children: [
              const PageHeader(title: '产品看板', subtitle: '当前组织可用的产品。'),
              const SizedBox(height: 24),
              TableCard(
                emptyMessage: '当前组织还没有产品。',
                columns: const [
                  TableColumnSpec('名称', flex: 2),
                  TableColumnSpec('说明', flex: 3),
                  TableColumnSpec('状态', flex: 1),
                ],
                rows: [
                  for (final product in products)
                    TableRowData(
                      onTap: () => context.go(
                        AppRoutes.product(widget.organizationId, product.id),
                      ),
                      cells: [
                        Text(
                          product.name,
                          style: const TextStyle(
                            fontSize: 14,
                            fontWeight: FontWeight.w600,
                            color: AppColors.textPrimary,
                          ),
                        ),
                        Text(
                          product.description.isEmpty
                              ? '暂无说明'
                              : product.description,
                          maxLines: 2,
                          overflow: TextOverflow.ellipsis,
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textBody,
                          ),
                        ),
                        Text(
                          product.statusLabel,
                          style: const TextStyle(
                            fontSize: 14,
                            color: AppColors.textBody,
                          ),
                        ),
                      ],
                    ),
                ],
              ),
            ],
          ),
        );
      },
    );
  }
}
