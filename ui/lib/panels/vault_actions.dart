// The Vault item verbs: Sell (quote first, then a confirm), Equip and Identify with stash gold (confirm). They act on the
// item under the grid cursor and post through the answer-listener seam ([ActionApi]); the token only ever goes into the
// request header there. Every line shown is the bot's own words (V internal/watch/vaultapi.go, ADR 0029). The player
// decides: nothing here runs on its own, and a verb that spends gold or removes a record asks once more.
// [VaultBulkBar] below holds the per-tab orders (Tidy, Identify all, Sell all): gated by `act` of GET /api/vault, same rules as
// the web page (V internal/watch/web/vault-logic.js identifyAllPlan, sellAllPlan, tidyPlan).
import 'package:flutter/widgets.dart';

import '../live/action_api.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';
import 'vault.dart';

/// The bot's words for a vault reply: the sale or gold order line, else the first failure, else the common line.
String vaultWords(String label, ActionReply r) {
  final b = r.body;
  final sale = b['sale'];
  if (sale is Map && '${sale['line'] ?? ''}'.isNotEmpty) {
    return '$label: ${sale['line']}';
  }
  final order = b['order'];
  if (order is Map && '${order['line'] ?? ''}'.isNotEmpty) {
    return '$label: ${order['line']}';
  }
  final failed = b['failed'];
  if (failed is List && failed.isNotEmpty && failed.first is Map) {
    final e = '${(failed.first as Map)['error'] ?? ''}';
    if (e.isNotEmpty) return '$label: $e';
  }
  final worn = b['equipped'];
  if (r.ok && worn is List && worn.isNotEmpty && worn.first is Map) {
    final m = worn.first as Map;
    final off = (m['removed'] as List?)?.length ?? 0;
    return '$label: worn in ${m['slot']}'
        '${off > 0 ? ', $off piece${off == 1 ? '' : 's'} back in the vault' : ''}';
  }
  return r.line(label);
}

/// The pieces the player marked for "Wear set" (id to name); lives with the panel so it survives the cursor moving.
class WearSet extends ChangeNotifier {
  final Map<String, String> items = {};
  bool has(String id) => items.containsKey(id);
  void toggle(VaultItem it) {
    if (items.remove(it.id) == null) items[it.id] = it.name;
    notifyListeners();
  }

  void clear() {
    items.clear();
    notifyListeners();
  }
}

/// Words for a Wear set reply: what was worn and, per refused piece, the bot's own reason.
String wearWords(ActionReply r) {
  final b = r.body;
  final done = (b['done'] as List?)?.length ?? 0;
  final failed = [
    for (final f in (b['failed'] as List?) ?? const [])
      if (f is Map) '${f['error'] ?? f['code'] ?? ''}',
  ].where((e) => e.isNotEmpty).toList();
  if (done == 0 && failed.isEmpty) return r.line('Wear set');
  return 'Wear set: $done piece${done == 1 ? '' : 's'} ordered'
      '${failed.isEmpty ? '' : '. Left in the vault: ${failed.join('; ')}'}';
}

enum _Armed { none, sell, identify, discard, wearSet }

class VaultActionBar extends StatefulWidget {
  const VaultActionBar({
    super.key,
    required this.api,
    required this.item,
    this.onChanged,
    this.wear,
  });
  final ActionApi api;

  /// The marked Wear set; null leaves the set verbs out.
  final WearSet? wear;

  /// The item under the cursor; null disables the verbs.
  final VaultItem? item;

  /// Called after a verb the bot accepted (the panel re-reads the vault).
  final VoidCallback? onChanged;

  @override
  State<VaultActionBar> createState() => _VaultActionBarState();
}

class _VaultActionBarState extends State<VaultActionBar> {
  _Armed _armed = _Armed.none;
  bool _busy = false;
  bool _needAck = false;
  String _words = '';
  String _ask = '';
  static int _seq = 0;

  Future<void> _run(Future<void> Function() f, String label) async {
    setState(() => _busy = true);
    try {
      await f();
    } catch (e) {
      if (mounted) setState(() => _words = '$label: the bot did not answer');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  Future<void> _quote(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/sellquote', {
      'ids': [it.id],
    });
    if (!mounted) return;
    final b = r.body;
    final why = '${b['why'] ?? ''}';
    final count = (b['count'] as num?)?.toInt() ?? 0;
    if (!r.ok || why.isNotEmpty || count == 0) {
      final reasons = b['reasons'];
      final rs = reasons is List && reasons.isNotEmpty && reasons.first is Map
          ? '${(reasons.first as Map)['why'] ?? ''}'
          : '';
      final why2 = why.isNotEmpty ? why : rs;
      setState(
        () => _words = why2.isNotEmpty
            ? 'Sell: $why2'
            : (r.ok ? 'Sell: nothing to sell' : r.line('Sell')),
      );
      return;
    }
    setState(() {
      _armed = _Armed.sell;
      _needAck = b['needConfirm'] as bool? ?? false;
      _ask =
          'Sell ${widget.item?.name ?? 'this item'} for ${b['total']} gold? Stash after: ${b['stashAfter']}.';
      _words = '';
    });
  }, 'Sell');

  Future<void> _sell(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/sell', {
      'ids': [it.id],
      'confirm': true,
      'ack': _needAck,
      'orderId': 'ui-${DateTime.now().millisecondsSinceEpoch}-${_seq++}',
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Sell', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Sell');

  Future<void> _equip(VaultItem it, {String slot = 'auto'}) => _run(() async {
    final r = await widget.api.send('/api/vault/equip', {
      'ids': [it.id],
      'slot': slot,
    });
    if (!mounted) return;
    setState(() => _words = vaultWords('Equip', r));
    if (r.ok) widget.onChanged?.call();
  }, 'Equip');

  Future<void> _wearSet() => _run(() async {
    final ids = widget.wear!.items.keys.toList();
    final r = await widget.api.send('/api/vault/equip', {'ids': ids});
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = wearWords(r);
    });
    if (r.ok) {
      widget.wear!.clear();
      widget.onChanged?.call();
    }
  }, 'Wear set');

  Future<void> _pin(VaultItem it) => _run(() async {
    final label = it.pin ? 'Unpin' : 'Pin';
    final r = await widget.api.send(
      it.pin ? '/api/vault/unpin' : '/api/vault/pin',
      {
        'ids': [it.id],
      },
    );
    if (!mounted) return;
    setState(() => _words = vaultWords(label, r));
    if (r.ok) widget.onChanged?.call();
  }, it.pin ? 'Unpin' : 'Pin');

  Future<void> _discard(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/discard', {
      'ids': [it.id],
      'confirm': true,
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Discard', r);
    });
    if (r.ok) {
      widget.wear?.items.remove(it.id);
      widget.onChanged?.call();
    }
  }, 'Discard');

  Future<void> _identify(VaultItem it) => _run(() async {
    final r = await widget.api.send('/api/vault/revealgold', {
      'ids': [it.id],
      'confirm': true,
    });
    if (!mounted) return;
    setState(() {
      _armed = _Armed.none;
      _words = vaultWords('Identify', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Identify');

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final it = widget.item;
    final can = it != null && !_busy && widget.api.hasToken;
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final armed =
        _armed != _Armed.none && (it != null || _armed == _Armed.wearSet);
    return Padding(
      padding: EdgeInsets.only(top: t.space('x2')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: t.space('x2'),
            runSpacing: t.space('x1'),
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (!armed) ...[
                PanelButton(
                  'Sell',
                  can ? () => _quote(it) : null,
                  key: const ValueKey('vault-sell'),
                  semanticLabel: 'Sell the selected vault item',
                ),
                if (it?.isRing ?? false) ...[
                  PanelButton(
                    'Equip left',
                    can ? () => _equip(it, slot: 'left') : null,
                    key: const ValueKey('vault-equip-left'),
                    semanticLabel: 'Equip the selected ring on the left hand',
                  ),
                  PanelButton(
                    'Equip right',
                    can ? () => _equip(it, slot: 'right') : null,
                    key: const ValueKey('vault-equip-right'),
                    semanticLabel: 'Equip the selected ring on the right hand',
                  ),
                ] else
                  PanelButton(
                    'Equip',
                    can ? () => _equip(it) : null,
                    key: const ValueKey('vault-equip'),
                    semanticLabel: 'Equip the selected vault item',
                  ),
                if (widget.wear != null) ...[
                  PanelButton(
                    it != null && widget.wear!.has(it.id)
                        ? 'Remove from set'
                        : 'Add to set',
                    it == null ? null : () => widget.wear!.toggle(it),
                    key: const ValueKey('vault-set-toggle'),
                    semanticLabel:
                        'Add or remove the selected item in the set to wear',
                  ),
                  PanelButton(
                    'Wear set (${widget.wear!.items.length})',
                    widget.api.hasToken &&
                            !_busy &&
                            widget.wear!.items.length > 1
                        ? () => setState(() {
                            _armed = _Armed.wearSet;
                            _words = '';
                          })
                        : null,
                    key: const ValueKey('vault-wear-set'),
                    semanticLabel: 'Wear all the items in the set',
                  ),
                ],
                PanelButton(
                  it?.pin ?? false ? 'Unpin' : 'Pin',
                  can ? () => _pin(it) : null,
                  key: const ValueKey('vault-pin'),
                  semanticLabel: 'Pin or unpin the selected vault item',
                ),
                PanelButton(
                  'Discard',
                  can
                      ? () => setState(() {
                          _armed = _Armed.discard;
                          _words = '';
                        })
                      : null,
                  key: const ValueKey('vault-discard'),
                  semanticLabel: 'Discard the selected vault item',
                ),
                PanelButton(
                  'Identify (gold)',
                  can && !it.identified ? () => _armIdentify(it) : null,
                  key: const ValueKey('vault-identify'),
                  semanticLabel:
                      'Identify the selected vault item with stash gold',
                ),
              ] else ...[
                Text(
                  switch (_armed) {
                    _Armed.sell => _ask,
                    _Armed.discard =>
                      'Discard ${it?.name} from the vault? The bot archives the record first, but the item is gone from your list.',
                    _Armed.wearSet =>
                      'Wear ${widget.wear!.items.length} pieces (${widget.wear!.items.values.join(', ')})? The bot swaps them in and says what went back to the vault.',
                    _ =>
                      'Identify ${it?.name} with stash gold? The bot says the price.',
                  },
                  key: const ValueKey('vault-ask'),
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
                PanelButton(
                  switch (_armed) {
                    _Armed.sell => 'Confirm sell',
                    _Armed.discard => 'Confirm discard',
                    _Armed.wearSet => 'Confirm wear set',
                    _ => 'Confirm identify',
                  },
                  _busy
                      ? null
                      : switch (_armed) {
                          _Armed.sell => () => _sell(it!),
                          _Armed.discard => () => _discard(it!),
                          _Armed.wearSet => _wearSet,
                          _ => () => _identify(it!),
                        },
                  key: const ValueKey('vault-confirm'),
                  danger: true,
                ),
                PanelButton(
                  'Cancel',
                  _busy ? null : () => setState(() => _armed = _Armed.none),
                  key: const ValueKey('vault-cancel'),
                ),
              ],
              if (!widget.api.hasToken)
                Text('No access token: the verbs are off.', style: dim)
              else if (it == null)
                Text(
                  'Click an item, or pick one with the arrow keys.',
                  style: dim,
                ),
            ],
          ),
          // One line is always reserved, so a result or an error does not push the grid down.
          SizedBox(
            height: t.type('small') * 1.5 + t.space('x1'),
            child: _words.isEmpty
                ? null
                : Semantics(
                    liveRegion: true,
                    child: Padding(
                      padding: EdgeInsets.only(top: t.space('x1')),
                      child: Text(
                        _words,
                        key: const ValueKey('vault-words'),
                        maxLines: 1,
                        overflow: TextOverflow.ellipsis,
                        style: dim,
                      ),
                    ),
                  ),
          ),
        ],
      ),
    );
  }

  void _armIdentify(VaultItem it) => setState(() {
    _armed = _Armed.identify;
    _words = '';
  });
}

/// `act` of GET /api/vault: what the bulk orders may do now, as the bot says it (all fields optional; a missing block turns the
/// button off, never on).
class VaultAct {
  const VaultAct({
    this.sellEnabled = false,
    this.sellWhy = '',
    this.sellInstant = false,
    this.sellN = 0,
    this.sellTabs = const {},
    this.goldOn = false,
    this.goldWhy = '',
    this.viaGold = false,
    this.revealOrderRunning = false,
    this.scrollGold = 0,
    this.stash = 0,
    this.unrevealed = 0,
    this.unrevealedTabs = const {},
  });

  factory VaultAct.fromJson(Object? j) {
    final m = j is Map ? j : const {};
    final sell = m['sell'] is Map ? m['sell'] as Map : const {};
    final all = sell['all'] is Map ? sell['all'] as Map : const {};
    final rev = m['reveal'] is Map ? m['reveal'] as Map : const {};
    final g = rev['gold'] is Map ? rev['gold'] as Map : const {};
    final o = g['order'] is Map ? g['order'] as Map : const {};
    // No `methods` means all three (older bots); gold must be in it and free must not (Cain pays for nothing).
    final methods = rev['methods'] is List
        ? {for (final e in rev['methods'] as List) '$e'}
        : {'free', 'ether', 'gold'};
    Map<String, int> counts(Object? x) => {
      if (x is Map)
        for (final e in x.entries) '${e.key}': (e.value as num?)?.toInt() ?? 0,
    };
    return VaultAct(
      sellEnabled: sell['enabled'] as bool? ?? false,
      sellWhy: '${sell['why'] ?? ''}',
      sellInstant: sell['instant'] as bool? ?? false,
      sellN: (all['n'] as num?)?.toInt() ?? 0,
      sellTabs: counts(all['tabs']),
      goldOn: g['on'] as bool? ?? false,
      goldWhy: '${g['why'] ?? ''}',
      viaGold: methods.contains('gold') && !methods.contains('free'),
      revealOrderRunning: o['state'] == 'queued' || o['state'] == 'paid',
      scrollGold: (g['scrollGold'] as num?)?.toInt() ?? 0,
      stash: (g['stash'] as num?)?.toInt() ?? 0,
      unrevealed: (g['unrevealed'] as num?)?.toInt() ?? 0,
      unrevealedTabs: counts(g['unrevealedTabs']),
    );
  }

  static const none = VaultAct();
  final bool sellEnabled, sellInstant, goldOn, viaGold, revealOrderRunning;
  final String sellWhy, goldWhy;
  final int sellN, scrollGold, stash, unrevealed;
  final Map<String, int> sellTabs, unrevealedTabs;
}

enum _Bulk { none, tidy, sell, identify }

/// Tidy, Identify all and Sell all for the open tab (the whole vault when the bot sends no tabs). Each asks once more before it
/// acts; the counts, prices and refusals are the bot's.
class VaultBulkBar extends StatefulWidget {
  const VaultBulkBar({
    super.key,
    required this.api,
    required this.act,
    this.tab,
    this.onChanged,
  });
  final ActionApi api;
  final VaultAct act;

  /// The open tab; null with tabs off (whole-vault scope, no Tidy).
  final VaultTab? tab;
  final VoidCallback? onChanged;

  @override
  State<VaultBulkBar> createState() => _VaultBulkBarState();
}

class _VaultBulkBarState extends State<VaultBulkBar> {
  _Bulk _armed = _Bulk.none;
  bool _busy = false;
  String _words = '', _ask = '';
  Object? _ver;
  int _maxGold = 0;
  static int _seq = 0;

  Map<String, dynamic> get _scope => widget.tab == null
      ? {'scope': 'all'}
      : {'scope': 'tab', 'tab': widget.tab!.id};

  // The scope words differ per order: the whole-vault word is all_sellable or all_unrevealed.
  Map<String, dynamic> _scopeFor(String all) =>
      widget.tab == null ? {'scope': all} : _scope;

  int get _sellN => widget.tab == null
      ? widget.act.sellN
      : widget.act.sellTabs[widget.tab!.id] ?? 0;
  int get _idN => widget.tab == null
      ? widget.act.unrevealed
      : widget.act.unrevealedTabs[widget.tab!.id] ?? 0;
  int get _idK => widget.act.scrollGold > 0
      ? (_idN < widget.act.stash ~/ widget.act.scrollGold
            ? _idN
            : widget.act.stash ~/ widget.act.scrollGold)
      : 0;

  /// Why Identify all cannot go, '' when it can (same order of causes as the web).
  String get _idOff {
    final a = widget.act;
    if (!a.goldOn) {
      return a.goldWhy.isNotEmpty
          ? a.goldWhy
          : 'Identify all is not available right now.';
    }
    if (!a.viaGold) {
      return 'Identify from the Reveal bar: this vault reveals with scrolls, not gold.';
    }
    if (a.revealOrderRunning) return 'A gold identify is still running';
    if (a.goldWhy.isNotEmpty) return a.goldWhy;
    if (_idN <= 0) return 'Nothing here is waiting to be identified.';
    if (_idK < 1) {
      return 'Not enough stash gold: one identify costs ${a.scrollGold}, the stash holds ${a.stash}.';
    }
    return '';
  }

  String get _sellOff => widget.act.sellEnabled
      ? ''
      : (widget.act.sellWhy.isNotEmpty
            ? widget.act.sellWhy
            : 'Sell all is not available right now.');

  Future<void> _run(Future<void> Function() f, String label) async {
    setState(() => _busy = true);
    try {
      await f();
    } catch (e) {
      if (mounted) setState(() => _words = '$label: the bot did not answer');
    } finally {
      if (mounted) setState(() => _busy = false);
    }
  }

  void _arm(_Bulk b, String ask) => setState(() {
    _armed = b;
    _ask = ask;
    _words = '';
  });

  void _cancel() => setState(() {
    _armed = _Bulk.none;
    _words = '';
  });

  Future<void> _tidy() => _run(() async {
    final r = await widget.api.send('/api/vault/tidy', {});
    if (!mounted) return;
    final n = (r.body['n'] as num?)?.toInt() ?? 0;
    if (!r.ok) {
      setState(() => _words = r.line('Tidy'));
    } else if (n == 0) {
      setState(() => _words = 'Everything is already in place.');
    } else {
      _ver = r.body['ver'];
      _arm(
        _Bulk.tidy,
        'Move $n items to the tab they belong in and sort each tab? Nothing is sold or discarded.',
      );
    }
  }, 'Tidy');

  Future<void> _tidyGo() => _run(() async {
    final r = await widget.api.send('/api/vault/tidy', {
      'ver': _ver,
      'confirm': true,
    });
    if (!mounted) return;
    final n = (r.body['n'] as num?)?.toInt() ?? 0;
    final left = (r.body['left'] as List?)?.length ?? 0;
    setState(() {
      _armed = _Bulk.none;
      _words = r.code == 'stale'
          ? 'The vault changed while you looked: press Tidy again.'
          : !r.ok
          ? r.line('Tidy')
          : left > 0
          ? 'Tidied $n items; $left stay where they are.'
          : 'Tidied $n items.';
    });
    if (r.ok || r.code == 'stale') widget.onChanged?.call();
  }, 'Tidy');

  Future<void> _sellArm() => _run(() async {
    if (!widget.act.sellInstant) {
      _arm(
        _Bulk.sell,
        'Queue $_sellN items to be sold at your next town visit?',
      );
      return;
    }
    final r = await widget.api.send(
      '/api/vault/sellquote',
      _scopeFor('all_sellable'),
    );
    if (!mounted) return;
    final b = r.body;
    final count = (b['count'] as num?)?.toInt() ?? 0;
    final why = '${b['why'] ?? ''}';
    if (!r.ok || why.isNotEmpty || count == 0) {
      setState(
        () => _words = why.isNotEmpty
            ? 'Sell all: $why'
            : (r.ok ? 'Sell all: nothing can be sold now' : r.line('Sell all')),
      );
      return;
    }
    _arm(
      _Bulk.sell,
      'Sell $count items for ${b['total']} gold? Stash ${b['stash']} to ${b['stashAfter']}.',
    );
  }, 'Sell all');

  Future<void> _sellGo() => _run(() async {
    final r = await widget.api.send('/api/vault/sell', {
      ..._scopeFor('all_sellable'),
      'confirm': true,
      'orderId': 'ui-${DateTime.now().millisecondsSinceEpoch}-${_seq++}',
    });
    if (!mounted) return;
    setState(() {
      _armed = _Bulk.none;
      _words = vaultWords('Sell all', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Sell all');

  void _idArm() {
    final a = widget.act;
    final k = _idK, cost = k * a.scrollGold;
    _maxGold = cost;
    _arm(
      _Bulk.identify,
      k < _idN
          ? 'Identify $k of $_idN for $cost gold (stash ${a.stash}): the rest later.'
          : 'Identify $_idN items for $cost gold? Stash ${a.stash}, left after: ${a.stash - cost}.',
    );
  }

  Future<void> _idGo() => _run(() async {
    final r = await widget.api.send('/api/vault/revealgold', {
      ..._scopeFor('all_unrevealed'),
      'maxGold': _maxGold,
      'confirm': true,
    });
    if (!mounted) return;
    setState(() {
      _armed = _Bulk.none;
      _words = vaultWords('Identify all', r);
    });
    if (r.ok) widget.onChanged?.call();
  }, 'Identify all');

  @override
  Widget build(BuildContext context) {
    final t = TokenScope.of(context);
    final dim = TextStyle(color: t.color('textDim'), fontSize: t.type('small'));
    final live = widget.api.hasToken && !_busy;
    final name = widget.tab?.title(0) ?? '';
    final inTab = widget.tab == null || name.isEmpty ? '' : ' in $name';
    final idOff = _idOff, sellOff = _sellOff;
    final showSell = _sellN > 0;
    final whys = [
      if (idOff.isNotEmpty) idOff,
      if (showSell && sellOff.isNotEmpty) sellOff,
    ];
    return Padding(
      padding: EdgeInsets.only(top: t.space('x1')),
      child: Column(
        crossAxisAlignment: CrossAxisAlignment.start,
        children: [
          Wrap(
            spacing: t.space('x2'),
            runSpacing: t.space('x1'),
            crossAxisAlignment: WrapCrossAlignment.center,
            children: [
              if (_armed == _Bulk.none) ...[
                if (widget.tab != null)
                  PanelButton(
                    'Tidy',
                    live ? _tidy : null,
                    key: const ValueKey('vault-tidy'),
                    semanticLabel: 'Tidy: move every item to the tab it belongs in and sort each tab',
                  ),
                PanelButton(
                  'Identify all$inTab ($_idN)',
                  live && idOff.isEmpty ? _idArm : null,
                  key: const ValueKey('vault-identify-all'),
                  semanticLabel: 'Identify every unidentified item here',
                ),
                if (showSell)
                  PanelButton(
                    'Sell all$inTab ($_sellN)',
                    live && sellOff.isEmpty ? _sellArm : null,
                    key: const ValueKey('vault-sell-all'),
                    semanticLabel:
                        'Sell everything here that is not pinned or kept',
                  ),
              ] else ...[
                Text(
                  _ask,
                  key: const ValueKey('vault-bulk-ask'),
                  style: TextStyle(
                    color: t.color('warn'),
                    fontSize: t.type('small'),
                  ),
                ),
                PanelButton(
                  switch (_armed) {
                    _Bulk.tidy => 'Confirm tidy',
                    _Bulk.sell => 'Confirm sell all',
                    _ => 'Confirm identify all',
                  },
                  _busy
                      ? null
                      : switch (_armed) {
                          _Bulk.tidy => _tidyGo,
                          _Bulk.sell => _sellGo,
                          _ => _idGo,
                        },
                  key: const ValueKey('vault-bulk-confirm'),
                  danger: _armed != _Bulk.tidy,
                ),
                PanelButton(
                  'Cancel',
                  _busy ? null : _cancel,
                  key: const ValueKey('vault-bulk-cancel'),
                ),
              ],
            ],
          ),
          if (_armed == _Bulk.none && whys.isNotEmpty)
            Padding(
              padding: EdgeInsets.only(top: t.space('x1')),
              child: Text(
                whys.join(' '),
                key: const ValueKey('vault-bulk-why'),
                style: dim,
              ),
            ),
          if (_words.isNotEmpty)
            Semantics(
              liveRegion: true,
              child: Padding(
                padding: EdgeInsets.only(top: t.space('x1')),
                child: Text(
                  _words,
                  key: const ValueKey('vault-bulk-words'),
                  style: dim,
                ),
              ),
            ),
        ],
      ),
    );
  }
}
