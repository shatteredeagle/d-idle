---
id: TASK-75865
title: 'ammolean: PlayLean with an empty quiver and nothing to sell hunts a sellable drop or waits for a vendor trip'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T02:46:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69399000
card: "ammolean"
no_milestone: "follows ammofirst 75863 and ammowire"
branch: agent/lanecards1226
lane: next
ship: on
verify: live
evidence: "minute line weapon=launcher ammo>0 after the first town visit; no combat no bound attack skill lines while the quiver is empty (knob town.ammoFirst on)"
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab arm: a launcher hero with AmmoEmpty and no gold does not stand in the field swinging; it ends the poverty by selling a drop or going to town"
started: 2026-12-25
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/resource.go"
  - "internal/bot/ammolean_test.go"
exclusive: []
contracts: []
knob:
  - "town.ammoFirst"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25 (second card, agreed): the ammo-0 / nothing-to-sell case: resource.PovertyPlan returns PlayLean with reason 'no ammo and nothing to sell: needs a fallback attack (bot lane)' when AmmoEmpty and the ammo price exceeds gold. The bot lane must act on it: hunt a sellable drop or leave the field and wait for a vendor trip, no equipment swaps. Depends on ammofirst 75863 and the wiring card ammowire; same knob, default 0. If the fix needs files outside owns STOP and name them.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 With resource.PovertyPlan reason 'no ammo and nothing to sell' (PlayLean, AmmoEmpty and AmmoGold above gold) the bot does not loop on a swing that cannot fire: it picks a sellable ground item or takes the next vendor trip; no equipment swaps; test with an Amazon bow and one non-launcher control
- [ ] #2 Behind town.ammoFirst (default 0): knob off is byte-identical (test)
- [ ] #3 go vet and go test -p 1 ./internal/bot ./internal/resource pass
- [ ] #4 Live check: lab arm: a launcher hero with AmmoEmpty and no gold does not stand in the field swinging; it ends the poverty by selling a drop or going to town (live check)
<!-- AC:END -->
