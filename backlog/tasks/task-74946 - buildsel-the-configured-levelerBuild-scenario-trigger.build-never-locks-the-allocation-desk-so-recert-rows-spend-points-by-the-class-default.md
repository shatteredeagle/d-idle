---
id: TASK-74946
title: >-
  buildsel: the configured levelerBuild (scenario trigger.build) never locks the
  allocation desk, so recert rows spend points by the class default
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:32:00Z'
updated_date: '2026-12-17T17:53:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 68969000
card: "buildsel"
no_milestone: "owner priority 1 SL economy, finding of the gates audit"
branch: agent/buildselcode
lane: next
epic: epic-slecon
verified: "live"
result: "merged, not verified live: the desk DefaultPlan prefers the configured levelerBuild (cmd/d2bot/autoallocwire.go; runD2D and runLive call setAllocBuild(cfg.LevelerBuild) after bot.LoadConfig); class-checked, error naming table and class, unset keeps the class default; class-neutral code, data in the leveler tables and build-catalog.json | Closed Done 2026-12-20 (bclean-verify8): verified in an earned run, earned run F 6140: bot.log 'auto-alloc: clvl 2 -> skill Might (build sololeveling_paladin_start)' so the configured build reaches the allocator"
partial: true
evidence: "go vet + GOOS=windows go vet ./cmd/d2bot; D2_MPQ_DIR=... go test -count=1 -p 1 ./cmd/d2bot ok (2 SKIP); new tests TestConfiguredDefaultPlanTwoBuilds, TestConfiguredDefaultPlanErrors; TestRunD2DConfiguredBuildReachesPlan drives runD2D with a config levelerBuild | See docs/probes/earned-andariel-f6140-2026-12-18.md; run dir andyrecert night-2026-12-18/F/level.fresh-andariel-b-recert-6140 (bot.log read read-only). One run, mechanics exercised, not an A/B of this change alone. AC2 also read in night-2026-12-18 F sorc-b-recert-6130 (auto-alloc ... build sololeveling_sorceress_leveling) and GS sorc-b-recert-6130 (build sololeveling_sorceress_start via trigger.build)."
partial_reason: "earned run pending"
owns:
  - "cmd/d2bot/autoallocwire.go"
  - "cmd/d2bot/autoallocwire_test.go"
  - "cmd/d2bot/d2dbackend.go"
  - "cmd/d2bot/live.go"
  - "cmd/d2bot/wiring_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
FINDING (read-only, 2026-12-17, coordinator question after the gates audit card TASK-74941 row 8): the 533 'auto-alloc ... (build sorceress_normal30)' lines in the 12-12..12-17 bot logs are real and the row is not at fault. Row: tools/provingground/scenarios/levelfresh.json trigger.build = sololeveling_sorceress_leveling (the Paladin arm names the paladin SL table). Path: d2scenario writeBotConfig (cmd/d2scenario/run.go ~1093) writes it as levelerBuild into the bot config.json; the bot reads it as cfg.LevelerBuild and uses it only for resource.Input.Build and the buildName log (internal/bot/resource.go:32,478). Points are spent by the allocation desk (internal/points/autoalloc.go AutoAllocOnce), which follows the plan LOCKED in the per-hero points store; with none locked, adoptDefault (autoalloc.go ~273) locks the class default via cmd/d2bot/autoallocwire.go classDefaultPlan -> build-catalog.json classDefault defaultVariant sorceress_normal30 (Charged Bolt). Only a hero created through the characters desk with a plan (charwire.go RecordPlan -> LockBuild) or POST /api/hero/build starts locked; the scenario path does neither. So levelerBuild and the desk plan are two selectors, and the recert rows set only the one the desk ignores. The SL tables are reachable: build-catalog.json id sololeveling_sorceress lists variants sololeveling_sorceress_start, _leveling, _blizzballer, _blova, and leveler.LoadBuild loads them (scenario validation checks it). Fix is bot-lane and small (classDefaultPlan, or its caller, prefers a configured levelerBuild when no plan is locked). Alternative on the lab side: d2scenario locks the store at setup. Effect: changes only runs that set levelerBuild; default play unchanged. Blocks the gates audit arm 3 (TAPS) and the true-up row 4. HELD until the coordinator releases it.
owns widened, approved by the coordinator 2026-12-17 (none widened; wiring call sites need a separate card).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A hero with config levelerBuild set (what trigger.build writes) and no plan locked in the points store gets that table locked by adoptDefault instead of the class default (cmd/d2bot/autoallocwire.go classDefaultPlan and its caller; unknown or wrong-class table is an error naming it, no silent fallback); a locked plan (RecordPlan, POST /api/hero/build) still wins; test with two builds (Sorceress sololeveling_sorceress_leveling and Paladin sololeveling_paladin_start) plus the unset case keeping the class default
- [x] #2 The run log of a Sorceress recert row shows auto-alloc lines with (build sololeveling_sorceress_leveling), and the SL start table (sololeveling_sorceress_start, to clvl 28) is selectable by a row through trigger.build alone; result says merged, not verified live until an earned run shows the lines
<!-- AC:END -->
