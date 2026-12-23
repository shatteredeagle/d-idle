---
id: TASK-75553
title: 'potionpackbelt: put the best pack potion tier into the belt'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-23T14:14:00Z'
updated_date: '2026-12-23T15:44:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69304000
card: "potionpackbelt"
no_milestone: "follow-up of the potiontier study (TASK-75547)"
branch: agent/potionpackbelt2
evidence: "go test ./internal/town (CI-equivalent and normal), TestBeltGradeDrinksFrontForPackGrade Paladin+Sorceress, go vet, GOOS=windows go vet, effcfg --app --check 91c76e41246d"
lane: next
verify: live
verified: U
result: "merged, not verified live; live check: a belt column filled with a looted higher tier. Cause: the grade swap (beltgrade) was skipped on d2d (no belt-potion lift), so a full belt of Minor never took pack hp2. Fix: on a belt-drink input the weak front potion of a column is drunk and the fill puts the better pack grade in (internal/town/beltrepair.go beltUpgrade, drinkUpgrade); no knob, config hash unchanged 91c76e41246d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon run shows a pack hp2 potion moved into the belt before the first board run"
started: 2026-12-23
owns:
  - "internal/town/beltrepair.go"
  - "internal/town/beltfill.go"
  - "internal/town/town.go"
  - "internal/town/beltgrade_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/potiontier-study-2026-12-23.md (Akara stocks Minor only in Act 1; the belt is 8 slots, beltHP 6 with packHP 1; 1349 Minor bought, 8-13 potions drunk in the last 60 s before deaths). The only Act 1 lever: potions the hero finds or is dropped in the pack (for example hp2 drops) go into the belt, best tier first, instead of staying in the pack. Owns is a first guess (the potion plan and the belt fill code, find the real file); hero lane, no class or skill literals; tests on two classes; report the config_hash effect (now 91c76e41246d). Parked, not carded: wiring potionact (Act 2 cannot be reached before Andariel in the Act 1 rows).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 belt fill takes the best pack potion tier over a lower belt tier; tests on two classes
- [x] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon run shows a pack hp2 potion moved into the belt before the first board run (live check)
<!-- AC:END -->
