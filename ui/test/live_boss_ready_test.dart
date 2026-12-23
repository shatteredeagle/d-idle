// The Live panel end to end: the quest rows of the board reach the strip (card bossready-ui; wire: bossready-api TASK-75468).
import 'package:didle_ui/live/live_view_model.dart';
import 'package:didle_ui/panels/live.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'live_support.dart';
import 'wire_support.dart';

const _ready = {
  'level': 12,
  'recommended': 14,
  'recommendedMerc': 13,
  'floor': 11,
  'floorMerc': 10,
  'gap': 2,
  'gapMerc': 1,
};

Future<void> pumpLive(WidgetTester t, Map<String, dynamic> quests) async {
  t.view.physicalSize = const Size(1000, 1400);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  final base = TestBase();
  final vm = LiveViewModel(base, FakeLiveApi()..questJson = quests);
  base.load();
  addTearDown(vm.dispose);
  await t.runAsync(
    () => Future<void>.delayed(const Duration(milliseconds: 50)),
  );
  await t.pumpWidget(
    TokenScope(
      tokens: testTokens(),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: Align(
          alignment: Alignment.topLeft,
          child: SingleChildScrollView(child: LivePanel(vm: vm)),
        ),
      ),
    ),
  );
  await t.pump();
}

void main() {
  testWidgets('Live shows the act meter and the boss line', (t) async {
    final q = Map<String, dynamic>.from(fixture('quests'));
    q['quests'] = [
      for (final r in q['quests'] as List)
        (r as Map)['id'] == 'sisters_to_the_slaughter'
            ? <String, dynamic>{
                ...(r as Map<String, dynamic>),
                'bossReady': _ready,
              }
            : r,
    ];
    await pumpLive(t, q);
    expect(find.text('Act 1: 0 of 6 quests done'), findsOneWidget);
    expect(find.textContaining('Andariel: aim for level 14'), findsOneWidget);
  });

  testWidgets('without bossReady only the meter is added', (t) async {
    await pumpLive(t, fixture('quests'));
    expect(find.text('Act 1: 0 of 6 quests done'), findsOneWidget);
    expect(find.textContaining('aim for level'), findsNothing);
  });

  testWidgets('a board without quest rows keeps the strip as it was', (
    t,
  ) async {
    await pumpLive(t, {...fixture('quests_running')}..remove('quests'));
    expect(find.textContaining('quests done'), findsNothing);
    expect(find.textContaining('Den of Evil'), findsWidgets);
  });
}
