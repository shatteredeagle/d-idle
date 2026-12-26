---
id: TASK-75918
title: 'barbdoor: Barbarian Andariel row gets the restock visit and door potion line behind a dark knob'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T16:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69413000
card: "barbdoor"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/barbdoor
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a fixed-seed lab pair on the Barbarian Andariel row, knob boss.barbDoor 0 vs 1, nothing else changed: boss run lines show fewer drink-life and trip-due cancels in the treatment arm"
started: 2026-12-26
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encounter_test.go"
  - "internal/boss/encclass_test.go"
  - "internal/boss/run.go"
  - "internal/boss/restock_test.go"
  - "internal/env/tuning_boss.go"
  - "docs/knobs.md"
  - "release/gates.json"
  - "data/darklaunch/boss.barbDoor.json"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/boss_test.go"
  - "cmd/d2drill/portal_copy.go"
ship: dark
knob:
  - "boss.barbDoor"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-lab's pooled table has the Barbarian at 0.49% per Andariel run, the lowest class; 52% of Andariel runs end on trip due or an empty belt. Card doorfinish (TASK-75913) made the door line tunable for the other classes but the Barbarian row has no restockVisit, and turning it on would change play at knob 0. This card adds it behind its own dark knob (dark cap is 10, a new row fits). Do not edit boss.pullMinPotions or its ledger row (doorfinish owns them and is not yet on main; expect a docs/knobs.md and release/gates.json merge: regenerate and re-pin after it merges). Log the decision inputs as doorfinish does. Done when the arms can read the pair.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 The Barbarian Andariel row takes the restock visit and a door potion line (6) only when the new dark knob boss.barbDoor is 1 (int 0/1 in internal/env/tuning_boss.go, default 0, [dark-launch] in its description, ledger row data/darklaunch/boss.barbDoor.json with enable criteria, owner and review-by); knob 0 = today's play byte-identical
- [ ] #2 Test over two builds (Barbarian and Sorceress rows): knob 0 keeps both rows' play, knob 1 sends a Barbarian belt under the line to the restock visit and a belt at the line does not
- [ ] #3 config hash recomputed (go run ./cmd/effcfg --app) into release/gates.json, docs/knobs.md regenerated (go run ./tools/knobdump -write); CFG card: goes alone in the merge queue; once the knob and ledger row exist, set the card to ship: dark with --knob
- [ ] #4 Live check: a fixed-seed lab pair on the Barbarian Andariel row, knob boss.barbDoor 0 vs 1, nothing else changed: boss run lines show fewer drink-life and trip-due cancels in the treatment arm (live check)
<!-- AC:END -->
