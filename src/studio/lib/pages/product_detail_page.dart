import 'package:flutter/material.dart';
import 'package:go_router/go_router.dart';

import '../app/routes.dart';
import '../data/product_repository.dart';
import '../data/repository_exception.dart';
import '../models/product.dart';
import '../theme/app_theme.dart';
import '../widgets/notice_banner.dart';
import '../widgets/page_container.dart';
import '../widgets/state_views.dart';

class ProductDetailPage extends StatefulWidget {
  const ProductDetailPage({
    super.key,
    required this.organizationId,
    required this.productId,
    required this.productRepository,
  });

  final String organizationId;
  final String productId;
  final ProductRepository productRepository;

  @override
  State<ProductDetailPage> createState() => _ProductDetailPageState();
}

class _ProductDetailPageState extends State<ProductDetailPage> {
  late Future<Product?> _future;

  @override
  void initState() {
    super.initState();
    _future = widget.productRepository.findProduct(
      widget.organizationId,
      widget.productId,
    );
  }

  @override
  void didUpdateWidget(covariant ProductDetailPage oldWidget) {
    super.didUpdateWidget(oldWidget);
    if (oldWidget.organizationId != widget.organizationId ||
        oldWidget.productId != widget.productId ||
        oldWidget.productRepository != widget.productRepository) {
      _future = widget.productRepository.findProduct(
        widget.organizationId,
        widget.productId,
      );
    }
  }

  void _reload() {
    setState(() {
      _future = widget.productRepository.findProduct(
        widget.organizationId,
        widget.productId,
      );
    });
  }

  @override
  Widget build(BuildContext context) {
    return FutureBuilder<Product?>(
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
        final product = snapshot.data;
        if (product == null) {
          return AppEmptyView(
            icon: Icons.inventory_2_outlined,
            title: '产品不存在',
            message: '未找到产品 ${widget.productId}，请返回产品看板重新进入。',
            actionLabel: '返回产品看板',
            onAction: () =>
                context.go(AppRoutes.products(widget.organizationId)),
          );
        }
        return _buildContent(context, product);
      },
    );
  }

  Widget _buildContent(BuildContext context, Product product) {
    final url = product.url;
    return PageContainer(
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          TextButton.icon(
            onPressed: () =>
                context.go(AppRoutes.products(widget.organizationId)),
            icon: const Icon(Icons.arrow_back, size: 16),
            label: const Text('产品看板'),
            style: TextButton.styleFrom(
              padding: EdgeInsets.zero,
              minimumSize: const Size(0, 32),
              tapTargetSize: MaterialTapTargetSize.shrinkWrap,
            ),
          ),
          const SizedBox(height: 8),
          Text(product.name, style: Theme.of(context).textTheme.displaySmall),
          const SizedBox(height: 24),
          Card(
            child: Padding(
              padding: const EdgeInsets.all(20),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text('概览', style: Theme.of(context).textTheme.titleMedium),
                  const SizedBox(height: 16),
                  _InfoRow(label: '名称', value: product.name),
                  _InfoRow(
                    label: '说明',
                    value: product.description.isEmpty
                        ? '暂无说明'
                        : product.description,
                  ),
                  _InfoRow(label: '状态', value: product.statusLabel),
                  _InfoRow(
                    label: '入口地址',
                    value: url == null || url.isEmpty ? '暂无' : url,
                  ),
                  const SizedBox(height: 8),
                  const NoticeBanner(
                    message: '产品数据来自 Provider 产品入口清单（surface=studio）。',
                  ),
                ],
              ),
            ),
          ),
        ],
      ),
    );
  }
}

class _InfoRow extends StatelessWidget {
  const _InfoRow({required this.label, required this.value});

  final String label;
  final String value;

  @override
  Widget build(BuildContext context) {
    return Padding(
      padding: const EdgeInsets.only(bottom: 12),
      child: Row(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          SizedBox(
            width: 120,
            child: Text(
              label,
              style: const TextStyle(
                fontSize: 12,
                color: AppColors.textSecondary,
              ),
            ),
          ),
          Expanded(
            child: Text(
              value,
              style: const TextStyle(
                fontSize: 14,
                height: 1.5,
                color: AppColors.textBody,
              ),
            ),
          ),
        ],
      ),
    );
  }
}
