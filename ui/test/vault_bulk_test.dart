// Vault bulk orders (card tidynative): Tidy, Identify all and Sell all per tab, gated by `act` of GET /api/vault, each asks once
// more, the bot's words. The act block is a recorded shape (fixtures/vault_act.json; wire: docs/watch-api.md, web: vault-logic.js).
import 'dart:io';

import 'package:didle_ui/live/action_api.dart';
import 'package:didle_ui/panels/section_bits.dart';
import 'package:didle_ui/panels/vault.dart';
import 'package:didle_ui/panels/vault_actions.dart';
import 'package:didle_ui/theme/tokens.dart';
import 'package:flutter/widgets.dart';
import 'package:flutter_test/flutter_test.dart';

import 'fixtures.dart';
import 'golden_guard.dart';
import 'wire_support.dart';

class _Fake implements ActionApi {
  bool token = true;
  final sent = <(String, Map<String, dynamic>?)>[];
  final replies = <String, ActionReply>{};
  @override
  bool get hasToken => token;
  @override
  Future<ActionReply> send(String path, [Map<String, dynamic>? body]) async {
    sent.add((path, body));
    return replies[path] ?? ActionReply.parse(200, const {'ok': true});
  }
}

final _main = VaultTab({'id': 'main', 'kind': 'main', 'grid': true});
final _gems = VaultTab({'id': 'gems', 'kind': 'gems'});

VaultAct _act([void Function(Map<String, dynamic>)? tweak]) {
  final j = Map<String, dynamic>.from(fixture('vault_act'));
  tweak?.call(j);
  return VaultAct.fromJson(j);
}

Future<void> _pump(
  WidgetTester t,
  _Fake a,
  VaultAct act,
  VaultTab? tab,
  VoidCallback onChanged,
) => t.pumpWidget(
  TokenScope(
    tokens: testTokens(),
    child: Directionality(
      textDirection: TextDirection.ltr,
      child: WidgetsApp(
        color: const Color(0xFF000000),
        pageRouteBuilder: <T>(s, b) =>
            PageRouteBuilder<T>(settings: s, pageBuilder: (c, _, _) => b(c)),
        home: RepaintBoundary(
          key: const ValueKey('shot'),
          child: ColoredBox(
            color: const Color(0xFF0B0908),
            child: VaultBulkBar(
              api: a,
              act: act,
              tab: tab,
              onChanged: onChanged,
            ),
          ),
        ),
      ),
    ),
  ),
);

Future<void> _tap(WidgetTester t, String key) async {
  await t.tap(find.byKey(ValueKey(key)));
  await t.pump();
  await t.pump();
}

bool _enabled(WidgetTester t, String key) {
  final b = find.byKey(ValueKey(key));
  return b.evaluate().isNotEmpty && t.widget<PanelButton>(b).onTap != null;
}

void main() {
  testWidgets('counts and labels come from the tab, not a literal', (t) async {
    final a = _Fake();
    await _pump(t, a, _act(), _gems, () {});
    expect(find.text('Identify all in Gems (3)'), findsOneWidget);
    expect(find.text('Sell all in Gems (5)'), findsOneWidget);
    expect(find.text('Tidy'), findsOneWidget);
  });

  testWidgets('no tabs: whole-vault scope words, no Tidy', (t) async {
    final a = _Fake()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 12,
        'total': 3000,
        'stash': 450,
        'stashAfter': 3450,
      });
    await _pump(t, a, _act(), null, () {});
    expect(find.text('Tidy'), findsNothing);
    expect(find.text('Sell all (12)'), findsOneWidget);
    await _tap(t, 'vault-sell-all');
    expect(a.sent.single.$1, '/api/vault/sellquote');
    expect(a.sent.single.$2, {'scope': 'all_sellable'});
  });

  testWidgets('sell all: quote, ask, then confirm sends the tab scope', (
    t,
  ) async {
    final a = _Fake()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 7,
        'total': 2500,
        'stash': 450,
        'stashAfter': 2950,
      })
      ..replies['/api/vault/sell'] = ActionReply.parse(200, {
        'ok': true,
        'sale': {'line': 'Sold 7 for 2500 gold'},
      });
    var changed = 0;
    await _pump(t, a, _act(), _main, () => changed++);
    await _tap(t, 'vault-sell-all');
    expect(a.sent.single.$2, {'scope': 'tab', 'tab': 'main'});
    expect(find.textContaining('2500 gold'), findsOneWidget);
    expect(a.sent.length, 1, reason: 'nothing sold before the confirm');
    await _tap(t, 'vault-bulk-confirm');
    final (path, body) = a.sent.last;
    expect(path, '/api/vault/sell');
    expect(body!['scope'], 'tab');
    expect(body['tab'], 'main');
    expect(body['confirm'], true);
    expect(body['orderId'], startsWith('ui-'));
    expect(find.text('Sell all: Sold 7 for 2500 gold'), findsOneWidget);
    expect(changed, 1);
  });

  testWidgets('sell all cancel sends nothing; a refused quote shows the why', (
    t,
  ) async {
    final a = _Fake()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 7,
        'total': 10,
      });
    await _pump(t, a, _act(), _main, () {});
    await _tap(t, 'vault-sell-all');
    await _tap(t, 'vault-bulk-cancel');
    expect(a.sent.length, 1);
    expect(find.byKey(const ValueKey('vault-sell-all')), findsOneWidget);
    a.replies['/api/vault/sellquote'] = ActionReply.parse(200, {
      'count': 0,
      'why': 'the stash is full',
    });
    await _tap(t, 'vault-sell-all');
    expect(find.text('Sell all: the stash is full'), findsOneWidget);
    expect(find.byKey(const ValueKey('vault-bulk-confirm')), findsNothing);
  });

  testWidgets('sell all is off with the bot reason; hidden at zero', (t) async {
    final a = _Fake();
    await _pump(
      t,
      a,
      _act((j) {
        j['sell'] = {
          'enabled': false,
          'why': 'Sell needs the hero in town.',
          'all': {'n': 3},
        };
      }),
      null,
      () {},
    );
    expect(_enabled(t, 'vault-sell-all'), isFalse);
    expect(find.textContaining('Sell needs the hero in town.'), findsOneWidget);
    await _pump(t, a, _act(), VaultTab({'id': 'zz', 'kind': 'gems'}), () {});
    expect(find.byKey(const ValueKey('vault-sell-all')), findsNothing);
  });

  testWidgets('identify all: price, confirm, scope and maxGold', (t) async {
    final a = _Fake()
      ..replies['/api/vault/revealgold'] = ActionReply.parse(200, {
        'ok': true,
        'order': {'line': 'Identified 6 for 600 gold'},
      });
    await _pump(
      t,
      a,
      _act((j) {
        ((j['reveal'] as Map)['gold'] as Map)['stash'] = 5000;
      }),
      _main,
      () {},
    );
    await _tap(t, 'vault-identify-all');
    expect(a.sent, isEmpty, reason: 'asks first');
    expect(
      find.textContaining('Identify 6 items for 600 gold'),
      findsOneWidget,
    );
    await _tap(t, 'vault-bulk-confirm');
    final (path, body) = a.sent.single;
    expect(path, '/api/vault/revealgold');
    expect(body, {
      'scope': 'tab',
      'tab': 'main',
      'maxGold': 600,
      'confirm': true,
    });
    expect(find.textContaining('Identified 6 for 600 gold'), findsOneWidget);
  });

  testWidgets('identify all is gated: short stash, scrolls, running order', (
    t,
  ) async {
    final a = _Fake();
    // Stash 450 pays 4 of the 6: still allowed, the ask says so.
    await _pump(t, a, _act(), _main, () {});
    await _tap(t, 'vault-identify-all');
    expect(find.textContaining('Identify 4 of 6'), findsOneWidget);
    await _tap(t, 'vault-bulk-cancel');
    await _pump(
      t,
      a,
      _act((j) => ((j['reveal'] as Map)['gold'] as Map)['stash'] = 50),
      _main,
      () {},
    );
    expect(_enabled(t, 'vault-identify-all'), isFalse);
    expect(find.textContaining('Not enough stash gold'), findsOneWidget);
    await _pump(
      t,
      a,
      _act((j) => (j['reveal'] as Map)['methods'] = ['free', 'gold']),
      _main,
      () {},
    );
    expect(_enabled(t, 'vault-identify-all'), isFalse);
    expect(find.textContaining('Reveal bar'), findsOneWidget);
    await _pump(
      t,
      a,
      _act(
        (j) => ((j['reveal'] as Map)['gold'] as Map)['order'] = {
          'state': 'queued',
        },
      ),
      _main,
      () {},
    );
    expect(_enabled(t, 'vault-identify-all'), isFalse);
    expect(find.textContaining('still running'), findsOneWidget);
    await _pump(t, a, const VaultAct(), _main, () {});
    expect(_enabled(t, 'vault-identify-all'), isFalse, reason: 'no act: off');
  });

  testWidgets('tidy: plan first, then confirm with the version', (t) async {
    final a = _Fake()
      ..replies['/api/vault/tidy'] = ActionReply.parse(200, {
        'ok': true,
        'n': 5,
        'ver': 42,
      });
    var changed = 0;
    await _pump(t, a, _act(), _main, () => changed++);
    await _tap(t, 'vault-tidy');
    expect(a.sent.single.$1, '/api/vault/tidy');
    expect(a.sent.single.$2, isEmpty);
    expect(find.textContaining('Move 5 items'), findsOneWidget);
    a.replies['/api/vault/tidy'] = ActionReply.parse(200, {
      'ok': true,
      'n': 5,
      'left': [
        {'why': 'pinned'},
      ],
    });
    await _tap(t, 'vault-bulk-confirm');
    expect(a.sent.last.$2, {'ver': 42, 'confirm': true});
    expect(find.text('Tidied 5 items; 1 stay where they are.'), findsOneWidget);
    expect(changed, 1);
  });

  testWidgets('tidy: nothing to do, and a stale version', (t) async {
    final a = _Fake()
      ..replies['/api/vault/tidy'] = ActionReply.parse(200, {
        'ok': true,
        'n': 0,
      });
    await _pump(t, a, _act(), _main, () {});
    await _tap(t, 'vault-tidy');
    expect(find.text('Everything is already in place.'), findsOneWidget);
    expect(a.sent.length, 1);
    a.replies['/api/vault/tidy'] = ActionReply.parse(200, {
      'ok': true,
      'n': 2,
      'ver': 1,
    });
    await _tap(t, 'vault-tidy');
    a.replies['/api/vault/tidy'] = ActionReply.parse(409, {
      'ok': false,
      'code': 'stale',
    });
    await _tap(t, 'vault-bulk-confirm');
    expect(find.textContaining('The vault changed'), findsOneWidget);
  });

  testWidgets('no token: every order is off', (t) async {
    final a = _Fake()..token = false;
    await _pump(t, a, _act(), _main, () {});
    for (final k in ['vault-tidy', 'vault-identify-all', 'vault-sell-all']) {
      expect(_enabled(t, k), isFalse, reason: k);
    }
  });

  test('VaultAct reads the recorded act block', () {
    final act = VaultAct.fromJson(fixture('vault_act'));
    expect(act.sellN, 12);
    expect(act.sellTabs['gems'], 5);
    expect(act.unrevealedTabs['main'], 6);
    expect(act.viaGold, isTrue);
    expect(VaultAct.fromJson(null).sellEnabled, isFalse);
  });

  testWidgets('golden: the bulk bar, then armed', (t) async {
    t.view.physicalSize = const Size(640, 120);
    t.view.devicePixelRatio = 1;
    addTearDown(t.view.reset);
    final a = _Fake()
      ..replies['/api/vault/sellquote'] = ActionReply.parse(200, {
        'count': 7,
        'total': 2500,
        'stash': 450,
        'stashAfter': 2950,
      });
    await _pump(t, a, _act(), _main, () {});
    await expectLater(
      find.byKey(const ValueKey('shot')),
      osGolden('goldens/${Platform.operatingSystem}/vault_bulk_bar.png'),
    );
    await _tap(t, 'vault-sell-all');
    await expectLater(
      find.byKey(const ValueKey('shot')),
      osGolden('goldens/${Platform.operatingSystem}/vault_bulk_armed.png'),
    );
  });
}
