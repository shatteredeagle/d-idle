// The play-time cap card (card uiplaycap): how long the hero has run since the player last acted, how long is left, and,
// once parked, since when, why and what resumes it, with a Resume button. Draws nothing when the cap is off.
import 'package:flutter/widgets.dart';

import '../state/playcap_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class PlayCapCard extends StatelessWidget {
  const PlayCapCard({
    super.key,
    required this.model,
    this.hint = '',
    this.parkedOnly = false,
    DateTime Function()? now,
  }) : _now = now; // ignore: prefer_initializing_formals
  final PlayCapModel model;

  /// What resumes the hero: the Sub of the glance row `playcap:parked`; a generic line when the bot sent none.
  final String hint;

  /// Draw only the parked state (the Away card; the Live page shows every phase).
  final bool parkedOnly;
  final DateTime Function()? _now;

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      final v = model.view;
      if (v == null || !v.enabled || (parkedOnly && !v.parked)) {
        return const SizedBox.shrink();
      }
      final t = TokenScope.of(c);
      final cap = PlayCapView.span(v.minutes * 60);
      final (title, lines, tone) = switch (v.phase) {
        PlayCapPhase.parked => (
          'Parked: waiting for you',
          <String>[
            'The $cap play-time cap was reached, so the hero stopped in town${_since(v)}.',
            hint.isEmpty ? 'Resume starts a new cap period.' : hint,
          ],
          'warn',
        ),
        PlayCapPhase.soon => (
          'Check-in due soon',
          <String>[
            _runLine(v, cap),
            'Any tap on the dashboard restarts the clock.',
          ],
          'warn',
        ),
        PlayCapPhase.running => (
          'Play-time cap',
          <String>[_runLine(v, cap)],
          'textDim',
        ),
      };
      return Padding(
        padding: EdgeInsets.only(top: t.space('x2')),
        child: Semantics(
          container: true,
          liveRegion: v.phase == PlayCapPhase.parked,
          label: '$title. ${lines.join(' ')}',
          child: ExcludeSemantics(
            child: Container(
              padding: EdgeInsets.all(t.space('x3')),
              decoration: BoxDecoration(
                color: t.color('inset'),
                borderRadius: BorderRadius.circular(t.radius('md')),
                border: Border.all(
                  color: t.color(tone == 'warn' ? 'warn' : 'line'),
                ),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: TextStyle(
                      color: t.color(tone == 'warn' ? 'warn' : 'text'),
                      fontSize: t.type('body'),
                    ),
                  ),
                  for (final l in lines)
                    Padding(
                      padding: EdgeInsets.only(top: t.space('x1')),
                      child: Text(
                        l,
                        style: TextStyle(
                          color: t.color('textDim'),
                          fontSize: t.type('small'),
                        ),
                      ),
                    ),
                  if (v.parked)
                    Padding(
                      padding: EdgeInsets.only(top: t.space('x2')),
                      child: PanelButton(
                        model.busy ? 'Working...' : 'Resume',
                        model.busy ? null : model.resume,
                      ),
                    ),
                  if (model.note.isNotEmpty)
                    Padding(
                      padding: EdgeInsets.only(top: t.space('x1')),
                      child: Text(
                        model.note,
                        style: TextStyle(
                          color: t.color('warn'),
                          fontSize: t.type('small'),
                        ),
                      ),
                    ),
                ],
              ),
            ),
          ),
        ),
      );
    },
  );

  static String _runLine(PlayCapView v, String cap) {
    final e = v.elapsedSec;
    final left = '${PlayCapView.span(v.remainingSec)} left';
    return e == null
        ? left
        : 'No player action for ${PlayCapView.span(e)} of $cap, $left.';
  }

  String _since(PlayCapView v) {
    final p = v.parkedSince;
    if (p == null) return '';
    final s = ((_now ?? DateTime.now)().difference(p).inSeconds);
    return s < 60 ? ' just now' : ', ${PlayCapView.span(s)} ago';
  }
}
