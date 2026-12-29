// The unlock tree (card unlocktreeview). Wire (V: docs/watch-api.md "Unlock tree", shape goldens app-automation-tree.shape and
// app-automation-buy.shape; not verified live):
//   GET  /api/automation/tree    {schema watch.automation-tree/1, branches, nodes, cap}
//   POST /api/automation/buy     {id, currency?} -> 200 {ok, bought, node} | 200 {ok:false, needsConfirm:true, why} | {code, error, why}
//   POST /api/automation/switch  {id, on}
// The client never computes a price or a position: every number comes off the wire, `pos` absent means auto-flow, and every
// optional field may be missing.
import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/session.dart';
import '../live/action_api.dart';
import 'scoped_loader.dart';

class TreePrice {
  TreePrice(Map<String, dynamic> j)
    : currency = j['currency'] as String? ?? '',
      amount = (j['amount'] as num?)?.toInt() ?? 0,
      scope = j['scope'] as String? ?? '';
  final String currency, scope;
  final int amount;

  /// "120 gold", "5 ether" (the amount is the bot's; `scope` is only worded).
  String get label => '$amount $currency';
}

class TreeNode {
  TreeNode(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      title = j['title'] as String? ?? '',
      branch = j['branch'] as String? ?? '',
      kind = j['kind'] as String? ?? '',
      state = j['state'] as String? ?? 'locked',
      text = j['text'] as String? ?? '',
      teaser = j['teaser'] as String? ?? '',
      why = j['why'] as String? ?? '',
      scope = j['scope'] as String? ?? '',
      pricesNote = j['pricesNote'] as String? ?? '',
      canBuy = j['canBuy'] == true,
      capMinutes = (j['capMinutes'] as num?)?.toInt(),
      col = _cell(j['pos'], 'col'),
      row = _cell(j['pos'], 'row'),
      prereq = [
        for (final p in j['prereq'] is List ? j['prereq'] as List : const [])
          if (p is String) p,
      ],
      prices = [
        for (final p
            in j['prices'] is List
                ? j['prices'] as List
                : [if (j['price'] != null) j['price']])
          if (p is Map<String, dynamic>) TreePrice(p),
      ],
      featText = _feat(j, 'text') as String? ?? '',
      featHave = (_feat(j, 'have') as num?)?.toInt() ?? 0,
      featNeed = (_feat(j, 'need') as num?)?.toInt() ?? 0;

  static int? _cell(Object? pos, String k) =>
      pos is Map ? (pos[k] as num?)?.toInt() : null;
  static Object? _feat(Map<String, dynamic> j, String k) =>
      j['feat'] is Map ? (j['feat'] as Map)[k] : null;

  final String id, title, branch, kind, state, text, teaser, why, scope;
  final String pricesNote, featText;
  final bool canBuy;
  final int? capMinutes, col, row;
  final int featHave, featNeed;
  final List<String> prereq;
  final List<TreePrice> prices;

  bool get hasPos => col != null && row != null;
  bool get isTeaser => kind == 'teaser' || state == 'planned';

  /// Only a buy row the bot says is buyable gets a Buy button; cap steps and teasers never do.
  bool get buyable =>
      kind == 'buy' &&
      branch != 'cap' &&
      state == 'available' &&
      canBuy &&
      prices.isNotEmpty;
  bool get switchable => state == 'owned' || state == 'off';

  /// "have of need" when the bot sent a count, else empty.
  String get progress => featNeed > 0 ? '$featHave of $featNeed' : '';
}

class TreeBranch {
  TreeBranch(Map<String, dynamic> j)
    : id = j['id'] as String? ?? '',
      title = j['title'] as String? ?? '';
  final String id, title;
}

class TreeView {
  TreeView(Map<String, dynamic> j)
    : nodes = [
        for (final n in j['nodes'] is List ? j['nodes'] as List : const [])
          if (n is Map<String, dynamic>) TreeNode(n),
      ],
      branches = [
        for (final b
            in j['branches'] is List ? j['branches'] as List : const [])
          if (b is Map<String, dynamic>) TreeBranch(b),
      ],
      capMinutes = j['cap'] is Map
          ? ((j['cap'] as Map)['minutes'] as num?)?.toInt()
          : null,
      capCurrent = j['cap'] is Map
          ? (j['cap'] as Map)['current'] as String? ?? ''
          : '',
      capNext = j['cap'] is Map
          ? (j['cap'] as Map)['nextStep'] as String? ?? ''
          : '';
  final List<TreeNode> nodes;
  final List<TreeBranch> branches;
  final int? capMinutes;
  final String capCurrent, capNext;

  List<TreeNode> inBranch(String id) => [
    for (final n in nodes)
      if (n.branch == id) n,
  ];
  TreeNode? node(String id) {
    for (final n in nodes) {
      if (n.id == id) return n;
    }
    return null;
  }
}

/// The tree reader plus the Buy and Switch verbs. Never throws; the line the player reads is [note].
class UnlockTreeModel extends ChangeNotifier {
  UnlockTreeModel(this.loader, this.actions) {
    loader.addListener(notifyListeners);
  }
  final ScopedLoader<TreeView> loader;
  final ActionApi actions;

  bool busy = false;
  String note = '';

  /// The node whose buy the bot answered `needsConfirm` (two ways to pay): the pane asks gold or ether.
  String chooseFor = '';

  TreeView? get view => loader.value;
  Future<void> run() => loader.run();

  Future<void> _post(
    String label,
    String path,
    Map<String, dynamic> body,
    void Function(ActionReply r) done,
  ) async {
    if (busy) return;
    if (!actions.hasToken) {
      note = 'Needs the access token before an action can be sent.';
      notifyListeners();
      return;
    }
    busy = true;
    note = '';
    notifyListeners();
    try {
      done(await actions.send(path, body));
    } catch (_) {
      note = '$label: failed, the bot did not answer';
    } finally {
      busy = false;
    }
    notifyListeners();
    await loader.reload();
  }

  /// POSTs a buy. [currency] null on the first try; a `needsConfirm` reply sets [chooseFor] and pays nothing.
  Future<void> buy(String id, {String? currency}) => _post(
    'Buy',
    '/api/automation/buy',
    {'id': id, 'currency': ?currency},
    (r) {
      if (r.body['needsConfirm'] == true) {
        chooseFor = id;
        note = (r.body['why'] as String?) ?? 'Choose how to pay.';
        return;
      }
      chooseFor = '';
      // The bot's refusal sentence is `why` (repeats `error`), shown verbatim.
      final why = r.body['why'] as String? ?? '';
      note = r.ok ? '' : (why.isNotEmpty ? why : r.line('Buy'));
    },
  );

  Future<void> switchNode(String id, bool on) => _post(
    'Switch',
    '/api/automation/switch',
    {'id': id, 'on': on},
    (r) => note = r.ok ? '' : r.line('Switch'),
  );

  void clearChoice() {
    chooseFor = '';
    note = '';
    notifyListeners();
  }

  @override
  void dispose() {
    loader.removeListener(notifyListeners);
    loader.dispose();
    super.dispose();
  }
}

Future<TreeView> loadTree(ApiClient api) async =>
    TreeView(await api.getJson('/api/automation/tree'));

ScopedLoader<TreeView> treeLoader(ApiClient api, Session? session) =>
    ScopedLoader(
      () => loadTree(api),
      session: session,
      topics: const {'automation', 'unlocks', 'tally', 'playcap'},
      minGap: const Duration(seconds: 5),
    );
