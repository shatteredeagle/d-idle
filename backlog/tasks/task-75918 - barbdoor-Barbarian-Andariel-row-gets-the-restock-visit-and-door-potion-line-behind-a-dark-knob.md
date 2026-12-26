---
id: TASK-75918
title: >-
  barbdoor: Barbarian Andariel row gets the restock visit and door potion line
  behind a dark knob
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T16:59:00Z'
updated_date: '2026-12-26T21:34:00Z'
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
verified: offline
result: "merged, not verified live: knob boss.barbDoor (dark, default 0) gives the Barbarian Andariel row restockVisit and a door potion line of 6 (row field doorKnobPotions); knob 0 = row unchanged. Owns widened by internal/boss/restock_test.go. CFG card (config_hash 9f37abfb88d4): alone in the merge queue."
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
evidence: go test -p 1 ./internal/boss ./internal/env ./cmd/d2bot ./cmd/d2drill; TestBarbDoorKnob (Barbarian+Sorceress), TestBarbDoorKnobRow; go run ./cmd/effcfg --app
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lane-lab's pooled table has the Barbarian at 0.49% per Andariel run, the lowest class; 52% of Andariel runs end on trip due or an empty belt. Card doorfinish (TASK-75913) made the door line tunable for the other classes but the Barbarian row has no restockVisit, and turning it on would change play at knob 0. This card adds it behind its own dark knob (dark cap is 10, a new row fits). Do not edit boss.pullMinPotions or its ledger row (doorfinish owns them and is not yet on main; expect a docs/knobs.md and release/gates.json merge: regenerate and re-pin after it merges). Log the decision inputs as doorfinish does. READ THE PAIR WITH THIS IN MIND (lane-lab): knob 1 turns on the whole restock visit for the Barbarian row, not only the potion line. The visit also counts carryAntidotes 8 and pullMinPct 80, so a Barbarian with fewer than 8 antidotes or under 80% life also goes to town before the pull. Pair: boss.barbDoor 0 vs 1, same seeds, nothing else changed. Done when the arms can read the pair.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The Barbarian Andariel row takes the restock visit and a door potion line (6) only when the new dark knob boss.barbDoor is 1 (int 0/1 in internal/env/tuning_boss.go, default 0, [dark-launch] in its description, ledger row data/darklaunch/boss.barbDoor.json with enable criteria, owner and review-by); knob 0 = today's play byte-identical
- [x] #2 Test over two builds (Barbarian and Sorceress rows): knob 0 keeps both rows' play, knob 1 sends a Barbarian belt under the line to the restock visit and a belt at the line does not
- [x] #3 config hash recomputed (go run ./cmd/effcfg --app) into release/gates.json, docs/knobs.md regenerated (go run ./tools/knobdump -write); CFG card: goes alone in the merge queue; once the knob and ledger row exist, set the card to ship: dark with --knob
- [ ] #4 Live check: a fixed-seed lab pair on the Barbarian Andariel row, knob boss.barbDoor 0 vs 1, nothing else changed: boss run lines show fewer drink-life and trip-due cancels in the treatment arm (live check)
<!-- AC:END -->
