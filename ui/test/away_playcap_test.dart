// The parked state on the Away card (card capresume, TASK-76008): why the hero stopped and a one-tap Resume, reusing
// PlayCapModel from card uiplaycap. The cap length is read from fixtures of GET /api/playcap (30 min as the owner set it,
// 10 h as the long case). API gap: no shape golden covers /api/playcap yet (api lane).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/away.dart';
import 'package:didle_ui/state/away_model.dart';
import 'package:didle_ui/state/playcap_model.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'golden_guard.dart';

class _Acts implements ActionApi {
  final sent = <String>[];
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add(path);
    return const ActionReply(200, ok: true);
  }
}

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/playcap/$n.json').readAsStringSync())
        as Map<String, dynamic>;

void main() {
  Future<_Acts> pump(
    WidgetTester tester,
    Map<String, dynamic> cap, {
    Map<String, dynamic> away = const {},
    String hint = '',
  }) async {
    tester.view.physicalSize = const Size(620, 700);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final a = _Acts();
    final m = PlayCapModel(() async => cap, a, poll: Duration.zero);
    await tester.runAsync(m.refresh);
    addTearDown(m.dispose);
    final v = AwayView(away);
    final loader = ScopedLoader<AwayView>(() async => v)..seed(v);
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: RepaintBoundary(
            key: const ValueKey('shot'),
            child: AwayPanel(
              model: loader,
              playcap: m,
              hint: () => hint,
              now: () => DateTime.utc(2026, 12, 27, 20, 25),
            ),
          ),
        ),
      ),
    );
    await tester.pump(const Duration(milliseconds: 50));
    return a;
  }

  final away = {
    'deathRecords': [
      {'cause': 'Mephisto fire', 'area': 'Cold Plains', 'level': 17},
    ],
  };

  testWidgets(
    'parked, 30 min cap: why, hint and Resume, even with nothing else',
    (tester) async {
      final a = await pump(tester, {
        ...fx('parked_60'),
        'minutes': 30,
      }, hint: 'Tap Resume to start a new period.');
      expect(find.text('Parked: waiting for you'), findsOneWidget);
      expect(
        find.textContaining('The 30 min play-time cap was reached'),
        findsOneWidget,
      );
      expect(find.text('Tap Resume to start a new period.'), findsOneWidget);
      await tester.tap(find.text('Resume'));
      await tester.pump();
      expect(a.sent, ['/api/playcap/resume']);
    },
  );

  testWidgets('parked, 10 h cap shows the long span', (tester) async {
    await pump(tester, fx('parked_10h'), away: away);
    expect(
      find.textContaining('The 10 h play-time cap was reached'),
      findsOneWidget,
    );
    expect(find.textContaining('Died in Cold Plains'), findsOneWidget);
    expect(find.text('Resume'), findsOneWidget);
  });

  testWidgets('running, off or unreadable cap adds nothing', (tester) async {
    await pump(tester, fx('running_60'), away: away);
    expect(find.text('Resume'), findsNothing);
    expect(find.textContaining('Parked'), findsNothing);
    await pump(tester, fx('off'), away: away);
    expect(find.text('Resume'), findsNothing);
    await pump(tester, {'parked': 'x', 'enabled': true}, away: away);
    expect(find.text('Resume'), findsNothing);
  });

  testWidgets('golden: parked above the digest', (tester) async {
    await pump(tester, {...fx('parked_60'), 'minutes': 30}, away: away);
    await expectLater(
      find.byKey(const ValueKey('shot')),
      osGolden('goldens/${Platform.operatingSystem}/away_playcap_parked.png'),
    );
  });
}
