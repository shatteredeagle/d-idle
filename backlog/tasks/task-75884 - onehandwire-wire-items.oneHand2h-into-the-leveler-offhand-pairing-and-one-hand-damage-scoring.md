---
id: TASK-75884
title: 'onehandwire: wire items.oneHand2h into the leveler offhand pairing and one-hand damage scoring'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T06:54:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: low
ordinal: 69402000
card: "onehandwire"
no_milestone: "follows onehand2h 75880 (lane-hero, dark knob items.oneHand2h)"
branch: agent/lanecards1227
lane: next
ship: on
evidence: leveler swap log shows the Barbarian wearing a one-handed 2h weapon in the offhand pair when items.oneHand2h is on
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab pair with items.oneHand2h on vs off on a Barbarian row that finds a one-hand-capable 2h weapon: the pair is worn in the on arm, deaths not up"
started: 2026-12-26
owns:
  - "internal/leveler/score.go"
  - "internal/leveler/gearscore.go"
  - "internal/leveler/onehandwire_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-26: lane-hero's onehand2h TASK-75880 (agent/onehand2h 3ad96a7ee5) adds dark knob items.oneHand2h (default 0, CFG alone) with gear.SecondWeaponFor and gear.OneHandAvgDamage, but nothing in the leveler calls them: inert until pairOffhand and the two damage scorers use them. Reuses the same knob, default 0; its darklaunch row belongs to onehand2h (so this card carries no knob field: the card check refuses a dark card until the ledger row is on main). MERGES AFTER onehand2h: start the work branch from main after it merged (a stacked branch is refused by ownscheck against origin/main). Low priority.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 pairOffhand (internal/leveler/score.go ~407-431) calls gear.SecondWeaponFor(build, clvl, e, pack, Tune.Items.OneHand2h) and propagates its error; with the knob on it accepts a Cand with TwoHanded and 1or2handed as the second weapon
- [ ] #2 Damage of a one-hand-wielded 2h weapon is scored with gear.OneHandAvgDamage (score.go ~226 and gearscore.go ~182 use the 2-hand columns today); knob 0 is byte-identical (test); two builds: a Barbarian pair (dual wield) and a control class that never pairs
- [ ] #3 go vet and go test -p 1 ./internal/leveler pass; if a new Tuning group or a tuning.go change is needed, STOP and name the file (not in owns)
- [ ] #4 Live check: lab pair with items.oneHand2h on vs off on a Barbarian row that finds a one-hand-capable 2h weapon: the pair is worn in the on arm, deaths not up (live check)
<!-- AC:END -->
