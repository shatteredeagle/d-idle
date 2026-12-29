---
id: TASK-2230
title: 'farmsched: level banded farm schedule table and loader, shipped on (knob leveler.farmSchedule default 1)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-05T19:00:00Z'
updated_date: '2026-12-05T20:30:00Z'
labels:
  - bot
  - feature
  - unverified-live
  - lane-bot
dependencies: []
priority: medium
ordinal: 802230
card: "farmsched"
no_milestone: "implements TASK-2041 (farmband) and the community leveling-routes card; the coordinator picks the milestone"
branch: agent/farmsched
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
live_check: "Proving Ground leveling rows, knob leveler.farmSchedule 0 against 1, 4 registered seeds (box 4); success: time to the Andariel level is not worse with the schedule on and the log shows the farm band picked per level"
verified: offline
result: "merged, not verified live: offline: farm band table and loader are tested offline, the leveling on/off comparison was never run. Earlier result: farmband.json (Act 1 bands for the caster family from measured XP, martial family copied from the Paladin plan, quest rewards as data), loader and validator, Pick, Plan.ApplyFarmBand, knob leveler.farmSchedule default 1 (off switch, no dark row). Behaviour change: the default Sorceress farms the Catacombs at clvl 13 to 21 instead of five weak fields; Paladin unchanged; Act 2 entries are proposals in the doc only. NOT verified: no Proving Ground off/on run (no leveling row exists). Cleanup 2026-12-20: stays Verify; no 'farm band' log line occurs in the 11 earned runs read today, so it is U whether the band is picked in play."
evidence: "go test -p 1 ./internal/plandata ./internal/env ./internal/bot -run FarmBand ok (offline); no live run"
partial: true
partial_reason: "closed as merged, not verified live (board-drift-1229c): the unticked box needs a live or earned run, tracked in docs/live-checks.md"
owns:
  - "internal/plandata/farmband.go"
  - "internal/plandata/farmband.json"
  - "internal/plandata/farmband_test.go"
  - "internal/bot/plan_farmband.go"
  - "internal/bot/plan_farmband_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/fakes_test.go"
  - "internal/env/tuning_leveler.go"
  - "internal/env/tuning.go"
  - "docs/research/farm-schedule-2026-12-05.md"
  - "data/seeds/heldout.d/farmsched.json"
  - "data/darklaunch/leveler.farmSchedule.json"
exclusive: []
contracts: []
board_note: "agent/farmsched card merged to origin/main (3a53738c43, files in owns changed) despite status Deferred; closed by board-drift 2026-12-29 from git, not a live check"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the default Sorceress spends clvl 15 to 20 in fields that pay 3 to 70 XP per minute while Catacombs 2 and 3 pay about 600 (docs/research/act1-leveling-curve-2026-12-04.md). Done when: the schedule is data, read through one function, applied behind a default-0 knob, with the doc of the comparison against Koolo and the community bands.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/research/farm-schedule-2026-12-05.md: current choice, imported bands, differences, proposed table
- [x] #2 farmband.json, loader, validator and fail-first tests for Sorceress and Paladin, unknown class or difficulty errors
- [x] #3 knob leveler.farmSchedule default 1 (no dark row); classes with an active v3 plan unchanged
- [ ] #4 Proving Ground leveling row off against on, 4 registered seeds (live check, moved to docs/live-checks.md at merge)
<!-- AC:END -->

Verify sweep 2026-12-14: merged, live check still open (label unverified-live).
