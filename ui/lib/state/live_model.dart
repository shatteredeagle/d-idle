// The live state of the hero status panel: connect, check the contract, load, re-load on every SSE change.
import 'dart:async';

import 'package:flutter/foundation.dart';

import '../data/client.dart';
import '../data/models.dart';

enum LinkState { connecting, ok, offline, contractMismatch }

class LiveModel extends ChangeNotifier {
  LiveModel(
    this.api, {
    this.retry = const Duration(seconds: 2),
    this.fallbackPoll = const Duration(seconds: 30),
  });
  final ApiClient api;
  final Duration retry, fallbackPoll;

  LinkState link = LinkState.connecting;
  String error = '';
  HeroStatus? hero;
  Glance? glance;
  Uptime? uptime;
  bool _stop = false;
  Timer? _debounce;

  /// Runs until [dispose]. Never throws.
  Future<void> run() async {
    while (!_stop) {
      try {
        checkContract(await api.config());
        await _load();
        _set(LinkState.ok, '');
        // The server only pings; each change re-fetches. A stalled stream is covered by the fallback poll.
        await for (final _ in api.changes().timeout(
          fallbackPoll,
          onTimeout: (s) => s.close(),
        )) {
          _debounce?.cancel();
          _debounce = Timer(
            const Duration(milliseconds: 150),
            () => _load().catchError((_) {}),
          );
        }
      } on ContractMismatch catch (e) {
        _set(LinkState.contractMismatch, e.toString());
      } catch (e) {
        _set(LinkState.offline, e.toString());
      }
      if (!_stop) await Future<void>.delayed(retry);
    }
  }

  @visibleForTesting
  void seed(HeroStatus h, Glance g, Uptime u) {
    hero = h;
    glance = g;
    uptime = u;
    link = LinkState.ok;
    notifyListeners();
  }

  Future<void> _load() async {
    final r = await Future.wait([api.hero(), api.glance(), api.uptime()]);
    hero = r[0] as HeroStatus;
    glance = r[1] as Glance;
    uptime = r[2] as Uptime;
    notifyListeners();
  }

  void _set(LinkState s, String err) {
    if (link == s && error == err) return;
    link = s;
    error = err;
    notifyListeners();
  }

  @override
  void dispose() {
    _stop = true;
    _debounce?.cancel();
    api.close();
    super.dispose();
  }
}
