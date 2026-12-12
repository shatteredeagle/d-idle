// Pixel-reference harness: the panel at a fixed size against a golden kept per OS (goldens/<os>/). Regenerate with
// `flutter test --update-goldens test/hero_panel_golden_test.dart`. The test font is Ahem (blocks): this pins layout, bars
// and colours, not glyph shapes; the real-window shot (SHOT_OUT) shows the text.
import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/data/models.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';

void main() {
  testWidgets('hero panel golden', (tester) async {
    tester.view.physicalSize = const Size(560, 520);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final m = LiveModel(ApiClient('http://127.0.0.1:1'))
      ..seed(
        HeroStatus(fixture('hero')),
        Glance(fixture('glance')),
        Uptime(fixture('uptime')),
      );
    await tester.pumpWidget(
      DidleApp(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        model: m,
      ),
    );
    await expectLater(
      find.byType(DidleApp),
      matchesGoldenFile('goldens/${Platform.operatingSystem}/hero_panel.png'),
    );
  });
}
