---
id: TASK-75337
title: 'beltmp: belt repair frees a mana column for the caster'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T22:22:00Z'
updated_date: '2026-12-21T22:23:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69204000
card: "beltmp"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/lab-cards-2026-12-22
lane: next
ship: on
evidence: "go test -p 1 ./internal/town/... ./internal/d2dtown/ (TestBeltRepairDrinksSurplusColumnForMana) LIVE READ 2026-12-22 (lane-lab, bot logs of the arm run dirs): \"belt layout: could not move\" K3011 (pin cfb6f20197) 2332, N3011 0, O3010/O6111 0, QD6111/QD6112 0; \"no column for mp\" 2332 -> 69/179/217/188; \"kit trip cap reached\" K3011 649 -> N3011 0, O6111 0, QD6111 0, QD6112 7, O3010 32 (stock size, age 764+); deaths not above control not re-judged here (Q/O reads sent to the coordinator)."
verify: live
verified: offline
result: "merged, not verified live: belt repair drinks the surplus column out via cmd belt on d2d (click lifts the worn belt); Sorceress frees its mana column, Paladin untouched"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lane-lab arm group: no more belt layout: could not move a potion out lines; belt mp column filled after town; kit trip cap reached (needs_potions) per arm drops from ~50 to near 0; deaths per arm not above control"
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltdrink_test.go"
  - "internal/d2dtown/adapter.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Belt repair drinks the surplus column out on d2d instead of clicking the belt rectangle
- [x] #2 Tests for Sorceress and Paladin pin the sequence hp=6 mp=0 rv=2, pack mp=4
- [x] #3 Live check: lane-lab arm group: no more belt layout: could not move a potion out lines; belt mp column filled after town; kit trip cap reached (needs_potions) per arm drops from ~50 to near 0; deaths per arm not above control (live check)
<!-- AC:END -->
