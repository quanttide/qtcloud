/// 数据访问层统一错误类型，页面只展示 [message]，不泄露底层细节。
class RepositoryException implements Exception {
  const RepositoryException(this.message);

  final String message;

  @override
  String toString() => message;
}

String repositoryErrorMessage(Object? error) {
  if (error is RepositoryException) {
    return error.message;
  }
  if (error == null) {
    return '未知错误';
  }
  return error.toString();
}
