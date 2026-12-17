import 'dart:async';

import 'package:http/http.dart' as http;

/// 数据访问层错误的用户可读分类；页面只展示文案，不暴露接口与状态码。
enum RepositoryErrorKind {
  unauthorized,
  forbidden,
  notFound,
  conflict,
  validation,
  rateLimited,
  server,
  network,
  malformed,
  unknown,
}

/// 数据访问层统一错误类型，页面只展示 [message]，不泄露底层细节。
class RepositoryException implements Exception {
  const RepositoryException(
    this.message, {
    this.kind = RepositoryErrorKind.unknown,
    this.statusCode,
  });

  final String message;
  final RepositoryErrorKind kind;
  final int? statusCode;

  @override
  String toString() => message;
}

const _malformedMessage = '返回的数据格式异常，请稍后重试。';

/// 将 HTTP 状态码映射为人可以让用户读懂的说明，不携带端点、状态码或上游原文。
RepositoryException repositoryExceptionForStatus(
  int statusCode, {
  String? action,
}) {
  final RepositoryErrorKind kind;
  String message;
  if (statusCode == 401) {
    kind = RepositoryErrorKind.unauthorized;
    message = '登录状态已失效，请重新登录后再试。';
  } else if (statusCode == 403) {
    kind = RepositoryErrorKind.forbidden;
    message = '没有权限执行此操作。';
  } else if (statusCode == 404) {
    kind = RepositoryErrorKind.notFound;
    message = '请求的内容不存在或已被移除。';
  } else if (statusCode == 409) {
    kind = RepositoryErrorKind.conflict;
    message = action == '创建项目' ? '项目名称已存在，请更换后重试。' : '内容已被其他人修改，请刷新后重试。';
  } else if (statusCode == 400 || statusCode == 422) {
    kind = RepositoryErrorKind.validation;
    message = '提交的内容有误，请检查后重试。';
  } else if (statusCode == 429) {
    kind = RepositoryErrorKind.rateLimited;
    message = '操作过于频繁，请稍后重试。';
  } else if (statusCode >= 500) {
    kind = RepositoryErrorKind.server;
    message = '服务暂时不可用，请稍后重试。';
  } else {
    kind = RepositoryErrorKind.unknown;
    message = '操作未能完成，请稍后重试。';
  }
  return RepositoryException(
    action == null ? message : '$action失败：$message',
    kind: kind,
    statusCode: statusCode,
  );
}

RepositoryException repositoryMalformedError({String? action}) {
  return RepositoryException(
    action == null ? _malformedMessage : '$action失败：$_malformedMessage',
    kind: RepositoryErrorKind.malformed,
  );
}

/// 将网络与解析异常统一折叠成用户可读错误，避免把异常对象直接展示在界面上。
RepositoryException repositoryExceptionFromError(
  Object error, {
  String? action,
}) {
  if (error is RepositoryException) {
    return error;
  }
  RepositoryErrorKind kind;
  String message;
  if (error is TimeoutException) {
    kind = RepositoryErrorKind.network;
    message = '请求超时，请稍后重试。';
  } else if (error is http.ClientException) {
    kind = RepositoryErrorKind.network;
    message = '网络连接失败，请检查网络后重试。';
  } else if (error is FormatException) {
    kind = RepositoryErrorKind.malformed;
    message = _malformedMessage;
  } else {
    kind = RepositoryErrorKind.unknown;
    message = '操作未能完成，请稍后重试。';
  }
  return RepositoryException(
    action == null ? message : '$action失败：$message',
    kind: kind,
  );
}

String repositoryErrorMessage(Object? error) {
  if (error is RepositoryException) {
    return error.message;
  }
  if (error == null) {
    return '操作未能完成，请稍后重试。';
  }
  return repositoryExceptionFromError(error).message;
}
