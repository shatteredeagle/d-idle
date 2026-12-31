---
id: TASK-76205
title: 'setupspawn: scenario setup emits the debug spawn after the seeds and before LifePct'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-30T23:35:00Z'
labels:
  - bot
  - bug
  - lane-lab
dependencies: []
priority: medium
ordinal: 69539000
card: "setupspawn"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/setupspawn
lane: next
verified: U
partial: false
result: 'merged, not verified live: pre.spawn lines go to Setup.SpawnVerbs, sent by prepHero after the seeds and fills and right before hurtLast (cmd/d2scenario/run.go); 48 golden rows with a spawn moved (hash only), no others'
owns:
  - "internal/scenario/"
  - "tools/provingground/golden/"
  - "cmd/d2scenario/run.go"
evidence: "go test -short -count=1 -p 1 ./internal/scenario ./cmd/d2scenario; setup-golden -write reviewed; TestSpawnAfterSeedsBeforeLife"
exclusive: []
contracts: []
updated_date: '2026-12-31 00:19'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From lane-bot rowfixes triage: corpse.stonyfield.death-retrieve seeds 13: setup runs 'debug spawn fallen1 8' before the worn-item seeding and the life step (internal/scenario/setup.go ~267-337), so Fallen kill the hero during setup (Sorceress 13 reads 0% life, Paladin 13 fails the purse selfcheck). Golden files may move (regenerate setup-golden -write; golden dir owns widening is allowed).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 setup order: worn-item/purse seeds, then debug spawn, then LifePct step
- [x] #2 unit test pins the order for a row with spawn and life_pct
<!-- AC:END -->
