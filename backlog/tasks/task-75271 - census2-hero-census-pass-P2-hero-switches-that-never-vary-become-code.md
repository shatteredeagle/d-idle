---
id: TASK-75271
title: 'census2-hero: census pass P2 (hero): switches that never vary become code'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:57:00Z'
updated_date: '2026-12-21T17:12:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75270
priority: medium
ordinal: 69156000
card: "census2-hero"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/census2
lane: next
ship: on
verified: U
result: "merged, not verified live. Graduated 8 default-on switches that no preset, arm, mode row or handicap profile sets off and that have no dark-launch row: combat.runnerGuard, combat.sacrifice, town.potionsFirst, town.sellLowGems, town.withdrawShop, town.repairLatch, town.tripEmptyHPBelt, town.tidyEnabled (knobs and off branches deleted, keys kept in the retired map). Knob counts before to after: combat 84 to 82, town 71 to 65, resource 82 to 82 (total 237 to 229). Not graduated: off value pinned by tests or policy rows: combat.castPerSkill, town.tomeFirst, combat.kiteEnabled, town.sellJunk, town.idScrollNeed, town.bankFirst. release/gates.json config_hash bumped to 8cbfb611f753 (the knob list is part of the hash). Blocked by bot lane: town.beltTrigger (readers in internal/bot, task, admit; bot rigs pin 0), town.mercReserve (off branch in internal/bot/resource.go); resource knobs are registered in cmd/d2bot (bot lane), none touched. No dark-launch row exists for any of them. Build-specific: none."
live_check: "commands-only pair identical before/after on two recorded journals (tools/d2ddet/pair.sh --compare), by lane-lab"
evidence: "go build ./...; go test -count=1 -p 1 ./internal/env ./internal/combat ./tools/knobdump ./internal/effcfg ./internal/town/... ./internal/loot ./internal/resource ./cmd/d2bot; knobdump -write regenerated docs/knobs.md (8 knob rows removed, no other row changed)"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_resource.go"
  - "internal/env/retired_*.go"
  - "internal/combat/"
  - "internal/town/"
  - "internal/loot/loot.go"
  - "internal/loot/charms_test.go"
  - "release/gates.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 15 and 4.1 item 8, hero half (Sonnet, M). Owner decision A1: dead levers only, graduated switches (never varying) and duplicates, nothing deleted for being cold. Why: switches whose default is on and that no preset, arm, mode row or handicap profile ever sets off are constants in effect (evidence E3-levers.md, E11-knob-growth-d2d-sample.md). Metric: knob count in the hero knob files before and after, printed on the card. Runs after census1-hero because both edit the same files. Proof needs detpair (TASK-75251). Freeze text: removal only, no new knob; removal line: n/a, this card is the removal.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Switches in the hero tuning files whose default is on and that no preset, arm, mode row or handicap profile ever sets off become code; count printed on the card
- [x] #2 Compile and tests (offline)
- [ ] #3 LIVE: commands-only pair identical before/after on two recorded journals (tools/d2ddet/pair.sh --compare), by lane-lab
<!-- AC:END -->
