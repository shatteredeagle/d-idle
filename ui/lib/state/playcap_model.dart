// The play-time cap card of the Live page (card uiplaycap, TASK-75999). GET /api/playcap (viewer) reads
// {schema, enabled, minutes, remainingSec, parked, parkedSince?}; POST /api/playcap/resume {} (answer listener) restarts the
// clock and un-parks the hero. A 503 `off`, a 404 or enabled=false hides the card. The cap length is data (ADR 0041: an A/B of
// 60 min against 8-12 h), never a literal here. API gap: no shape golden covers /api/playcap yet (api lane), so the tests run
// against test/fixtures/playcap/.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/errors.dart';
import '../live/action_api.dart';

enum PlayCapPhase { running, soon, parked }

class PlayCapView {
  PlayCapView(Map<String, dynamic> j)
    : enabled = j['enabled'] as bool? ?? false,
      minutes = (j['minutes'] as num?)?.toInt() ?? 0,
      remainingSec = (j['remainingSec'] as num?)?.toInt() ?? 0,
      parked = j['parked'] as bool? ?? false,
      parkedSince = DateTime.tryParse(j['parkedSince'] as String? ?? '');
  final bool enabled, parked;
  final int minutes, remainingSec;
  final DateTime? parkedSince;

  /// The part of the cap that ran since the last player action (null when the cap length is unknown).
  int? get elapsedSec => minutes > 0
      ? (minutes * 60 - remainingSec).clamp(0, minutes * 60)
      : null;

  /// The bot's own "soon" threshold is 10 minutes (cmd/d2bot playcapwire.go playCapSoonSec; S: read from source).
  static const soonSec = 10 * 60;

  PlayCapPhase get phase => parked
      ? PlayCapPhase.parked
      : remainingSec <= soonSec
      ? PlayCapPhase.soon
      : PlayCapPhase.running;

  /// "60 min", "90 min", "10 h", "8 h 30 min".
  static String span(int sec) {
    final m = (sec / 60).round();
    if (m < 60) return '$m min';
    final h = m ~/ 60, r = m % 60;
    return r == 0 ? '$h h' : '$h h $r min';
  }
}

class PlayCapModel extends ChangeNotifier {
  PlayCapModel(
    this.read,
    this.actions, {
    this.poll = const Duration(seconds: 30),
  });
  final Future<Map<String, dynamic>> Function() read;
  final ActionApi actions;
  final Duration poll;

  PlayCapView? view;
  bool busy = false;
  String note = '';
  Timer? _timer;
  bool _disposed = false;

  /// The card shows only for a cap that is on.
  bool get visible => view?.enabled ?? false;

  void run() {
    refresh();
    if (poll > Duration.zero) _timer = Timer.periodic(poll, (_) => refresh());
  }

  Future<void> refresh() async {
    try {
      view = PlayCapView(await read());
    } on ApiError catch (e) {
      if (e.kind == ApiErrorKind.notFound || e.status == 503) view = null;
    } catch (_) {}
    if (!_disposed) notifyListeners();
  }

  /// The Resume button. Never throws; the card takes the reply when it is a cap view, then re-reads.
  Future<void> resume() async {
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
      final r = await actions.send('/api/playcap/resume', {});
      if (r.ok) {
        if (r.body['enabled'] is bool) view = PlayCapView(r.body);
      } else {
        note = r.line('Resume');
      }
    } catch (_) {
      note = 'Resume: failed, the bot did not answer';
    } finally {
      busy = false;
    }
    if (!_disposed) notifyListeners();
    await refresh();
  }

  @override
  void dispose() {
    _disposed = true;
    _timer?.cancel();
    super.dispose();
  }
}
