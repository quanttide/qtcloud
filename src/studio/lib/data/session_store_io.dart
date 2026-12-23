import 'dart:async';

import 'package:shared_preferences/shared_preferences.dart';

import 'session_store.dart';

const _tokenKey = 'qtcloud_studio_token';

Future<SessionStore> loadSessionStore() async {
  final preferences = await SharedPreferences.getInstance();
  return PreferencesSessionStore(preferences);
}

/// 平台偏好存储：iOS 走 NSUserDefaults，桌面端走对应平台偏好存储。
class PreferencesSessionStore implements SessionStore {
  PreferencesSessionStore(this._preferences);

  final SharedPreferences _preferences;

  @override
  String? readToken() {
    final value = _preferences.getString(_tokenKey);
    if (value == null || value.isEmpty) {
      return null;
    }
    return value;
  }

  @override
  void writeToken(String token) {
    unawaited(_preferences.setString(_tokenKey, token));
  }

  @override
  void clearToken() {
    unawaited(_preferences.remove(_tokenKey));
  }
}
