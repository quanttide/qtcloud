// 按平台转发：Web 走 window.open，其余平台走系统浏览器。
export 'open_url_io.dart' if (dart.library.js_interop) 'open_url_web.dart';

/// 打开外部地址的统一类型，测试与页面通过它注入实现。
typedef UrlOpener = void Function(String url);
