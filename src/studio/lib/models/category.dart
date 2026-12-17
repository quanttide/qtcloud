/// 项目内启用的内容类别。
class Category {
  const Category({
    required this.name,
    required this.title,
    required this.resourceCount,
    required this.updatedAt,
    this.counted = false,
    this.description,
  });

  final String name;
  final String title;
  final int resourceCount;
  final DateTime updatedAt;
  final bool counted;
  final String? description;

  factory Category.fromJson(Map<String, dynamic> json) {
    final name = (json['name'] ?? json['id'] ?? '').toString();
    return Category(
      name: name,
      title: (json['title'] ?? name).toString(),
      resourceCount: _parseCount(json['resources']),
      updatedAt: _parseDate(json['updatedAt']),
      counted: json['counted'] == true,
      description: json['description']?.toString(),
    );
  }
}

/// 结构清单中的类别词表条目，用于在项目内启用类别。
class CategoryVocabulary {
  const CategoryVocabulary({
    required this.name,
    required this.title,
    this.description,
  });

  final String name;
  final String title;
  final String? description;

  factory CategoryVocabulary.fromJson(Map<String, dynamic> json) {
    final name = (json['name'] ?? '').toString();
    return CategoryVocabulary(
      name: name,
      title: (json['title'] ?? name).toString(),
      description: json['description']?.toString(),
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
