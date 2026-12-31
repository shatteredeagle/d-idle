// uiwordsshort (TASK-76232): the short loadout.summary[] lines show in full, up to 4; a longer list folds the rest.
// The view is the recorded Sorceress reply with the summary replaced by the short wire forms of TASK-74640
// (docs/probes/api-words-short-2026-12-16.md); the text is synthetic, not a new recording (U until re-recorded).
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'loadout_edit_test.dart' show pumpHero;

Map<String, dynamic> withSummary(List<String> lines) =>
    Map<String, dynamic>.of(fixture('loadout'))..['summary'] = lines;

void main() {
  testWidgets('4 short summary lines all show, no More', (t) async {
    final lines = [
      'Fights with Static Field.',
      'Auras: Frozen Armor.',
      'Not learned yet: Holy Shield.',
      'The list follows new skills.',
    ];
    await pumpHero(t, withSummary(lines), null);
    for (final s in lines) {
      expect(find.text(s), findsOneWidget);
    }
    expect(find.textContaining('More ('), findsNothing);
  });

  testWidgets('5 lines: 4 in full, one behind More (1)', (t) async {
    final lines = ['A one.', 'B two.', 'C three.', 'D four.', 'E five.'];
    await pumpHero(t, withSummary(lines), null);
    for (final s in lines.take(4)) {
      expect(find.text(s), findsOneWidget);
    }
    expect(find.text('E five.'), findsNothing);
    expect(find.textContaining('More (1)'), findsOneWidget);
  });

  testWidgets('Mercenary and Gear lines do not count toward the four', (
    t,
  ) async {
    final lines = [
      'A one.',
      'B two.',
      'C three.',
      'D four.',
      'Mercenary: Rogue, level 12.',
      'Gear: Staff (weapon).',
    ];
    await pumpHero(t, withSummary(lines), null);
    expect(find.text('D four.'), findsOneWidget);
    expect(find.textContaining('More ('), findsNothing);
  });
}
