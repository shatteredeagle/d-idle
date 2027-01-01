// Card ptsnative: with Auto-spend off the player places stat and skill points by hand in the Builds panel. The wire is
// the existing POST /api/hero/points/stat and /skill (fixtures hand-written from the Go structs, not recorded: U live).
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/builds.dart';
import 'package:flutter_test/flutter_test.dart';

import 'builds_test.dart' hide main;
import 'fixtures.dart';

import 'package:didle_ui/panels/section_bits.dart';

import 'golden_guard.dart';

import 'dart:io';

Finder plus(String label) => btn(label);

void main() {
  // Two classes: the stat keys and skill ids come from the served rows, never from a table in the client.
  final cases = [
    ('points_hand_paladin', 'skills_hand_paladin', 'Smite', 101, 'Strength'),
    ('points_hand_sorc', 'skills_hand_sorc', 'Fire Bolt', 36, 'Energy'),
  ];
  for (final (pts, sk, skill, id, stat) in cases) {
    testWidgets('$pts: plus buttons spend one stat and one skill point', (
      tester,
    ) async {
      final (a, desk, _) = await rig(tester, points: fixture(pts), skills: sk);
      expect(plus('Add one point to $stat'), findsOneWidget);
      await tester.tap(plus('Add one point to $stat'));
      await tester.pump();
      await tester.pump();
      final key = fixture(pts)['stats'].firstWhere((r) => r['name'] == stat);
      expect(a.sent.first.$1, '/api/hero/points/stat');
      expect(a.sent.first.$2, {'stat': key['key']});
      await tester.tap(plus('Add one point to $skill'));
      await tester.pump();
      await tester.pump();
      expect(a.sent.last.$1, '/api/hero/points/skill');
      expect(a.sent.last.$2, {'skill': id, 'confirm': false});
      expect(desk.view!.byHand, isTrue);
    });
  }

  testWidgets('Auto-spend on: no plus buttons at all', (tester) async {
    await rig(
      tester,
      points: fixture('points_auto_on'),
      skills: 'skills_hand_paladin',
    );
    expect(plus('Add one point to Strength'), findsNothing);
    expect(plus('Add one point to Smite'), findsNothing);
    expect(find.textContaining('Turn Auto-spend off'), findsOneWidget);
  });

  testWidgets('no switch served (older bot): no plus buttons', (tester) async {
    final p = fixture('points_hand_paladin')..['road'] = {'plan': 'x'};
    await rig(tester, points: p, skills: 'skills_hand_paladin');
    expect(plus('Add one point to Strength'), findsNothing);
  });

  testWidgets('skill spending off on the bot (allocate false): stats only', (
    tester,
  ) async {
    await rig(tester, points: fixture('points_hand_paladin'), skills: 'skills');
    expect(plus('Add one point to Strength'), findsOneWidget);
    expect(plus('Add one point to Smite'), findsNothing);
  });

  testWidgets('no points left: the plus buttons are shown disabled', (
    tester,
  ) async {
    final (a, _, _) = await rig(
      tester,
      points: fixture('points_hand_none'),
      skills: 'skills_hand_paladin',
    );
    final b = tester.widget<PanelButton>(
      plus('Cannot add a point to Strength: no unspent stat points'),
    );
    expect(b.onTap, isNull);
    expect(a.sent, isEmpty);
  });

  testWidgets(
    'a skill the bot refuses: its reason shows; needsConfirm asks, second press confirms',
    (tester) async {
      final (a, desk, _) = await rig(
        tester,
        points: fixture('points_hand_paladin'),
        skills: 'skills_hand_paladin',
      );
      a.replies.add(
        const ActionReply(
          200,
          ok: false,
          reason: 'Smite is not supported yet.',
          body: {'needsConfirm': true},
        ),
      );
      await tester.tap(plus('Add one point to Smite'));
      await tester.pump();
      await tester.pump();
      expect(find.textContaining('Press the skill again'), findsOneWidget);
      await tester.tap(
        find.byWidgetPredicate(
          (w) => w is PanelButton && w.label == 'Spend anyway',
        ),
      );
      await tester.pump();
      await tester.pump();
      expect(a.sent.last.$2, {'skill': 101, 'confirm': true});
      expect(desk.confirmSkill, 0);
      a.replies.add(
        const ActionReply(409, code: 'not_now', reason: 'A fight is on.'),
      );
      await tester.tap(plus('Add one point to Smite'));
      await tester.pump();
      await tester.pump();
      expect(find.text('A fight is on.'), findsOneWidget);
    },
  );

  testWidgets('golden: Builds with Auto-spend off', (tester) async {
    await rig(
      tester,
      points: fixture('points_hand_paladin'),
      skills: 'skills_hand_paladin',
      width: 900,
    );
    await expectLater(
      find.byType(BuildsPanel),
      osGolden('goldens/${Platform.operatingSystem}/builds_by_hand.png'),
    );
  });
}
