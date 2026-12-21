---
id: TASK-74603
title: >-
  stageretreat: log why the hero is low before the first hit and stop retreating
  from a nearly dead Andariel
status: Done
assignee:
  - credit-runner
created_date: '2026-12-16T15:27:00Z'
updated_date: '2026-12-16T16:20:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-16
dependencies: []
priority: high
ordinal: 68857000
card: "stageretreat"
branch: agent/stageretreat
lane: next
verified: live
owns:
  - "internal/boss/run.go"
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/stageretreat_test.go"
exclusive: []
contracts: []
result: "merged, not verified live. Per-phase `boss phase` log line (phase, heroLife, bossHit=false) before the first hit; new row field noRetreatBossPct (25, all five Andariel rows, data in internal/boss/encounters.json) suppresses the row retreat, and the fighter yield, while the boss is seen under 25 percent and the hero is at or above the row's chickenPct; a `hold` decision line is logged. Build-specific: none, the field is per row (tested paladin, sorceress, necromancer). | Cleanup 2026-12-20 (bclean-verify7): both halves fired in an earned run: `boss phase` lines with heroLife before the first hit (6108/6109) and `boss decision kind=hold reason no retreat: boss under 25%` at bossLife 3, after which Andariel died | Cleanup 2026-12-20 (bclean-verify7): both halves fired in an earned run: `boss phase` lines with heroLife before the first hit (6108/6109) and `boss decision kind=hold reason no retreat: boss under 25%` at bossLife 3, after which Andariel died"
evidence: "earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md); docs/probes/earned-andariel-fixes-2026-12-17.md ; earlier: earned Paladin seed 6140, andyrecert cache night-2026-12-18/F (ledger: run_label Earned, writes_after_start 0, GREEN, pin 6c033f5d1; docs/probes/earned-andariel-f6140-2026-12-18.md); docs/probes/earned-andariel-fixes-2026-12-17.md ; earlier: go vet ./internal/boss; go test -p 1 -count=1 ./internal/boss (stageretreat_test.go: TestNoRetreatFromNearlyDeadBoss, TestNoRetreatBossPctValidation, TestPhaseLifeLogBeforeFirstHit). Earned run requested through the coordinator."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: Source: docs/probes/earned-andariel-treatment-2026-12-16.md (ranked proposals; all U until tried). Proposal 2: 25 of 25 known RED retreat readings have her at 92 to 100 percent. Offline tests only; earned run requested through the coordinator after merge. No goal.go change.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 a per-phase hero-life log line before the first hit
- [x] #2 no retreat when Andariel is nearly dead (evidence: retreats at her 12 and 1 percent with the hero at 37 percent, 6102), test on two builds, not verified live unless an earned run says so
<!-- AC:END -->
