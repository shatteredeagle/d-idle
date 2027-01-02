---
id: TASK-76407
title: 'bossset: timed boss-life write, staged Andariel boss-finish row'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-02T04:14:00Z'
labels:
  - d2d
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69607000
card: "bossset"
serves: "infra"
no_milestone: "decision-tree review 2027-01-02, lab lane decision A 2027-01-05"
branch: agent/bossset
lane: next
epic: epic-decisiontree
verify: live
verify_by:
  - "scenario:boss.finish.andariel"
verified: live
owns:
  - "cmd/d2scenario"
  - "internal/scenario"
  - "tools/provingground/scenarios"
  - "tools/provingground/golden"
exclusive: []
result: 'built and verified live on the lab d2d (not the Wine game): row boss.finish.andariel (Paladin, seed 11) is GREEN on this branch (2 of 2 runs) and RED on 3b4115bd32 = a89091e4a7^ (2 of 2 runs: action=town-portal staged=true life_pct=34). The relay is cmd/d2scenario/bossset.go (trigger.boss_life_pct); the row is a CHEATED regression test (mechanics proof), never a verdict. Knobs 0 before and after.'
evidence: 'go run ./cmd/d2scenario validate; tools/provingground/run.sh -id boss.finish.andariel -class Paladin -seed 11 -parallel 1 with PG_D2D_BIN a lab d2d build (green12 green13, red3 red4 under the bossset pg dir); go test -p 1 ./cmd/d2scenario ./internal/scenario/...'
contracts: []
updated_date: '2027-01-02 05:39'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Forces a staged Andariel fight with the boss nearly dead and the hero between the chicken line (10) and the portal-early line (40), so a tree without the boss-finish skip (a89091e4a7) portals out early and one with it finishes the boss. Generated proof, never evidence. Done when the RED and GREEN legs ran.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 trigger.boss_life_pct: a timed, ledgered boss-life and hero-life write through a control-socket relay (field start, once per run)
- [x] #2 row boss.finish.andariel: RED on 3b4115bd32 (portal-early in the window), GREEN on this branch (BossFinish)
- [x] #3 offline: validate, setup-golden, go test, gofmt, vet, preflight
<!-- AC:END -->
