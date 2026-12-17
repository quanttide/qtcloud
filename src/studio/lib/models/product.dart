/// 产品是工作空间提供的一项管理能力，对应 provider 的
/// `GET /products?surface=studio` 投影条目。
class Product {
  const Product({
    required this.id,
    required this.name,
    this.subtitle,
    required this.description,
    this.url,
    required this.status,
    this.order = 0,
  });

  final String id;
  final String name;
  final String? subtitle;
  final String description;
  final String? url;
  final String status;
  final int order;

  bool get isLive => status == 'live' && url != null && url!.isNotEmpty;

  String get statusLabel => isLive ? '可访问' : '规划中';

  factory Product.fromJson(Map<String, dynamic> json) {
    final rawOrder = json['order'];
    return Product(
      id: (json['id'] ?? '').toString(),
      name: (json['name'] ?? json['id'] ?? '').toString(),
      subtitle: json['subtitle']?.toString(),
      description: (json['description'] ?? '').toString(),
      url: json['url']?.toString(),
      status: (json['status'] ?? 'planned').toString(),
      order: rawOrder is int
          ? rawOrder
          : (int.tryParse(rawOrder?.toString() ?? '') ?? 0),
    );
  }
}
