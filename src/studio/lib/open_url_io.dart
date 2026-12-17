// 非 Web 平台：只把地址打出来，不为桌面端引入额外依赖（部署目标只有 Web）。
import 'dart:developer' as developer;

void openUrl(String url) {
  developer.log(url, name: 'qtcloud_studio');
}
