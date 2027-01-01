---
id: TASK-76278
title: 'manatrip4: out-of-mana caster at PackDanger 2 retreats every time (1821 back-offs, 64 per vh)'
status: Proposed
assignee:
  - credit-runner
created_date: '2027-01-01T11:06:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: high
ordinal: 69558000
card: "manatrip4"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 4"
branch: agent/manatrip4
lane: next
verify: live
verified: U
result: "merged, not verified live: AttackChoice swings at danger 2 with no mana potion and a pack within the melee pack (580 of 1821 back-offs, about 32 percent, by log count); offline tests pass; lab re-read of sorc-b back-offs per vh pending; the old 9-21 baseline does not reproduce from the old-pin logs (28-96)"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab sorc-b read: back-offs per vh at most median-of-old-pin plus 20 percent (old 9-21), no rise in deaths per vh"
started: 2027-01-01
owns:
  - "internal/resource/attack.go"
  - "internal/resource/attack_test.go"
  - "internal/combat/reach_test.go"
  - "docs/manatrip4.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Cause read from the fabletrack arm log and the pin diff, numbers in docs/manatrip4.md
- [x] #2 AttackChoice swings instead of retreating for a caster with no mana potion at PackDanger below 3, pack within twice the melee pack, two-build test
- [x] #3 go vet and go test of internal/resource and internal/combat pass
- [ ] #4 Live check: lab sorc-b read: back-offs per vh at most median-of-old-pin plus 20 percent (old 9-21), no rise in deaths per vh (live check)
<!-- AC:END -->
