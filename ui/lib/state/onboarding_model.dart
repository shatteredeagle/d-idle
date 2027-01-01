// The first-run welcome card state (card firstrunnative, TASK-76012). GET /api/onboarding (viewer) reads
// {schema, hero, showWelcome, ...}; POST /api/onboarding {"action":"dismiss_welcome"} (answer listener) keeps the dismissal
// on the bot, keyed by hero (V: internal/watch/onboarding.go View and Apply). A 404, a 503 or a reply without a bool
// showWelcome hides the card. API gap: no shape golden covers /api/onboarding yet (api lane); tests use test/fixtures/onboarding/.
import 'package:flutter/foundation.dart';

import '../data/errors.dart';
import '../live/action_api.dart';

class OnboardingModel extends ChangeNotifier {
  OnboardingModel(this.read, this.actions);
  final Future<Map<String, dynamic>> Function() read;
  final ActionApi actions;

  bool showWelcome = false;
  String note = '';
  bool _disposed = false;

  bool get visible => showWelcome;

  /// Read once: the state only changes through this card (the web screen's "show again" is not in the app).
  Future<void> run() async {
    try {
      showWelcome = (await read())['showWelcome'] == true;
    } on ApiError {
      showWelcome = false;
    } catch (_) {}
    if (!_disposed) notifyListeners();
  }

  /// Hides the card at once; the bot keeps it hidden. Never throws.
  Future<void> dismiss() async {
    showWelcome = false;
    note = '';
    notifyListeners();
    if (!actions.hasToken) return;
    try {
      final r = await actions.send('/api/onboarding', {
        'action': 'dismiss_welcome',
      });
      if (!r.ok) {
        showWelcome = true;
        note = r.line('Hide');
      }
    } catch (_) {
      showWelcome = true;
      note = 'Hide: failed, the bot did not answer';
    }
    if (!_disposed) notifyListeners();
  }

  @override
  void dispose() {
    _disposed = true;
    super.dispose();
  }
}
