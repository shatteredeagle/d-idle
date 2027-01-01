// The next-unlock chip on the Live header (card nextunlockchip): text from the data, hidden when nothing is locked or
// the routes gave nothing. Wiring in app.dart is the integrator's patch; this test mounts LivePanel directly.
// Regenerate the golden: flutter test --update-goldens test/unlock_chip_test.dart (Linux only; Mac goldens not run).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/panels/unlocks.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/state/unlocks_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'golden_guard.dart';
import 'live_support.dart';

UnlocksView view(String fixtureName) {
  final j =
      jsonDecodeFile('test/fixtures/$fixtureName.json') as Map<String, dynamic>;
  return UnlocksView(j, null);
}

Object? jsonDecodeFile(String p) => jsonDecode(File(p).readAsStringSync());

Future<void> host(WidgetTester tester, UnlocksView? v) async {
  tester.view.physicalSize = const Size(600, 500);
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final base = TestBase()..load();
  final vm = LiveViewModel(base, FakeLiveApi());
  final m = ScopedLoader<UnlocksView>(() async => v!);
  if (v != null) m.seed(v);
  await tester.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: SingleChildScrollView(
          child: RepaintBoundary(
            key: const ValueKey('shot'),
            child: LivePanel(
              vm: vm,
              unlockChip: UnlockChip(model: m),
            ),
          ),
        ),
      ),
    ),
  );
  await tester.pump();
}

void main() {
  testWidgets('shows the next locked entry with have/need', (tester) async {
    await host(tester, view('automation_locked'));
    expect(find.text('Next: Auto vendor 1/3'), findsOneWidget);
    await expectLater(
      find.byKey(const ValueKey('shot')),
      osGolden('goldens/${Platform.operatingSystem}/unlock_chip.png'),
    );
  });

  testWidgets('hidden when all is unlocked or no data came', (tester) async {
    await host(tester, view('automation_all_unlocked'));
    expect(find.byKey(const ValueKey('unlock-chip')), findsNothing);
    await host(tester, null);
    expect(find.byKey(const ValueKey('unlock-chip')), findsNothing);
  });

  test('parses defensively', () {
    expect(nextLocked(UnlocksView(null, null)).$1, isNull);
    expect(nextLocked(UnlocksView({'automations': 5}, {'next': 3})).$1, isNull);
    final (t, r) = nextLocked(
      UnlocksView({
        'automations': [
          {'title': 'X', 'unlocked': false, 'have': 2, 'need': 4},
        ],
      }, null),
    );
    expect((t, r?.have, r?.need), ('X', 2, 4));
  });
}
