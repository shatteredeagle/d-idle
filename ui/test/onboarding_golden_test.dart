// Golden of the first-run welcome card in the Live panel (goldens/<os>/onboarding_welcome.png). Ahem font: pins layout and
// colours, not glyph shapes. Regenerate: flutter test --update-goldens test/onboarding_golden_test.dart
// API gap: /api/onboarding has no shape golden yet; the reply is test/fixtures/onboarding/fresh.json.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/state/onboarding_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'golden_guard.dart';
import 'live_support.dart';

class _NoActions implements ActionApi {
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async =>
      const ActionReply(200, ok: true);
}

void main() {
  testWidgets('welcome', (tester) async {
    tester.view.physicalSize = const Size(620, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final j = jsonDecode(
      File('test/fixtures/onboarding/fresh.json').readAsStringSync(),
    ) as Map<String, dynamic>;
    final m = OnboardingModel(() async => j, _NoActions());
    await tester.runAsync(m.run);
    addTearDown(m.dispose);
    final base = TestBase()..load();
    final vm = LiveViewModel(base, FakeLiveApi());
    addTearDown(vm.dispose);
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: LivePanel(vm: vm, onboarding: m),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 50));
    await expectLater(
      find.byType(LivePanel),
      osGolden('goldens/${Platform.operatingSystem}/onboarding_welcome.png'),
    );
  });
}
