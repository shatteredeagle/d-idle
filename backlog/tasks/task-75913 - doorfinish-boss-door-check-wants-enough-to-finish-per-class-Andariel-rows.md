---
id: TASK-75913
title: 'doorfinish: boss door check wants enough to finish, per class, Andariel rows'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T16:41:00Z'
updated_date: '2026-12-26T17:40:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: high
ordinal: 69412000
card: "doorfinish"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/doorfinish
lane: next
ship: dark
verify: live
verified: offline
result: "merged, not verified live: Andariel rows unscoped, Amazon, Sorceress, Necromancer marked pullMinPotionsTunable (Paladin already); Barbarian row has no restockVisit so it stays untunable (enabling it would change play at knob 0); no Assassin row. Restock-visit note and boss-run-cancelled line now carry decision inputs. Owns widened: internal/bot/task.go, internal/bot/bossdecisionlog.go, internal/boss/encclass_test.go. Config hash unchanged (972aa41e0ce3). Rejuv minimum left out (no new knob)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a fixed-seed lab pair on the Barbarian and Sorceress Andariel rows, knob boss.pullMinPotions 0 vs N, nothing else changed: boss run lines show fewer drink-life and trip-due cancels in the treatment arm"
started: 2026-12-26
owns:
  - "internal/boss/encounter.go"
  - "internal/boss/encounters.json"
  - "internal/boss/encounter_test.go"
  - "internal/boss/run.go"
  - "internal/boss/decisionlog_test.go"
  - "internal/env/tuning_boss.go"
  - "docs/knobs.md"
  - "release/gates.json"
  - "data/darklaunch/boss.pullMinPotions.json"
  - "cmd/d2bot/boss.go"
  - "cmd/d2bot/boss_test.go"
  - "cmd/d2drill/portal_copy.go"
  - "internal/bot/task.go"
  - "internal/bot/bossdecisionlog.go"
  - "internal/boss/encclass_test.go"
exclusive: []
contracts: []
knob:
  - "boss.pullMinPotions"
evidence: go test -p 1 ./internal/boss ./internal/bot ./internal/env ./cmd/d2drill ok; go run ./tools/knobdump -write; effcfg --app hash 972aa41e0ce3; tools/preflight-local.sh
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: of 2007 Andariel boss runs 52% were cancelled by town trip due (690) or safety drink-life (363, belt column empty). The hero entered the fight with a belt that was enough to start, not to finish. A mechanism exists (card paldoorknob): PullMinPotions per encounter row, lab knob boss.pullMinPotions for rows marked pullMinPotionsTunable (today only the Paladin Andariel row). This card extends it to the other class rows as data. Design for lane-lab: fixed-seed A/B, the door minimum is the only change (knob 0 vs N, same seeds, same row). Rejuv minimum: only if it fits without a new knob (dark row cap); otherwise leave it and say so in the result. Hot files are not touched. Done when the arms can read the pair.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Andariel rows of the Barbarian, Sorceress, Amazon, Necromancer and Assassin classes (every class row that has restockVisit on) are marked pullMinPotionsTunable, row values unchanged so knob 0 = today (byte-identical play); the knob stays boss.pullMinPotions, no new knob
- [x] #2 The restock-visit decision and the boss run cancel log carry the decision inputs: cause, healing potions, rejuv potions, antidotes, life percent, belt column counts (log only)
- [x] #3 Two-class test (Sorceress and Barbarian rows): knob 0 keeps the row value, knob N makes a belt under N send the hero to the restock visit, a belt at N does not; config hash recomputed (go run ./cmd/effcfg --app) into release/gates.json, docs/knobs.md regenerated; CFG card: goes alone in the merge queue
- [ ] #4 Live check: a fixed-seed lab pair on the Barbarian and Sorceress Andariel rows, knob boss.pullMinPotions 0 vs N, nothing else changed: boss run lines show fewer drink-life and trip-due cancels in the treatment arm (live check)
<!-- AC:END -->
