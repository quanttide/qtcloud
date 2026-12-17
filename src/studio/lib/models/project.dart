/// 项目是组织（Provider 中的租户）内的核心业务对象，元数据落在 `projects/<租户>/<项目>.json`。
class Project {
  const Project({
    required this.name,
    required this.title,
    required this.description,
    this.categories = const [],
    required this.createdAt,
    required this.updatedAt,
    this.resourceCount = 0,
    this.counted = false,
    this.metadata = const {},
  });

  /// 项目标识，同时用于路由与 API 路径参数。
  final String name;
  final String title;
  final String description;
  final List<String> categories;
  final DateTime createdAt;
  final DateTime updatedAt;
  final int resourceCount;
  final bool counted;
  final Map<String, String> metadata;

  int get categoryCount => categories.length;

  factory Project.fromJson(Map<String, dynamic> json) {
    final name = (json['name'] ?? json['id'] ?? '').toString();
    final categories = json['categories'];
    final rawMetadata = json['metadata'];
    final metadata = <String, String>{};
    if (rawMetadata is Map) {
      for (final entry in rawMetadata.entries) {
        metadata[entry.key.toString()] = entry.value?.toString() ?? '';
      }
    }
    return Project(
      name: name,
      title: (json['title'] ?? name).toString(),
      description: (json['description'] ?? '').toString(),
      categories: categories is List
          ? categories.map((item) => item.toString()).toList()
          : const [],
      createdAt: _parseDate(json['createdAt']),
      updatedAt: _parseDate(json['updatedAt'] ?? json['createdAt']),
      resourceCount: _parseCount(json['resources']),
      counted: json['counted'] == true,
      metadata: Map.unmodifiable(metadata),
    );
  }
}

DateTime _parseDate(Object? value) {
  if (value == null) {
    return DateTime.fromMillisecondsSinceEpoch(0);
  }
  return DateTime.tryParse(value.toString()) ??
      DateTime.fromMillisecondsSinceEpoch(0);
}

int _parseCount(Object? value) {
  if (value is int) {
    return value;
  }
  return int.tryParse(value?.toString() ?? '') ?? 0;
}
