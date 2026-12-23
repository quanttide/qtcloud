// 登录令牌存储：Web 走浏览器 localStorage；原生平台由 main 在启动前
// 通过 loadSessionStore 加载平台偏好存储；组件测试使用 MemorySessionStore。

import 'session_store_io.dart'
    if (dart.library.js_interop) 'session_store_web.dart'
    as platform;

abstract interface class SessionStore {
  String? readToken();
  void writeToken(String token);
  void clearToken();
}

/// 内存令牌存储：用于组件测试，可注入初始令牌模拟已登录。
class MemorySessionStore implements SessionStore {
  MemorySessionStore([this._token]);

  String? _token;

  @override
  String? readToken() => _token;

  @override
  void writeToken(String token) {
    _token = token;
  }

  @override
  void clearToken() {
    _token = null;
  }
}

Future<SessionStore> loadSessionStore() => platform.loadSessionStore();
