import 'dart:io';

import 'package:flutter/widgets.dart';

import 'effects/budget.dart';
import 'panels/hero_panel.dart';
import 'panels/shell.dart';
import 'state/live_model.dart';
import 'theme/tokens.dart';

/// Dark-first: the token palette is dark; a light theme is a second tokens file, not code.
class DidleApp extends StatefulWidget {
  const DidleApp({
    super.key,
    required this.tokens,
    required this.model,
    this.budget,
    this.collapsed,
  });
  final Tokens tokens;
  final LiveModel model;

  /// Tests inject a budget with a fake clock; null builds one from the environment knobs.
  final EffectsBudget? budget;
  final bool? collapsed;

  @override
  State<DidleApp> createState() => _DidleAppState();
}

class _DidleAppState extends State<DidleApp> {
  late final EffectsBudget _budget =
      widget.budget ??
      EffectsBudget(policy: EffectsPolicy.fromEnv(Platform.environment));

  @override
  void dispose() {
    if (widget.budget == null) _budget.dispose();
    super.dispose();
  }

  @override
  Widget build(BuildContext context) {
    final t = widget.tokens;
    return TokenScope(
      tokens: t,
      child: WidgetsApp(
        color: t.color('bg'),
        title: 'd.idle',
        debugShowCheckedModeBanner: false,
        pageRouteBuilder: <T>(settings, builder) => PageRouteBuilder<T>(
          settings: settings,
          pageBuilder: (c, _, _) => builder(c),
        ),
        builder: (c, _) => EffectsScope(
          budget: _budget,
          child: Shell(
            forceCollapsed: widget.collapsed,
            content: (c, section) => switch (section) {
              'live' => HeroPanel(model: widget.model),
              _ => SectionStub(
                title: sections.firstWhere((s) => s.id == section).label,
              ),
            },
          ),
        ),
      ),
    );
  }
}
