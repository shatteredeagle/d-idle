---
id: TASK-74455
title: 'andlog: Andariel retreat and town-trip decision logging, loop diagnosis'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-14T16:09:00Z'
updated_date: '2026-12-14T16:52:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
  - merged-not-verified
dependencies: []
priority: medium
ordinal: 68762000
card: "andlog"
no_milestone: "overnight baseline follow-up"
branch: agent/andlog
lane: next
ship: on
evidence: "earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md); docs/probes/earned-andariel-fixes-2026-12-17.md section 3 ; earlier: earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md); docs/probes/earned-andariel-fixes-2026-12-17.md section 3 ; earlier: bot log lines: boss decision, town trip with trigger values"
verified: live
result: "Boss decision lines (retreat, walk-drink, chicken, escape, potion abort: boss and hero life, potions, antidotes) and town trip trigger values added, plus a diagnosis doc with four tagged proposals. Unit tests only, not verified live. | Cleanup 2026-12-20 (bclean-verify7): the boss decision lines (kind, boss and hero life, potions, antidotes, trips) and town trip trigger values appear in earned bot logs (`boss decision` hold at bossLife 3, 12-16 retreat lines) | Cleanup 2026-12-20 (bclean-verify7): the boss decision lines (kind, boss and hero life, potions, antidotes, trips) and town trip trigger values appear in earned bot logs (`boss decision` hold at bossLife 3, 12-16 retreat lines)"
owns:
  - "internal/boss/run.go"
  - "internal/boss/encounter.go"
  - "internal/boss/decisionlog_test.go"
  - "cmd/d2bot/boss.go"
  - "internal/bot/goal.go"
  - "internal/bot/lifelog.go"
  - "internal/bot/questboard.go"
  - "internal/bot/triptrigger_test.go"
  - "docs/research/andariel-retreat-loop-diagnosis-2026-12-14.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 boss decision lines (retreat, walk-drink, chicken, escape, potion abort) log boss and hero life and potion counts
- [x] #2 town trip lines carry trigger values
- [x] #3 diagnosis doc with proposals tagged V/U
<!-- AC:END -->

Verify sweep 2026-12-14: merged, not verified live (label merged-not-verified); offline checks only.
