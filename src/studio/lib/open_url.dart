// 按平台转发：Web 走 window.open，其余平台只打印地址。
export 'open_url_io.dart' if (dart.library.js_interop) 'open_url_web.dart';
