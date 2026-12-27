// The play-time cap card (card uiplaycap, TASK-75999). Fixtures in test/fixtures/playcap/ stand in for GET /api/playcap
// (API gap: no shape golden covers the route yet). Both a 60 min and a 10 h cap run through every state (ADR 0041).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/playcap_card.dart';
import 'package:didle_ui/state/playcap_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Map<String, dynamic> pc(String n) =>
    jsonDecode(File('test/fixtures/playcap/$n.json').readAsStringSync())
        as Map<String, dynamic>;

class Acts implements ActionApi {
  bool token = true;
  final sent = <(String, Map<String, dynamic>?)>[];
  ActionReply reply = const ActionReply(200, ok: true);
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return reply;
  }
}

void main() {
  final now = DateTime.utc(2026, 12, 27, 20, 25);

  Future<PlayCapModel> model(Map<String, dynamic> j, Acts a) async {
    final m = PlayCapModel(() async => j, a, poll: Duration.zero);
    await m.refresh();
    addTearDown(m.dispose);
    return m;
  }

  Future<void> pump(WidgetTester tester, PlayCapModel m, {String hint = ''}) =>
      tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: PlayCapCard(model: m, hint: hint, now: () => now),
          ),
        ),
      );

  test('view maths: elapsed from minutes and remaining, spans', () {
    final v = PlayCapView(pc('running_60'));
    expect(v.elapsedSec, 60 * 60 - 2280);
    expect(v.phase, PlayCapPhase.running);
    expect(PlayCapView(pc('soon_60')).phase, PlayCapPhase.soon);
    expect(PlayCapView(pc('parked_10h')).phase, PlayCapPhase.parked);
    expect(PlayCapView.span(3600), '1 h');
    expect(PlayCapView.span(30600), '8 h 30 min');
    expect(PlayCapView.span(2280), '38 min');
    // Defensive: an empty object is an off cap, not a crash.
    expect(PlayCapView({}).enabled, isFalse);
  });

  testWidgets('running, 1 h (60 min) cap', (tester) async {
    await pump(tester, await model(pc('running_60'), Acts()));
    expect(find.textContaining('22 min of 1 h'), findsOneWidget);
    expect(find.textContaining('38 min left'), findsOneWidget);
    expect(find.text('Resume'), findsNothing);
  });

  testWidgets('running, 10 h cap shows hours, no literal 60', (tester) async {
    await pump(tester, await model(pc('running_10h'), Acts()));
    expect(find.textContaining('4 h of 10 h'), findsOneWidget);
    expect(find.textContaining('6 h left'), findsOneWidget);
  });

  testWidgets('soon: warns and says a tap restarts the clock', (tester) async {
    await pump(tester, await model(pc('soon_60'), Acts()));
    expect(find.text('Check-in due soon'), findsOneWidget);
    expect(find.textContaining('7 min left'), findsOneWidget);
    expect(find.textContaining('restarts the clock'), findsOneWidget);
  });

  testWidgets('parked, 1 h and 10 h: since, why, hint, Resume', (
    tester,
  ) async {
    await pump(
      tester,
      await model(pc('parked_60'), Acts()),
      hint: 'Tap Resume or open the dashboard',
    );
    expect(find.textContaining('1 h play-time cap'), findsOneWidget);
    expect(find.textContaining('25 min ago'), findsOneWidget);
    expect(find.text('Tap Resume or open the dashboard'), findsOneWidget);
    expect(find.text('Resume'), findsOneWidget);

    await pump(tester, await model(pc('parked_10h'), Acts()));
    await tester.pump();
    expect(find.textContaining('10 h play-time cap'), findsOneWidget);
    expect(find.textContaining('12 h 25 min ago'), findsOneWidget);
    expect(find.textContaining('starts a new cap period'), findsOneWidget);
  });

  testWidgets('off, 503 and 404: nothing drawn', (tester) async {
    await pump(tester, await model(pc('off'), Acts()));
    expect(find.byType(Container), findsNothing);
    for (final e in [
      const ApiError(ApiErrorKind.server, 'off', status: 503),
      const ApiError(ApiErrorKind.notFound, 'no route', status: 404),
    ]) {
      final m = PlayCapModel(() async => throw e, Acts(), poll: Duration.zero);
      await m.refresh();
      await pump(tester, m);
      expect(m.visible, isFalse);
      expect(find.byType(Container), findsNothing);
    }
  });

  testWidgets('Resume posts {} to /api/playcap/resume and takes the reply', (
    tester,
  ) async {
    final a = Acts()
      ..reply = ActionReply.parse(200, {...pc('running_60'), 'ok': true});
    var j = pc('parked_60');
    final m = PlayCapModel(() async => j, a, poll: Duration.zero);
    await m.refresh();
    addTearDown(m.dispose);
    await pump(tester, m);
    j = pc('running_60'); // what the re-read returns after the resume
    await tester.tap(find.text('Resume'));
    await tester.pump();
    await tester.pump();
    expect(a.sent.single.$1, '/api/playcap/resume');
    expect(a.sent.single.$2, isEmpty);
    expect(m.view!.parked, isFalse);
    expect(find.text('Resume'), findsNothing);
    expect(find.textContaining('left'), findsOneWidget);
  });

  testWidgets('Resume: a refusal and a missing token are said in words', (
    tester,
  ) async {
    final a = Acts()..reply = const ActionReply(409, reason: 'not parked');
    final m = await model(pc('parked_60'), a);
    await pump(tester, m);
    await tester.tap(find.text('Resume'));
    await tester.pump();
    await tester.pump();
    expect(find.text('Resume: not parked'), findsOneWidget);

    final b = Acts()..token = false;
    final m2 = await model(pc('parked_60'), b);
    await pump(tester, m2);
    await tester.tap(find.text('Resume'));
    await tester.pump();
    expect(b.sent, isEmpty);
    expect(find.textContaining('access token'), findsOneWidget);
  });
}
