---
id: TASK-75864
title: 'ammowire: wire town.ammoFirst into the bot resource input and the kit gates'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-26T02:45:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69398000
card: "ammowire"
no_milestone: "follows ammofirst 75863 (lane-hero, dark knob town.ammoFirst)"
branch: agent/lanecards1226
lane: next
ship: on
verify: live
evidence: "minute line weapon=launcher ammo>0 after the first town visit; no combat no bound attack skill lines while the quiver is empty (knob town.ammoFirst on)"
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab pair with town.ammoFirst on vs off on an Amazon bow row: no 'launcher without quiver' or 'no bound attack skill' lines after the first town visit; the arrows are bought before potions"
started: 2026-12-25
owns:
  - "internal/bot/leveling.go"
  - "internal/bot/resource.go"
  - "internal/bot/kitgate.go"
  - "internal/bot/ammowire_test.go"
exclusive: []
contracts: []
knob:
  - "town.ammoFirst"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25: lane-hero's ammofirst TASK-75863 (agent/ammofirst eb3893b76e) adds dark knob town.ammoFirst (default 0), town.Town.AmmoFirst(s, act) and resource.Input.AmmoGold/AmmoEmpty, but nothing in the bot lane sets them: inert until updateStarvation / resInput (internal/bot/leveling.go, resource.go) fill them and the kit gates that call BuyKit see the ammo. MUST MERGE AFTER ammofirst (ownscheck diffs against origin/main: start the work branch from main after ammofirst merged, not stacked). Evidence: SXA26685/SXA26686 Amazon arms ran with an empty quiver at gold 3-14 (137k-247k 'no bound attack skill' lines). Reuses the same knob; its darklaunch row belongs to ammofirst.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Runner.resInput / updateStarvation (internal/bot/leveling.go, resource.go) set resource.Input.AmmoGold and AmmoEmpty from town.AmmoFirst(s, act) (act = the current act); the kit gates that price a kit (kitgate.go) include the ammo line
- [ ] #2 Knob town.ammoFirst default 0: behaviour byte-identical (test); two builds with the knob on: an Amazon bow with an empty quiver (AmmoEmpty, arrows first) and a non-launcher control (AmmoGold 0, nothing changes)
- [ ] #3 go vet and go test -p 1 ./internal/bot ./internal/resource ./internal/town pass; no new knob (it reuses town.ammoFirst)
- [ ] #4 Live check: lab pair with town.ammoFirst on vs off on an Amazon bow row: no 'launcher without quiver' or 'no bound attack skill' lines after the first town visit; the arrows are bought before potions (live check)
<!-- AC:END -->
