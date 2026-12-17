---
id: TASK-41300
title: 'act4plan: Act 4 fix plan (Tyrael portal click, quest words 26/27, mandatory seal boss) and the S/U items that need an emulator run'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T21:00:00Z'
updated_date: '2026-12-10T21:00:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-bot
milestone: m-18
dependencies: []
priority: medium
ordinal: 41300000
card: "act4plan"
branch: agent/act4plan
lane: next
verified: offline
controls: "free: docs-only plan, no code, no game"
result: "docs/research/act4-fix-plan-2026-12-10.md: per risk A4-1 (click object 566 after Tyrael, objSpecs row, fake and 3 tests), A4-2 (swap words 26/27 in saves/progress.go, gated by a read-only live check because docs/saves.md:33 conflicts), A4-3 (mandatory seal boss, ErrSealBossAlive, no knob); all hash-neutral by the cfgscope statement (S, effcfg not run) and none can enter stable 0.1.7; live runs, 14 S/U items needing an emulator run, 9 ordered cards. Plan only, not verified live"
owns:
  - "docs/research/act4-fix-plan-2026-12-10.md"
exclusive: []
contracts: []
evidence: "merged on origin/main, commit 39005ab26 (Merge agent/act4plan: Merge branch 'main' into act4plan); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the risk register marks Act 4 RED on three certain stops. Done when: a sourced plan names files, functions, tests, hash effect, live proof and card order for each, plus the S/U items that need an emulator run first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 plan doc with per-risk files, tests, hash effect, live proof and ordered cards
<!-- AC:END -->
