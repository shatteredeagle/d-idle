---
id: TASK-74381
title: 'uihero: hero data panels show what the watch API sends'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-13T18:55:00Z'
updated_date: '2026-12-15T21:25:00Z'
labels:
  - watch
  - feature
  - lane-ui
dependencies: []
priority: high
ordinal: 68740000
card: "uihero"
result: "Health, progress, hero sheet, characters, journal, alerts panels show the real watch fields (null kept apart from 0); 261 Flutter tests green on the lab Mac with a fixture server, not verified against a live bot. Goldens regenerated (live, shell, progress). Needs app.dart to pass live: sv.live to HeroSection. Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
no_milestone: "UI release candidate sprint, no milestone"
branch: agent/uihero
lane: next
verified: offline
evidence: "merged via queue #3177 (commit a365846, 2026-12-13); not verified live. Closed 2026-12-20 (backlog cleanup verify6): Flutter widget/golden tests on the lab Mac against fixture or fake data; real-bot UI checks are kept on the open UI rows (74347, 74379, 74380, 74382, 74383, 74385)"
owns:
  - "ui/lib/panels/hero_section.dart"
  - "ui/lib/panels/health_strip.dart"
  - "ui/lib/panels/progress_panel.dart"
  - "ui/lib/panels/journal.dart"
  - "ui/lib/panels/characters.dart"
  - "ui/lib/panels/alerts.dart"
  - "ui/lib/state/health_model.dart"
  - "ui/lib/state/progress_model.dart"
  - "ui/lib/state/journal_model.dart"
  - "ui/lib/state/alerts_model.dart"
  - "ui/test/hero_data_test.dart"
  - "ui/test/health_strip_test.dart"
  - "ui/test/progress_test.dart"
  - "ui/test/progress_golden_test.dart"
  - "ui/test/goldens/macos"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Panels ignored fields the watch API sends. Done when: each field below is shown, null kept distinct from 0.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Health strip shows light details, readiness reason and intake
- [x] #2 Progress panel shows level pct, eta, xp and gold per hour with null kept null
- [x] #3 Hero section shows the hero sheet (state, why, goal, explored, stats, plan)
- [x] #4 Characters, journal, alerts show lastPlayed, total and consent
- [x] #5 Flutter tests pass on the lab Mac (261)
<!-- AC:END -->
