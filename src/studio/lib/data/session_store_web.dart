import 'package:web/web.dart' as web;

import 'session_store.dart';

const _tokenKey = 'qtcloud_studio_token';

Future<SessionStore> loadSessionStore() async => _WebSessionStore();

class _WebSessionStore implements SessionStore {
  @override
  String? readToken() {
    final value = web.window.localStorage.getItem(_tokenKey);
    if (value == null || value.isEmpty) {
      return null;
    }
    return value;
  }

  @override
  void writeToken(String token) {
    web.window.localStorage.setItem(_tokenKey, token);
  }

  @override
  void clearToken() {
    web.window.localStorage.removeItem(_tokenKey);
  }
}
