/// 产品入口，来自 Provider `GET /products?surface=studio`。
class Product {
  const Product({
    required this.id,
    required this.name,
    required this.description,
    this.url,
    required this.status,
    this.updatedAt,
  });

  final String id;
  final String name;
  final String description;
  final String? url;
  final String status;
  final DateTime? updatedAt;

  bool get isLive => status == 'live';

  String get statusLabel => switch (status) {
    'live' => '可访问',
    'planned' => '规划中',
    _ => status,
  };

  factory Product.fromJson(Map<String, dynamic> json) {
    final id = (json['id'] ?? json['name'] ?? json['title'] ?? '').toString();
    final rawUpdatedAt = json['updatedAt'];
    return Product(
      id: id,
      name: (json['name'] ?? json['title'] ?? id).toString(),
      description: (json['description'] ?? '').toString(),
      url: json['url']?.toString(),
      status: (json['status'] ?? 'planned').toString(),
      updatedAt: rawUpdatedAt == null
          ? null
          : DateTime.tryParse(rawUpdatedAt.toString()),
    );
  }
}
