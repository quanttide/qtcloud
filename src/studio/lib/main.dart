import 'package:flutter/material.dart';

import 'app/app.dart';
import 'app/auth_controller.dart';
import 'data/session_store.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final sessionStore = await loadSessionStore();
  runApp(QtCloudApp(authController: AuthController(store: sessionStore)));
}
