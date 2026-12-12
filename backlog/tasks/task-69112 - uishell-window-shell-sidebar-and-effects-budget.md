---
id: TASK-69112
title: 'uishell: window shell, sidebar and effects budget'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:21:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69108
priority: medium
ordinal: 68707000
card: "uishell"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/uishell
lane: next
verified: U
owns:
  - "ui/lib/app.dart"
  - "ui/lib/panels/shell.dart"
  - "ui/lib/effects/budget.dart"
  - "ui/macos/"
  - "ui/test/effects_budget_test.dart"
  - "ui/test/shell_test.dart"
  - "ui/test/shell_golden_test.dart"
  - "ui/test/hero_panel_golden_test.dart"
  - "ui/test/goldens/macos/shell_expanded_1280.png"
  - "ui/test/goldens/macos/shell_collapsed_1280.png"
  - "ui/test/goldens/macos/shell_narrow_1000.png"
  - "ui/test/goldens/macos/shell_wide_1600.png"
  - "ui/test/goldens/macos/shell_focus_ring.png"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 5 of 10. Mac work only through tools/labmac.sh on the lab Mac mini (load about 1.0 on 2026-12-11); GUI isolation: never on the owner's desktop, the worker host or the owner's Neo; capture only your own window. Plan: docs/research/flutter-app-week-one-plan-2026-12-11.md.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 sidebar Live, Vault, Quests; resize to 1000x640, 1600x900 and 1280x800 reflows; closing the window exits 0 and only didle-ui
- [ ] #2 effects budget: tickers and shaders stop on unfocus or minimise (test: no frame scheduled), glow capped at 30 fps and stops after input idles, delay is a knob, reduce-motion flag honoured
- [ ] #3 measured on the lab Mac, release build, 60 s settle: idle and unfocused CPU at most 10 percent and RSS at most 250 MB (owner gates 2026-12-11); the active-use numbers are recorded as information
- [ ] #4 every CustomPainter widget wrapped in Semantics in the same PR
<!-- AC:END -->
