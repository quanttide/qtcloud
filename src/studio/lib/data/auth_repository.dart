import 'dart:async';
import 'dart:convert';

import 'package:http/http.dart' as http;

/// 身份云登录异常：只携带可直接展示给用户的中文说明。
class AuthException implements Exception {
  const AuthException(this.message);

  final String message;

  @override
  String toString() => message;
}

/// 身份云账号登录数据源。
abstract class AuthRepository {
  Future<String> login({required String username, required String password});
}

/// 身份云 OAuth 密码登录适配（`POST /oauth/token`）。
class ProviderAuthRepository implements AuthRepository {
  ProviderAuthRepository({required this.baseUrl, http.Client? client})
    : _client = client ?? http.Client();

  final String baseUrl;
  final http.Client _client;

  static const Duration _timeout = Duration(seconds: 90);

  @override
  Future<String> login({
    required String username,
    required String password,
  }) async {
    final normalized = baseUrl.replaceAll(RegExp(r'/+$'), '');
    final http.Response response;
    try {
      response = await _client
          .post(
            Uri.parse('$normalized/oauth/token'),
            headers: {'Content-Type': 'application/x-www-form-urlencoded'},
            body: {
              'grant_type': 'password',
              'username': username,
              'password': password,
            },
          )
          .timeout(_timeout);
    } on TimeoutException {
      throw const AuthException('登录超时，请稍后重试。');
    } on http.ClientException {
      throw const AuthException('登录失败，请检查网络后重试。');
    } catch (_) {
      throw const AuthException('登录失败，请稍后重试。');
    }

    if (response.statusCode != 200) {
      if (response.statusCode == 400 || response.statusCode == 401) {
        throw const AuthException('账号或密码不正确，或账号已停用。');
      }
      if (response.statusCode == 403) {
        throw const AuthException('该账号没有工作台访问权限。');
      }
      if (response.statusCode == 429) {
        throw const AuthException('尝试次数过多，请稍后重试。');
      }
      if (response.statusCode >= 500) {
        throw const AuthException('登录服务暂时不可用，请稍后重试。');
      }
      throw const AuthException('登录失败，请稍后重试。');
    }

    final Object? decoded;
    try {
      decoded = jsonDecode(utf8.decode(response.bodyBytes));
    } catch (_) {
      throw const AuthException('登录响应异常，请稍后重试。');
    }
    if (decoded is! Map<String, dynamic>) {
      throw const AuthException('登录响应异常，请稍后重试。');
    }
    final token = decoded['access_token'];
    if (token is! String || token.isEmpty) {
      throw const AuthException('登录响应异常，请稍后重试。');
    }
    return token;
  }

  void close() => _client.close();
}
