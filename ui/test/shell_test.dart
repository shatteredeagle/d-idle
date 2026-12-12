import 'dart:io';

import 'package:didle_ui/app.dart';
import 'package:didle_ui/data/client.dart';
import 'package:didle_ui/effects/budget.dart';
import 'package:didle_ui/state/live_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/services.dart';
import 'package:flutter_test/flutter_test.dart';

Future<void> pumpShell(WidgetTester tester, Size size) async {
  tester.view.physicalSize = size;
  tester.view.devicePixelRatio = 1;
  addTearDown(tester.view.reset);
  final b = EffectsBudget(
    policy: const EffectsPolicy(glowIdleAfter: Duration.zero),
  );
  addTearDown(b.dispose);
  await tester.pumpWidget(
    DidleApp(
      tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
      model: LiveModel(ApiClient('http://127.0.0.1:1')),
      budget: b,
    ),
  );
  await tester.pump();
  await tester.pump(const Duration(milliseconds: 300));
}

void main() {
  testWidgets('sidebar shows Live, Vault, Quests, Settings', (tester) async {
    await pumpShell(tester, const Size(1280, 800));
    for (final l in ['Live', 'Vault', 'Quests', 'Settings']) {
      expect(find.text(l), findsOneWidget);
    }
  });

  testWidgets('arrow keys move the selection and the content follows', (
    tester,
  ) async {
    await pumpShell(tester, const Size(1280, 800));
    expect(find.textContaining('coming soon'), findsNothing);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowDown);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.text('Vault: coming soon'), findsOneWidget);
    await tester.sendKeyEvent(LogicalKeyboardKey.arrowUp);
    await tester.pump(const Duration(milliseconds: 300));
    expect(find.textContaining('coming soon'), findsNothing);
  });

  testWidgets(
    'narrow window collapses to the rail; wide shows labels; Ctrl+B toggles',
    (tester) async {
      await pumpShell(tester, const Size(1000, 640));
      expect(find.text('Vault'), findsNothing);
      await tester.sendKeyDownEvent(LogicalKeyboardKey.controlLeft);
      await tester.sendKeyEvent(LogicalKeyboardKey.keyB);
      await tester.sendKeyUpEvent(LogicalKeyboardKey.controlLeft);
      await tester.pump(const Duration(milliseconds: 300));
      expect(find.text('Vault'), findsOneWidget);
    },
  );

  testWidgets('three sizes lay out without overflow', (tester) async {
    for (final s in const [Size(1000, 640), Size(1600, 900), Size(1280, 800)]) {
      await pumpShell(tester, s);
      expect(tester.takeException(), isNull);
    }
  });
}
