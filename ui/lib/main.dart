// d.idle native window, slice one: the live hero status panel over the bot's local API.
// Env: D2_API (base URL, default the watch port), D2_TOKEN (access token, never argv), SHOT_OUT (write one PNG of the
// window once data arrived, then exit: the in-app screenshot harness).
import 'dart:io';

import 'package:flutter/services.dart';
import 'package:flutter/widgets.dart';

import 'app.dart';
import 'data/client.dart';
import 'shot.dart';
import 'state/live_model.dart';
import 'theme/tokens.dart';

Future<void> main() async {
  WidgetsFlutterBinding.ensureInitialized();
  final env = Platform.environment;
  final tokens = Tokens.parse(
    await rootBundle.loadString('assets/tokens.json'),
  );
  final model = LiveModel(
    ApiClient(
      env['D2_API'] ?? 'http://127.0.0.1:8890',
      token: env['D2_TOKEN'] ?? '',
    ),
  );
  final out = env['SHOT_OUT'];
  runApp(
    RepaintBoundary(
      key: shotKey,
      child: DidleApp(tokens: tokens, model: model),
    ),
  );
  if (out != null && out.isNotEmpty) shootWhenReady(model, out);
  model.run();
}
