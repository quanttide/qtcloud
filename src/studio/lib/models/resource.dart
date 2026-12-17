/// 项目类别下的资源。列表接口只返回元信息，详情接口才带正文。
class Resource {
  const Resource({
    required this.name,
    required this.size,
    required this.etag,
    required this.updatedAt,
    this.content,
    this.contentType,
  });

  final String name;
  final int size;
  final String etag;
  final DateTime updatedAt;
  final String? content;
  final String? contentType;

  bool get hasContent => content != null;

  factory Resource.fromJson(Map<String, dynamic> json) {
    final content = json['content'];
    return Resource(
      name: (json['name'] ?? '').toString(),
      size: _parseCount(json['size']),
      etag: (json['etag'] ?? '').toString(),
      updatedAt: _parseDate(json['updatedAt']),
      content: content?.toString(),
      contentType: json['contentType']?.toString(),
    );
  }
}

/// 资源列表的一页。`nextCursor` 为空表示已经到最后一页。
class ResourcePage {
  const ResourcePage({required this.resources, this.nextCursor});

  final List<Resource> resources;
  final String? nextCursor;

  bool get hasNext => nextCursor != null && nextCursor!.isNotEmpty;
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
