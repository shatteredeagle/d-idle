import 'package:flutter/widgets.dart';

import 'panels/hero_panel.dart';
import 'state/live_model.dart';
import 'theme/tokens.dart';

class DidleApp extends StatelessWidget {
  const DidleApp({super.key, required this.tokens, required this.model});
  final Tokens tokens;
  final LiveModel model;

  @override
  Widget build(BuildContext context) {
    return TokenScope(
      tokens: tokens,
      child: WidgetsApp(
        color: tokens.color('bg'),
        title: 'd.idle',
        debugShowCheckedModeBanner: false,
        pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
          settings: settings,
          pageBuilder: (c, _, _) => builder(c),
        ),
        builder: (c, _) => ColoredBox(
          color: tokens.color('bg'),
          child: Align(
            alignment: Alignment.topLeft,
            child: Padding(
              padding: EdgeInsets.all(tokens.space('x6')),
              child: HeroPanel(model: model),
            ),
          ),
        ),
      ),
    );
  }
}
