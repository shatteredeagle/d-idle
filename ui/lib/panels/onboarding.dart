// The first-run welcome card of the Live page (card firstrunnative, TASK-76012): states the agency contract of ADR 0036 and
// points at the first choices. Shown until dismissed; the bot remembers the dismissal per hero. Draws nothing otherwise.
import 'package:flutter/widgets.dart';

import '../state/onboarding_model.dart';
import '../theme/tokens.dart';
import 'section_bits.dart';

class OnboardingCard extends StatelessWidget {
  const OnboardingCard({super.key, required this.model});
  final OnboardingModel model;

  /// ADR 0036, the 1.0 contract sentence.
  static const stance =
      'The hero fights and survives on its own; the choices are yours until you earn the automation that makes them.';
  static const title = 'Welcome. The choices are yours.';
  static const choices = [
    'Gear: open the Vault and equip what is worth wearing. The hero never swaps gear for you.',
    'Quests: open Quests and start the next one when you want it done.',
    'Rules: the hero follows your settings for how careful to be.',
  ];

  @override
  Widget build(BuildContext context) => ListenableBuilder(
    listenable: model,
    builder: (c, _) {
      if (!model.visible) return const SizedBox.shrink();
      final t = TokenScope.of(c);
      Widget line(String s, {bool dim = true}) => Padding(
        padding: EdgeInsets.only(top: t.space('x1')),
        child: Text(
          s,
          style: TextStyle(
            color: t.color(dim ? 'textDim' : 'text'),
            fontSize: t.type('small'),
          ),
        ),
      );
      return Padding(
        padding: EdgeInsets.only(top: t.space('x2')),
        child: Semantics(
          container: true,
          label: '$title $stance ${choices.join(' ')}',
          child: ExcludeSemantics(
            child: Container(
              padding: EdgeInsets.all(t.space('x3')),
              decoration: BoxDecoration(
                color: t.color('inset'),
                borderRadius: BorderRadius.circular(t.radius('md')),
                border: Border.all(color: t.color('line')),
              ),
              child: Column(
                crossAxisAlignment: CrossAxisAlignment.start,
                children: [
                  Text(
                    title,
                    style: TextStyle(
                      color: t.color('text'),
                      fontSize: t.type('body'),
                    ),
                  ),
                  line(stance, dim: false),
                  for (final s in choices) line(s),
                  Padding(
                    padding: EdgeInsets.only(top: t.space('x2')),
                    child: PanelButton('Got it, hide this', model.dismiss),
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
}
