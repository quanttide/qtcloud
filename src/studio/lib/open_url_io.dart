// 非 Web 平台：通过系统浏览器打开外部链接。
import 'dart:async';
import 'dart:developer' as developer;

import 'package:url_launcher/url_launcher.dart';

void openUrl(String url) {
  final uri = Uri.tryParse(url);
  if (uri == null || !uri.hasScheme) {
    return;
  }
  unawaited(_launch(uri));
}

Future<void> _launch(Uri uri) async {
  try {
    await launchUrl(uri, mode: LaunchMode.externalApplication);
  } catch (error) {
    developer.log('打开外部链接失败: $error', name: 'qtcloud_studio');
  }
}
