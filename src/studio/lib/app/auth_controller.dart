import 'package:flutter/foundation.dart';

import '../data/session_store.dart';

/// 工作台登录态：持有访问令牌并在失效时通知界面回到登录页。
class AuthController extends ChangeNotifier {
  AuthController({SessionStore? store})
    : _store = store ?? createSessionStore() {
    final stored = _store.readToken();
    if (stored != null && stored.isNotEmpty) {
      _token = stored;
    }
  }

  final SessionStore _store;
  String? _token;
  String? _notice;

  bool get isAuthenticated => _token != null && _token!.isNotEmpty;
  String? get token => _token;
  String? get notice => _notice;

  String? get authorizationHeader =>
      isAuthenticated ? 'Bearer ${_token!}' : null;

  void login(String token) {
    _token = token;
    _notice = null;
    _store.writeToken(token);
    notifyListeners();
  }

  void logout() {
    _token = null;
    _notice = null;
    _store.clearToken();
    notifyListeners();
  }

  /// 接口返回 401 时清理令牌并提示重新登录。
  void expire() {
    if (_token == null) {
      return;
    }
    _token = null;
    _notice = '登录状态已失效，请重新登录后再试。';
    _store.clearToken();
    notifyListeners();
  }
}
