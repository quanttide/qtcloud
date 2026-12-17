/// Studio 运行时配置，构建时通过 `--dart-define` 注入。
class AppConfig {
  const AppConfig._();

  /// Provider 基址，例如 `http://127.0.0.1:8080`。
  static const String apiBaseUrl = String.fromEnvironment(
    'QTCLOUD_API_BASE',
    defaultValue: 'http://127.0.0.1:8080',
  );

  /// Provider 凭据。本地开发可注入管理口令，生产环境待登录态接入后替换。
  static const String apiToken = String.fromEnvironment('QTCLOUD_API_TOKEN');

  static String? get authorizationHeader {
    final token = apiToken.trim();
    if (token.isEmpty) {
      return null;
    }
    if (token.toLowerCase().startsWith('bearer ')) {
      return token;
    }
    return 'Bearer $token';
  }
}
