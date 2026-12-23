// Act meter and boss readiness line of the Live quest strip. Wire: bossReady on the boss row, api card bossready-api (TASK-75468).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/live_api.dart';
import 'package:didle_ui/panels/quest_strip.dart';
import 'package:didle_ui/panels/quests.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

Map<String, dynamic> board({
  Map<String, dynamic>? ready,
  String bossState = 'available',
}) {
  final j = jsonDecode(
    File('test/fixtures/quests.json').readAsStringSync(),
  ) as Map<String, dynamic>;
  for (final q in j['quests'] as List) {
    if (q['id'] == 'sisters_to_the_slaughter') {
      q['state'] = bossState;
      if (ready != null) q['bossReady'] = ready;
    }
  }
  return j;
}

Future<void> pump(WidgetTester t, Map<String, dynamic> j) async {
  t.view.physicalSize = const Size(600, 300);
  t.view.devicePixelRatio = 1;
  addTearDown(t.view.reset);
  await t.pumpWidget(
    TokenScope(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      child: Directionality(
        textDirection: TextDirection.ltr,
        child: QuestStrip(board: QuestBoard(j), quests: QuestsView(j)),
      ),
    ),
  );
}

const ready = {
  'level': 12,
  'recommended': 14,
  'recommendedMerc': 13,
  'floor': 11,
  'floorMerc': 10,
  'gap': 2,
  'gapMerc': 1,
};

void main() {
  testWidgets('act meter and boss line', (t) async {
    await pump(t, board(ready: ready));
    expect(find.text('Act 1: 0 of 6 quests done'), findsOneWidget);
    expect(
      find.text(
        'Andariel: aim for level 14 (11 is the least). You are 2 levels short, 1 level with your mercenary.',
      ),
      findsOneWidget,
    );
  });
  testWidgets('absent bossReady draws the meter only', (t) async {
    await pump(t, board());
    expect(find.text('Act 1: 0 of 6 quests done'), findsOneWidget);
    expect(find.textContaining('Andariel'), findsNothing);
  });
  testWidgets('done boss row shows no readiness', (t) async {
    await pump(t, board(ready: ready, bossState: 'done'));
    expect(find.textContaining('aim for level'), findsNothing);
  });
  test('gap wording', () {
    expect(
      BossReady.from({...ready, 'gap': 0, 'gapMerc': 0})!.line('X'),
      'X: aim for level 14 (11 is the least). You are there.',
    );
    expect(BossReady.from({'recommended': 14}), isNull);
  });
}
