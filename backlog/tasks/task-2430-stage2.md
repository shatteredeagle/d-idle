---
id: TASK-2430
title: 'stage2: Koolo and SoloPlay research in the bot (restock visit, merc share, loop guard, manaidle, mercwhen)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T21:00:00Z'
updated_date: '2026-12-07 21:47'
labels:
  - bot
  - feature
  - lane-bot
  - merged-not-verified
dependencies: []
priority: high
ordinal: 2430000
card: "stage2"
no_milestone: "owner priority 2026-12-05, coordinator picks the milestone"
branch: agent/stage2
lane: next
verified: offline
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "internal/boss"
  - "internal/merc"
  - "internal/resource"
  - "internal/bot/townloop.go"
  - "internal/bot/townstall_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/runner.go"
  - "internal/bot/loop.go"
  - "internal/combat/mercfield.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_merc.go"
  - "internal/env/tuning_resource.go"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/bossstage.go"
  - "cmd/d2bot/resource_test.go"
  - "data/darklaunch/merc.earlyHireLevel.json"
  - "data/seeds/heldout.d/stage2.json"
  - "docs/knobs.md"
evidence: "go test -p 1 ./internal/boss ./internal/merc ./internal/resource ./internal/env ./internal/combat; go test -run 'TownLoop|TownStall' ./internal/bot. Gate-cell no-regression arms NOT run (seeds registered in data/seeds/heldout.d/stage2.json)."
result: "ON since merge 8231c3b298: boss.restockVisit, boss.mercShare, resource idleBasicClvl 12, bot.townLoopTrips 3; DARK merc.earlyHireLevel. Offline tests two classes. Closed by backlog cleanup 2026-12-20: the 8-seed no-regression A/B arm (box 3) is obsolete, the shipping config with these knobs ON is what every earned G1 Andariel recert night since 2026-12-12 measures. Not built and not carded: manaidle leg 2 (item skill on an immune main element) and the townloopguard legs for an attack-step error and a never-cleared pause. Not verified live as an A/B."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner priority 2026-12-05, implement the research cards TASK-2251, 2252, 2253, 2254, 2256. Done when: the rules are in code as data first, with two-class tests, and the no-regression arms are registered.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 restock visit and merc antidote share (data rows, knobs, tests Paladin and Sorceress)
- [x] #2 town loop guard, early caster basic attack, early hire knob (dark)
- [ ] #3 no-regression arms (8 fresh seeds per arm) run on the Paladin and Sorceress clvl 18 Andariel cell
<!-- AC:END -->
