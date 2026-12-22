---
id: TASK-1195
title: 'warpgrad: graduate nav.warpRead (always on, knob retired)'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T02:49:00Z'
updated_date: '2026-11-29T03:04:00Z'
labels:
  - bot
  - feature
  - merged-not-verified
milestone: m-9
dependencies: []
priority: medium
ordinal: 566000
card: "warpgrad"
lane: next
ship: on
evidence: "docs/probes/nav-pair-proof-2026-11-28.md: verdict and nav stuck counts equal to off in 15 area-seed pairs, Countess GREEN 3 of 3 seeds, 72 runs, writes after start 0"
owns:
  - "internal/nav/"
  - "internal/d2dworld/"
  - "internal/d2denv/"
  - "internal/env/tuning.go"
  - "internal/env/tuning_nav.go"
  - "data/darklaunch/nav.warpRead.json"
  - "data/stepgrounds/steps.json"
  - "tools/provingground/"
  - "docs/probes/warptrigger-2026-11-22.md"
  - "docs/knobs.md"
exclusive: []
contracts: []
result: "nav.warpRead graduated (always on, knob retired, ledger default-on) on synthetic proof (ADR 0031): 15 area-seed pairs equal to off, Countess GREEN 3 of 3, 72 runs, writes after start 0; Paladin only, no caster arm. nav.barracks-return RED is pre-existing and also RED with the knob off (TASK-1102). Not verified live. nav.fullGrid untouched (stays dark)."
verified: 2026-12-03 synthetic proof accepted (ADR 0031), docs/probes/verify-sweep-2026-12-03.md
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Why: the evidence in docs/probes/nav-pair-proof-2026-11-28.md. Done when: the knob is gone and checks pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 nav.warpRead unconditional on, knob removed, RetiredKnobs, ledger default-on, knobs.md and golden regenerated
- [x] #2 nav and d2dworld tests, d2scenario smoke and repo checks pass
<!-- AC:END -->
