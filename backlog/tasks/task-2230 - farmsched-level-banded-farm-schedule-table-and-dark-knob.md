---
id: TASK-2230
title: 'farmsched: level banded farm schedule table, loader and dark knob leveler.farmSchedule'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-05T19:00:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - bot
  - feature
dependencies: []
priority: medium
ordinal: 802230
card: "farmsched"
no_milestone: "implements TASK-2041 (farmband) and the community leveling-routes card; the coordinator picks the milestone"
branch: agent/farmsched
lane: next
verified: U
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_test.go"
  - "internal/bot/runner.go"
  - "internal/env/tuning_leveler.go"
  - "internal/env/tuning.go"
  - "docs/research/farm-schedule-2026-12-05.md"
  - "data/darklaunch/leveler.farmSchedule.json"
  - "data/seeds/heldout.d/farmsched.json"
evidence: "go test -p 1 ./internal/plandata ./internal/env ./internal/bot -run FarmBand ok (offline); no live run"
result: "farmband.json (caster and martial families, normal, bands with minLevel, maxLevel, lowGold, needs, V/S/U tags, quest rewards), loader and validator, Pick(class, clvl, have, lowGold) with errors naming an unknown class or difficulty, Plan.ApplyFarmBand, knob leveler.farmSchedule default 0 (dark, ledger row, review_by 2026-12-08). Default behaviour unchanged. NOT verified: no Proving Ground leveling run (seeds 1900 to 1903 registered, none used); the Sorceress has never farmed Act 2."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the default Sorceress spends clvl 15 to 20 in fields that pay 3 to 70 XP per minute while Catacombs 2 and 3 pay about 600 (docs/research/act1-leveling-curve-2026-12-04.md). Done when: the schedule is data, read through one function, applied behind a default-0 knob, with the doc of the comparison against Koolo and the community bands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/farm-schedule-2026-12-05.md: current choice, imported bands, differences, proposed table
- [x] #2 farmband.json, loader, validator and fail-first tests for Sorceress and Paladin, unknown class or difficulty errors
- [x] #3 knob leveler.farmSchedule default 0 with dark-launch row; classes with an active v3 plan unchanged
- [ ] #4 Proving Ground leveling row off against on, 4 registered seeds (live check, moved to docs/live-checks.md at merge)
<!-- AC:END -->
