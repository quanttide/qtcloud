import 'package:flutter_test/flutter_test.dart';
import 'package:qtcloud_studio/data/session_store.dart';
import 'package:shared_preferences/shared_preferences.dart';

void main() {
  TestWidgetsFlutterBinding.ensureInitialized();

  test('平台偏好存储读取、写入与清理登录令牌', () async {
    SharedPreferences.setMockInitialValues({
      'qtcloud_studio_token': 'saved-token',
    });

    final store = await loadSessionStore();
    expect(store.readToken(), 'saved-token');

    store.writeToken('new-token');
    expect(store.readToken(), 'new-token');

    store.clearToken();
    expect(store.readToken(), isNull);
  });
}
