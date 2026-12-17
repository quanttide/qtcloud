/// Studio 运行时配置，构建时通过 `--dart-define` 注入。
class AppConfig {
  const AppConfig._();

  /// Provider 基址，例如 `http://127.0.0.1:8080`。
  static const String apiBaseUrl = String.fromEnvironment(
    'QTCLOUD_API_BASE',
    defaultValue: 'http://127.0.0.1:8080',
  );

  /// 身份云认证基址，例如 `http://127.0.0.1:8081`。
  static const String authBaseUrl = String.fromEnvironment(
    'QTCLOUD_AUTH_BASE',
    defaultValue: 'http://127.0.0.1:8081',
  );
}
