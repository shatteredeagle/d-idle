// Golden of the unlock tree page (goldens/<os>/unlock_tree.png), the automation tab with the vendor node selected. Ahem font.
// Regenerate: flutter test --update-goldens test/unlock_tree_golden_test.dart (Linux goldens through tools/ci/ui-goldens-regen.sh;
// the Mac golden is pending).
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/unlock_tree.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/state/unlock_tree_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'golden_guard.dart';

class _NoActions implements ActionApi {
  @override
  bool get hasToken => true;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async =>
      const ActionReply(200, ok: true);
}

void main() {
  testWidgets('automation tab', (tester) async {
    tester.view.physicalSize = const Size(760, 620);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    final j = jsonDecode(
      File('test/fixtures/unlock_tree/tree.json').readAsStringSync(),
    ) as Map<String, dynamic>;
    final l = ScopedLoader<TreeView>(() async => TreeView(j));
    await tester.runAsync(l.reload);
    final m = UnlockTreeModel(l, _NoActions());
    addTearDown(m.dispose);
    await tester.pumpWidget(
      TokenScope(
        tokens: Tokens.parse(File('assets/tokens.json').readAsStringSync()),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: UnlockTreePage(model: m),
        ),
      ),
    );
    await tester.tap(find.byKey(const ValueKey('tree-node-vendor')));
    await tester.pump(const Duration(milliseconds: 50));
    await expectLater(
      find.byType(UnlockTreePage),
      osGolden('goldens/${Platform.operatingSystem}/unlock_tree.png'),
    );
  });
}
