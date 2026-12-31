// Edits the fighting loadout of the Hero section (task loadoutedit; the web Loadout tab is the model, internal/watch/web/loadout.js).
// One pending change at a time: choose it -> POST /api/loadout/preview shows what it would pick beside the saved list ->
// Confirm stores it (PUT) -> Undo takes the last stored change back (POST undo). Nothing is stored before Confirm.
// No skill id or name is written here: skills, presets and words all come from the served view (build flexibility rule).
import 'package:flutter/foundation.dart';

import '../live/action_api.dart';
import '../live/loadout_api.dart';
import 'panel_models.dart';

/// What the preview said about the pending change (V loadoutpanels.go LoadoutPreviewView; every field read defensively).
class LoadoutPreviewLine {
  LoadoutPreviewLine(Map<String, dynamic> j)
    : cast = j['cast'] as String? ?? '',
      aura = j['aura'] as String? ?? '',
      approach = j['approach'] == true,
      savedCast = j['savedCast'] as String? ?? '',
      savedAura = j['savedAura'] as String? ?? '',
      same = j['same'] == true;
  final String cast, aura, savedCast, savedAura;
  final bool approach, same;

  static String _use(String cast, String aura, bool approach) {
    final c = cast.isEmpty
        ? 'the plain attack'
        : cast + (approach ? ' (after walking up)' : '');
    return aura.isEmpty ? c : '$c, with $aura on';
  }

  String get head => 'It would use ${_use(cast, aura, approach)}.';
  String get diff => same
      ? 'Same choice as the saved list.'
      : 'Your edit changes this. The saved list would use ${_use(savedCast, savedAura, false)}.';
}

class LoadoutEditor extends ChangeNotifier {
  LoadoutEditor(this.api, this.model);
  final LoadoutApi api;
  final LoadoutModel model;

  /// The pending own list (null: none, or a follow change, see [pendingFollow]).
  List<LoadoutSlot>? draft;

  /// The shipped list a pending change follows ("" none).
  String pendingFollow = '';
  LoadoutPreviewLine? preview;
  String previewError = '';
  String message = '';
  bool busy = false;
  bool _gone = false;
  int _seq = 0;
  ({String preset, Map<String, String> tweaks})? _sit;
  bool _sitTried = false;

  bool get pending => draft != null || pendingFollow.isNotEmpty;

  /// What the list shows: the pending own list while one is being edited, else the stored one.
  List<LoadoutSlot> slotsOf(LoadoutView v) => draft ?? v.slots;

  /// Skills of the tray that can still be added (usable, not in the list yet).
  List<LoadoutTray> addable(LoadoutView v) {
    final have = {for (final s in slotsOf(v)) s.skill};
    return [
      for (final t in v.tray)
        if (t.usable && !have.contains(t.skill)) t,
    ];
  }

  Map<String, dynamic> _file(LoadoutView v) {
    if (pendingFollow.isNotEmpty) {
      return {
        'schema': 'didle.loadout/1',
        'class': v.cls,
        'follow': pendingFollow,
      };
    }
    return {
      'schema': 'didle.loadout/1',
      'class': v.cls,
      'follow': '',
      'slots': [
        for (final s in draft ?? const <LoadoutSlot>[])
          {
            'skill': s.skill,
            if (s.words.isNotEmpty)
              'when': [
                for (final w in s.words)
                  (s.amounts[w] ?? 0) > 0
                      ? {'word': w, 'n': s.amounts[w]}
                      : {'word': w},
              ],
          },
      ],
    };
  }

  /// Follow a shipped list (the preset picker, "Pick for me").
  void chooseFollow(LoadoutView v, String follow) {
    if (busy || !v.editable || follow == v.follow && !pending) return;
    draft = null;
    pendingFollow = follow;
    _changed(v);
  }

  /// Start the player's own list from what the hero plays now.
  void makeMine(LoadoutView v) {
    if (busy || !v.editable) return;
    pendingFollow = '';
    draft = List.of(v.slots);
    _changed(v);
  }

  void _edit(LoadoutView v, void Function(List<LoadoutSlot>) f) {
    if (busy || !v.editable || !v.own && draft == null) return;
    pendingFollow = '';
    final d = List.of(draft ?? v.slots);
    f(d);
    draft = d;
    _changed(v);
  }

  void move(LoadoutView v, int i, int by) => _edit(v, (d) {
    final j = i + by;
    if (i < 0 || i >= d.length || j < 0 || j >= d.length) return;
    d.insert(j, d.removeAt(i));
  });

  void remove(LoadoutView v, int i) => _edit(v, (d) {
    if (i >= 0 && i < d.length) d.removeAt(i);
  });

  void add(LoadoutView v, LoadoutTray t) => _edit(v, (d) {
    d.add(LoadoutSlot({'skill': t.skill, 'label': t.label, 'state': t.state}));
  });

  void cancel() {
    _seq++;
    draft = null;
    pendingFollow = '';
    preview = null;
    previewError = '';
    notifyListeners();
  }

  void _changed(LoadoutView v) {
    message = '';
    preview = null;
    previewError = '';
    notifyListeners();
    _ask(v);
  }

  Future<void> _ask(LoadoutView v) async {
    final n = ++_seq;
    try {
      if (!_sitTried) {
        _sitTried = true;
        final r = await api.situations();
        final ps = r.ok ? r.body['presets'] : null;
        if (ps is List && ps.isNotEmpty && ps.first is Map) {
          final p = ps.first as Map;
          _sit = (
            preset: '${p['id'] ?? ''}',
            tweaks: {
              for (final e in ((p['tweaks'] as Map?) ?? const {}).entries)
                '${e.key}': '${e.value}',
            },
          );
        }
      }
      final sit = _sit;
      if (sit == null) {
        if (n == _seq && !_gone) {
          previewError = 'This bot has no preview; Confirm still saves.';
          notifyListeners();
        }
        return;
      }
      final r = await api.preview(_file(v), sit.preset, sit.tweaks);
      if (n != _seq || _gone) return;
      if (r.ok && r.body['schema'] == 'watch.loadoutpreview/1') {
        preview = LoadoutPreviewLine(r.body);
      } else {
        previewError = r.reason.isNotEmpty
            ? r.reason
            : 'The preview did not answer.';
      }
    } catch (_) {
      if (n != _seq || _gone) return;
      previewError = 'The bot did not answer the preview.';
    }
    notifyListeners();
  }

  Future<void> confirm(LoadoutView v) async {
    if (busy || !pending) return;
    await _write(() => api.put(v.rev, _file(v)), 'Saved. Undo takes it back.');
  }

  Future<void> undo(LoadoutView v) async {
    if (busy || !v.canUndo) return;
    await _write(() => api.undo(v.rev), 'Undone.');
  }

  Future<void> _write(Future<ActionReply> Function() call, String ok) async {
    busy = true;
    message = '';
    notifyListeners();
    try {
      final r = await call();
      if (_gone) return;
      final nv = r.body['view'];
      if (r.ok && nv is Map<String, dynamic>) {
        model.replace(LoadoutView(nv));
        draft = null;
        pendingFollow = '';
        preview = null;
        previewError = '';
        message = ok;
      } else if (r.code == 'invalid') {
        final ps = [
          for (final p in (r.body['problems'] as List?) ?? const [])
            if (p is Map && p['text'] != null) '${p['text']}',
        ];
        message = ps.isEmpty ? 'Some slots cannot be saved.' : ps.join(' ');
      } else if (r.code == 'conflict') {
        draft = null;
        pendingFollow = '';
        preview = null;
        message =
            'The loadout changed since you loaded it. Reloaded; try again.';
        model.load();
      } else {
        message = r.line('Loadout');
      }
    } catch (_) {
      message = 'The bot did not answer. Try again.';
    }
    busy = false;
    if (!_gone) notifyListeners();
  }

  @override
  void dispose() {
    _gone = true;
    super.dispose();
  }
}
