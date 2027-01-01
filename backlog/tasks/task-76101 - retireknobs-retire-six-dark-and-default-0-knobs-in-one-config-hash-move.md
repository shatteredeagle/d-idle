---
id: TASK-76101
title: 'retireknobs: retire six dark and default-0 knobs in one config-hash move'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T20:19:00Z'
labels:
  - bot
  - chore
  - lane-bot
dependencies: []
lane_note: "ships after missiledodge-hero so the effective-config hash moves once more; order is by queueing, not by card dependency"
priority: low
ordinal: 69489000
card: "retireknobs"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/retireknobs
lane: next
ship: on
evidence: go vet + go test -p 1 ./internal/env ./internal/task ./internal/admit ./internal/bot ./tools/knobdump green; tools/preflight-local.sh
verify: live
verified: offline
result: six knobs removed (code reads, tuning, specs); keys in RetiredKnobs; ledger rows retired; behaviour equals the old defaults (all 0); config_hash b4620a12c2b4 -> b05d8030615d; merged, not verified live
live_check: "none: behaviour equals default 0"
started: 2026-12-28
owns:
  - "release/gates.json"
  - "backlog/tasks/task-1598 - dark-bot.savePointCapMin-ledger-mirror.md"
  - "backlog/tasks/task-1600 - dark-bot.savePointRiskPct-ledger-mirror.md"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/bot.savePointCapMin.json"
  - "data/darklaunch/bot.savePointRiskPct.json"
  - "data/darklaunch/route.brokeWaiveMin.json"
  - "data/darklaunch/route.catacombsMinHealing.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
  - "docs/knobs.md"
  - "internal/admit/admit.go"
  - "internal/bot/admission.go"
  - "internal/bot/admission_test.go"
  - "internal/bot/andarielfloor.go"
  - "internal/bot/andplan_test.go"
  - "internal/bot/brokeroute_test.go"
  - "internal/bot/earlyroute.go"
  - "internal/bot/earlyroute_test.go"
  - "internal/bot/emptypurse_test.go"
  - "internal/bot/goal.go"
  - "internal/bot/leveling.go"
  - "internal/bot/leveling_test.go"
  - "internal/bot/observe.go"
  - "internal/bot/routeguard.go"
  - "internal/bot/routeguard_test.go"
  - "internal/bot/runner.go"
  - "internal/bot/savepoint.go"
  - "internal/bot/savepoint_test.go"
  - "internal/bot/task.go"
  - "internal/bot/tripcap.go"
  - "internal/env/retired_boss_andarielGateFromPlan.go"
  - "internal/env/retired_bot_savePointCapMin.go"
  - "internal/env/retired_bot_savePointRiskPct.go"
  - "internal/env/retired_route_brokeWaiveMin.go"
  - "internal/env/retired_route_catacombsMinHealing.go"
  - "internal/env/retired_town_tripMaxPerHour.go"
  - "internal/env/tuning_boss.go"
  - "internal/env/tuning_bot.go"
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_town.go"
  - "internal/task/gate.go"
  - "internal/task/gate_test.go"
  - "internal/task/route.go"
  - "internal/task/world.go"
  - "tools/ci/knobs3way_check.py"
  - "tools/ci/test_knobs3way_check.py"
  - "tools/provingground/arms.txt"
exclusive: []
contracts: []
knob:
  - "boss.andarielGateFromPlan"
  - "bot.savePointCapMin"
  - "bot.savePointRiskPct"
  - "route.brokeWaiveMin"
  - "town.tripMaxPerHour"
  - "route.catacombsMinHealing"
updated_date: '2026-12-28 21:39'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 six knobs removed from code, tuning and ledger; keys kept in RetiredKnobs
- [x] #2 behaviour equals the old defaults (all 0)
- [ ] #3 Live check: none: behaviour equals default 0 (live check)
<!-- AC:END -->
