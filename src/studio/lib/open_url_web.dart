// Web：新标签打开（量潮云工作台部署为 Flutter Web）。
import 'package:web/web.dart' as web;

void openUrl(String url) {
  web.window.open(url, '_blank');
}
