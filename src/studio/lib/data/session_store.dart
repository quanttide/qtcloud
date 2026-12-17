// 登录令牌存储：Web 走浏览器 localStorage，刷新与重新打开保留；
// 非 Web 环境（组件测试）用内存实现。

import 'session_store_memory.dart'
    if (dart.library.js_interop) 'session_store_web.dart'
    as platform;

abstract interface class SessionStore {
  String? readToken();
  void writeToken(String token);
  void clearToken();
}

/// 内存令牌存储：用于非 Web 环境与测试，可注入初始令牌模拟已登录。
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

SessionStore createSessionStore() => platform.createSessionStore();
