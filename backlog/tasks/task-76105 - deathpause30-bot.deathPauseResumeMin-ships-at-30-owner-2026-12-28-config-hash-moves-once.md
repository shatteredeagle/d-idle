---
id: TASK-76105
title: 'deathpause30: bot.deathPauseResumeMin ships at 30 (owner 2026-12-28), config hash moves once'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T20:33:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
lane_note: "merge after retireknobs (TASK-76101), alone: both move the effective-config hash; order is by queueing, not by card dependency"
priority: medium
ordinal: 69490000
card: "deathpause30"
serves: "bot-pilot"
no_milestone: "owner decision 2026-12-28 default flip"
branch: agent/deathpause30
lane: next
ship: on
verify: live
verified: U
result: "bot.deathPauseResumeMin default 0 -> 30 (owner 2026-12-28); config_hash b05d8030615d -> 7bdc7dbedd7f re-pinned; ledger row default-on; lab arms already carry =30, none needed a pin to 0; merged, not verified live"
evidence: "go vet + go test -count=1 -p 1 ./internal/env ./internal/bot green (TestDeathPauseResumeKnob: default, 0, 30 on Sorceress and Paladin); tools/preflight-local.sh"
live_check: "none: offline unit test on two classes; merged, not verified live"
started: 2026-12-28
owns:
  - "internal/env/tuning_bot.go"
  - "internal/bot/death.go"
  - "internal/bot/deathpause_test.go"
  - "data/darklaunch/bot.deathPauseResumeMin.json"
  - "docs/knobs.md"
  - "release/gates.json"
  - "data/darklaunch/boss.andarielGateFromPlan.json"
  - "data/darklaunch/bot.savePointCapMin.json"
  - "data/darklaunch/bot.savePointRiskPct.json"
  - "data/darklaunch/route.brokeWaiveMin.json"
  - "data/darklaunch/route.catacombsMinHealing.json"
  - "data/darklaunch/town.tripMaxPerHour.json"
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
  - "internal/env/tuning_route.go"
  - "internal/env/tuning_town.go"
  - "internal/task/gate.go"
  - "internal/task/gate_test.go"
  - "internal/task/route.go"
  - "internal/task/world.go"
  - "tools/ci/knobs3way_check.py"
  - "tools/ci/test_knobs3way_check.py"
  - "tools/provingground/arms.txt"
  - "backlog/tasks/task-1598 - dark-bot.savePointCapMin-ledger-mirror.md"
  - "backlog/tasks/task-1600 - dark-bot.savePointRiskPct-ledger-mirror.md"
  - "backlog/tasks/task-76101 - retireknobs-retire-six-dark-and-default-0-knobs-in-one-config-hash-move.md"
exclusive: []
contracts: []
updated_date: '2026-12-28 22:07'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-28: an unattended freeze is worse than an unreviewed pause. Lab arms already carry bot.deathPauseResumeMin=30 explicitly, so none needed a pin to 0. Owns carries the retireknobs files only because this branch is stacked on agent/retireknobs (ownscheck diffs against origin/main); they merge first. Merge after retireknobs (TASK-76101), alone.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 default 30 resumes after 30 min, explicit 0 never resumes, Sorceress and Paladin
- [x] #2 config_hash b05d8030615d -> 7bdc7dbedd7f re-pinned in release/gates.json
- [x] #3 ledger row default-on, docs/knobs.md regenerated
- [ ] #4 Live check: none: offline unit test on two classes; merged, not verified live (live check)
<!-- AC:END -->
