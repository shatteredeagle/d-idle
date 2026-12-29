---
id: TASK-76075
title: 'townplan2default: town.plan default becomes stage 2'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-28T17:29:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69477000
card: "townplan2default"
serves: "bot-pilot"
no_milestone: "coordinator housekeeping batch"
branch: agent/townplan2default
lane: next
ship: on
evidence: "go run ./cmd/effcfg --app hash 8241fb750bb4 = release/gates.json; tools/ci/cfgpin_check.sh ok; go test -p 1 ./internal/env ./internal/effcfg ./internal/town ./internal/bot ./internal/watch ./internal/plandata ./internal/task ./internal/questboard ./internal/scenario ./tools/knobdump all ok"
partial: true
partial_reason: "AC2 needs a lab run of the townplan scenario set (tools/provingground/run.sh -id town.plan.); the hero lane has no live games, so the coordinator files the lab card"
verified: U
result: "town.plan code default is stage 2 (Plan: 2 in DefaultTownTuning); stages 3 to 5 stay off. config_hash re-pinned c2b1ba0fd83f -> 8241fb750bb4; effcfg --app and tools/ci/cfgpin_check.sh agree. Merged, not verified live. AC2 open: the stage 2 scenario set (tools/provingground/scenarios/townplan.json, run.sh -id town.plan.) needs the lab and this lane has no live games; last recorded run is docs/probes/darklaunch-ready-town-quests-vault-2026-12-03.md 1.1 (6 RED rows, scenario suspects)."
owns:
  - "internal/env/tuning_town.go"
  - "internal/town/"
  - "release/gates.json"
  - "docs/knobs.md"
exclusive: []
contracts: []
knob:
  - "town.plan"
updated_date: '2026-12-29 15:09'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-28: town.plan default becomes stage 2 (the only stage with a closed clean sandbox window; docs/probes/darkcap-overdue-2026-12-28.md). Moves the config hash, so it merges ALONE with a re-pin of release/gates.json config_hash. Stages 3 to 5 stay unproven and off. Done when the branch is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 town.plan code default is stage 2; stages 3, 4, 5 stay off and unproven
- [ ] #2 Stage 2 scenario set green (scenario run named in the result)
- [x] #3 config_hash re-pinned in release/gates.json (ship lane file, owns widened by the lead) in the same branch; effcfg --app --check holds
<!-- AC:END -->
