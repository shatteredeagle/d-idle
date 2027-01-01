// The unlock tree view (card unlocktreeview, TASK-76129). Fixtures in test/fixtures/unlock_tree/ are copied in shape from the
// api lane's goldens (app-automation-tree.shape, app-automation-buy.shape); the tests do not read the Go tree.
import 'dart:convert';
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/unlock_tree.dart';
import 'package:didle_ui/panels/unlocks.dart';
import 'package:didle_ui/state/unlocks_model.dart';
import 'package:didle_ui/state/scoped_loader.dart';
import 'package:didle_ui/state/unlock_tree_model.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'wire_support.dart';

Map<String, dynamic> fx(String n) =>
    jsonDecode(File('test/fixtures/unlock_tree/$n.json').readAsStringSync())
        as Map<String, dynamic>;

class Acts implements ActionApi {
  bool token = true;
  final sent = <(String, Map<String, dynamic>?)>[];
  final replies = <ActionReply>[];
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return replies.isEmpty
        ? const ActionReply(200, ok: true)
        : replies.removeAt(0);
  }
}

void main() {
  Future<UnlockTreeModel> model(Acts a, [Map<String, dynamic>? j]) async {
    final l = ScopedLoader<TreeView>(() async => TreeView(j ?? fx('tree')));
    final m = UnlockTreeModel(l, a);
    await l.reload();
    addTearDown(m.dispose);
    return m;
  }

  Future<void> pump(WidgetTester tester, UnlockTreeModel m) {
    tester.view.physicalSize = const Size(900, 900);
    tester.view.devicePixelRatio = 1;
    addTearDown(tester.view.reset);
    return tester.pumpWidget(
      TokenScope(
        tokens: testTokens(),
        child: Directionality(
          textDirection: TextDirection.ltr,
          child: UnlockTreePage(model: m),
        ),
      ),
    );
  }

  Future<void> select(WidgetTester tester, String id) async {
    await tester.tap(find.byKey(ValueKey('tree-node-$id')));
    await tester.pump();
  }

  test('parse: defensive, every optional field may be missing', () {
    final v = TreeView({
      'nodes': [
        {'id': 'x'},
        'junk',
      ],
    });
    expect(v.nodes.single.state, 'locked');
    expect(v.nodes.single.hasPos, isFalse);
    expect(v.nodes.single.buyable, isFalse);
    expect(TreeView({}).nodes, isEmpty);
  });

  test('layout: pos kept, absent pos auto-flows into a free cell', () {
    final v = TreeView(fx('tree'));
    final cells = layoutCells(v.inBranch('automation'));
    expect(cells['potions'], (0, 0));
    expect(cells['vendor'], (1, 0));
    final flow = [cells['stash']!, cells['senses']!];
    expect(flow.toSet().length, 2);
    expect(cells.values.toSet().length, cells.length);
  });

  testWidgets('tabs: automation, cap; the empty view branch has no tab', (
    tester,
  ) async {
    await pump(tester, await model(Acts()));
    expect(find.text('Automation'), findsOneWidget);
    expect(find.text('Idle cap'), findsOneWidget);
    expect(find.text('Views'), findsNothing);
    await tester.tap(find.text('Idle cap'));
    await tester.pump();
    expect(find.text('Cap 2 h'), findsOneWidget);
    expect(find.text('Auto vendor'), findsNothing);
  });

  testWidgets('owned: feat and a Turn off switch', (tester) async {
    final a = Acts();
    await pump(tester, await model(a));
    await select(tester, 'potions');
    expect(find.textContaining('Auto potions: On'), findsOneWidget);
    expect(find.textContaining('have 3 of 3'), findsOneWidget);
    expect(find.text('Buy'), findsNothing);
    await tester.tap(find.text('Turn off'));
    await tester.pump();
    expect(a.sent.single.$1, '/api/automation/switch');
    expect(a.sent.single.$2, {'id': 'potions', 'on': false});
  });

  testWidgets('off: Turn on switches it back', (tester) async {
    final a = Acts();
    await pump(tester, await model(a));
    await select(tester, 'alerts');
    expect(find.textContaining('Alerts: Off'), findsOneWidget);
    await tester.tap(find.text('Turn on'));
    await tester.pump();
    expect(a.sent.single.$2, {'id': 'alerts', 'on': true});
  });

  testWidgets(
    'available: Buy asks to confirm, then posts once with no currency',
    (tester) async {
      final a = Acts();
      await pump(tester, await model(a));
      await select(tester, 'vendor');
      expect(find.textContaining('Ready to buy'), findsWidgets);
      await tester.tap(find.text('Buy'));
      await tester.pump();
      expect(a.sent, isEmpty);
      await tester.tap(find.text('Confirm buy for 500 gold'));
      await tester.pump();
      expect(a.sent.single.$1, '/api/automation/buy');
      expect(a.sent.single.$2, {'id': 'vendor'});
    },
  );

  testWidgets('locked: shows the feat count and the bot why verbatim, no Buy', (
    tester,
  ) async {
    await pump(tester, await model(Acts()));
    await select(tester, 'stash');
    expect(find.textContaining('Auto stash: Locked'), findsOneWidget);
    expect(find.textContaining('have 1 of 3'), findsWidgets);
    expect(find.text('Not open yet: do the feat first.'), findsOneWidget);
    expect(find.textContaining('PLACEHOLDER'), findsOneWidget);
    expect(find.text('Buy'), findsNothing);
  });

  testWidgets('planned teaser: teaser and price, never buyable', (
    tester,
  ) async {
    await pump(tester, await model(Acts()));
    await select(tester, 'senses');
    expect(find.textContaining('Senses: Planned'), findsOneWidget);
    expect(find.text('Sees what you see.'), findsOneWidget);
    expect(find.textContaining('10 ether'), findsWidgets);
    expect(find.text('Buy'), findsNothing);
  });

  testWidgets('cap steps are never buyable and say the cap and the step', (
    tester,
  ) async {
    await pump(tester, await model(Acts()));
    await tester.tap(find.text('Idle cap'));
    await tester.pump();
    await select(tester, 'cap-2');
    expect(find.textContaining('Play-time cap 2 h, next step'), findsOneWidget);
    expect(find.text('Buy'), findsNothing);
    await select(tester, 'cap-1');
    expect(
      find.textContaining('Play-time cap 1 h, current step'),
      findsOneWidget,
    );
    expect(find.text('Turn off'), findsNothing);
  });

  test('two prices and no currency: needsConfirm pays nothing, then the choice re-POSTs with currency', () async {
    final a = Acts()
      ..replies.add(ActionReply.parse(200, fx('buy_needs_confirm')))
      ..replies.add(const ActionReply(200, ok: true));
    final m = await model(a);
    await m.buy('stash');
    expect(a.sent.last.$1, '/api/automation/buy');
    expect(a.sent.last.$2, {'id': 'stash'});
    expect(m.chooseFor, 'stash');
    expect(m.note, 'Two ways to pay: choose gold or ether.');
    await m.buy('stash', currency: 'ether');
    expect(a.sent.last.$1, '/api/automation/buy');
    expect(a.sent.last.$2, {'id': 'stash', 'currency': 'ether'});
    expect(m.chooseFor, '');
  });

  test('a refusal shows the bot words verbatim', () async {
    final a = Acts()..replies.add(ActionReply.parse(402, fx('buy_refused')));
    final m = await model(a);
    await m.buy('vendor');
    expect(m.note, 'Not enough gold in the stash.');
  });

  testWidgets('choose pane: gold or ether buttons from the node prices', (
    tester,
  ) async {
    final a = Acts()
      ..replies.add(ActionReply.parse(200, fx('buy_needs_confirm')));
    final j = fx('tree');
    // Make the stash row buyable so its Buy button shows.
    final n = (j['nodes'] as List).firstWhere((e) => e['id'] == 'stash') as Map;
    n['state'] = 'available';
    n['canBuy'] = true;
    n.remove('why');
    final m = await model(a, j);
    await pump(tester, m);
    await select(tester, 'stash');
    await tester.tap(find.text('Buy'));
    await tester.pump();
    await tester.pump();
    expect(find.text('Pay 900 gold'), findsOneWidget);
    expect(find.text('Pay 4 ether'), findsOneWidget);
    await tester.tap(find.text('Pay 4 ether'));
    await tester.pump();
    expect(a.sent.last.$2, {'id': 'stash', 'currency': 'ether'});
  });

  test('no token: nothing is sent', () async {
    final a = Acts()..token = false;
    final m = await model(a);
    await m.switchNode('potions', false);
    expect(a.sent, isEmpty);
    expect(m.note, contains('access token'));
  });

  testWidgets(
    'entry points: the Live chip and the Automation card open the tree',
    (tester) async {
      var n = 0;
      final un = UnlocksView({
        'automations': [
          {
            'id': 'b',
            'title': 'Auto vendor',
            'text': 't',
            'unlocked': false,
            'have': 1,
            'need': 3,
          },
        ],
      }, null);
      final l = ScopedLoader<UnlocksView>(() async => un)..seed(un);
      await tester.pumpWidget(
        TokenScope(
          tokens: testTokens(),
          child: Directionality(
            textDirection: TextDirection.ltr,
            child: Column(
              children: [
                UnlockChip(model: l, onOpenTree: () => n++),
                UnlocksPanel(model: l, onOpenTree: () => n++),
              ],
            ),
          ),
        ),
      );
      await tester.tap(find.byKey(const ValueKey('unlock-chip')));
      await tester.tap(find.text('Tree'));
      expect(n, 2);
    },
  );
}
