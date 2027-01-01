// The first-run welcome card (card firstrunnative, TASK-76012). Fixtures in test/fixtures/onboarding/ stand in for
// GET /api/onboarding (API gap: no shape golden covers the route yet).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/data/errors.dart';
import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/onboarding.dart';
import 'package:didle_ui/state/onboarding_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Map<String, dynamic> ob(String n) =>
    jsonDecode(File('test/fixtures/onboarding/$n.json').readAsStringSync())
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
  Future<OnboardingModel> model(
    Future<Map<String, dynamic>> Function() read,
    Acts a,
  ) async {
    final m = OnboardingModel(read, a);
    await m.run();
    addTearDown(m.dispose);
    return m;
  }

  Future<void> pump(WidgetTester tester, OnboardingModel m) =>
      tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: OnboardingCard(model: m),
          ),
        ),
      );

  testWidgets('first run: shows the stance and the first choices', (t) async {
    await pump(t, await model(() async => ob('fresh'), Acts()));
    expect(find.text(OnboardingCard.stance), findsOneWidget);
    expect(find.textContaining('the choices are yours'), findsOneWidget);
    expect(find.textContaining('Gear:'), findsOneWidget);
    expect(find.textContaining('Quests:'), findsOneWidget);
  });

  testWidgets('already seen: nothing drawn', (t) async {
    await pump(t, await model(() async => ob('seen'), Acts()));
    expect(find.byType(Container), findsNothing);
  });

  testWidgets('route missing or malformed: nothing drawn', (t) async {
    for (final read in <Future<Map<String, dynamic>> Function()>[
      () async => throw const ApiError(ApiErrorKind.notFound, 'x', status: 404),
      () async => throw const ApiError(ApiErrorKind.server, 'off', status: 503),
      () async => <String, dynamic>{},
    ]) {
      await pump(t, await model(read, Acts()));
      expect(find.byType(Container), findsNothing);
    }
  });

  testWidgets('dismiss hides at once and posts dismiss_welcome', (t) async {
    final a = Acts();
    final m = await model(() async => ob('fresh'), a);
    await pump(t, m);
    await t.tap(find.text('Got it, hide this'));
    await t.pump();
    expect(find.byType(Container), findsNothing);
    expect(a.sent.single.$1, '/api/onboarding');
    expect(a.sent.single.$2, {'action': 'dismiss_welcome'});
  });

  testWidgets('a refused dismiss brings the card back with the reason', (
    t,
  ) async {
    final a = Acts()..reply = const ActionReply(500, ok: false);
    final m = await model(() async => ob('fresh'), a);
    await pump(t, m);
    await t.tap(find.text('Got it, hide this'));
    await t.pump();
    expect(find.text(OnboardingCard.stance), findsOneWidget);
    expect(m.note, isNotEmpty);
  });
}
