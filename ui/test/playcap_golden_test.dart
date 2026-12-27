// Goldens of the play-time cap card in the Live panel: running and parked (goldens/<os>/playcap_*.png). Ahem font: pins layout
// and colours, not glyph shapes. Regenerate: flutter test --update-goldens test/playcap_golden_test.dart
// API gap: /api/playcap has no shape golden yet; the replies are test/fixtures/playcap/.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/state/playcap_model.dart';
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
  Future<void> shot(WidgetTester tester, String fixtureName) async {
    tester.view.physicalSize = const Size(620, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final j =
        jsonDecode(
              File(
                'test/fixtures/playcap/$fixtureName.json',
              ).readAsStringSync(),
            )
            as Map<String, dynamic>;
    final m = PlayCapModel(() async => j, _NoActions(), poll: Duration.zero);
    await tester.runAsync(m.refresh);
    addTearDown(m.dispose);
    final base = TestBase()..load();
    final vm = LiveViewModel(base, FakeLiveApi());
    addTearDown(vm.dispose);
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: LivePanel(vm: vm, playcap: m),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 50));
    await expectLater(
      find.byType(LivePanel),
      osGolden('goldens/${Platform.operatingSystem}/playcap_$fixtureName.png'),
    );
  }

  testWidgets('running', (t) => shot(t, 'running_60'));
  testWidgets('parked', (t) => shot(t, 'parked_60'));
}
