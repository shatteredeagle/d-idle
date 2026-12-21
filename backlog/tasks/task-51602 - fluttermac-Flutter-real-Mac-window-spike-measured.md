---
id: TASK-51602
title: 'fluttermac: Flutter real Mac window spike, measured'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T02:04:00Z'
labels:
  - docs
  - probe
  - lane-ui
milestone: m-19
dependencies: []
priority: medium
ordinal: 50301000
card: "fluttermac"
branch: agent/fluttermac
lane: next
verified: offline
controls: "free: UI toolkit spike measured on the lab Mac, no game, no bot run"
evidence: "docs/research/ui-mac-window-flutter-2026-12-10.md and docs/research/data/ui-mac-flutter"
owns:
  - "docs/research/ui-mac-window-flutter-2026-12-10.md"
  - "experiments/flutter-mac"
  - "docs/research/data/ui-mac-flutter"
exclusive: []
contracts: []
result: "measured on the lab Mac, results in docs/research/ui-mac-window-flutter-2026-12-10.md; the owner's toolkit choice (Flutter, ADR 0038) rests on this and 51604."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Flutter macOS arm64 window with Live (real API, SSE), Vault grid and quests built and run on the lab Mac
- [x] #2 Measurements, pixel diff, bundle facts and extractor refusal recorded in the doc
- [x] #3 Linux build confirmed under guirun with its library list
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).

Backlog cleanup 2026-12-20 (bclean-verify5): Verify to Done (offline). measured on the lab Mac, results in docs/research/ui-mac-window-flutter-2026-12-10.md; the owner's toolkit choice (Flutter, ADR 0038) rests on this and 51604.
