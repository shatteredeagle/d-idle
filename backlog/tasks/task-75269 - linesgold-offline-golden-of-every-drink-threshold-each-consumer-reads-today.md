---
id: TASK-75269
title: 'linesgold: offline golden of every drink threshold each consumer reads today'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-21T07:56:00Z'
updated_date: '2026-12-21T15:03:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies: []
priority: medium
ordinal: 69154000
card: "linesgold"
no_milestone: "architecture review NOW set (owner approved 2026-12-20)"
branch: agent/linesgold
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/combat/... ./internal/resource/...; one-value mutation of profiles.json drink manaPct 65 to 64 failed TestDrinkSourceGolden, reverted
verified: U
live_check: "golden used as the proof for the first drink-source change (the card that moves a Runner consumer to the profile-applied tuning)"
result: "merged, not verified live: DrinkReads + testdata/drinksource.golden.txt record every drink line each consumer reads (8 purposes, every profile); knob path one life value (55), profile path two (55, 75); no behaviour change"
owns:
  - "internal/combat/drinkrule.go"
  - "internal/resource/tuning.go"
  - "internal/combat/drinkrule_test.go"
  - "internal/combat/testdata/drinksource.golden.txt"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 section 5.1 card 12 and 4.1 item 5 (Sonnet, M, no behaviour change). Why: two sources for one quantity (V R2 code read): lightning 75/65 in the fighter and guard against the knobs 55/25 in the 12 Runner call sites; the golden is the proof any later single-source change needs (evidence E12-round3-probes.md section on drink rows, E9-emitters-arbiter.md). Metric: number of distinct drink-threshold values per purpose across consumers, printed by the golden (reference: 2 sources today). Also takes the per-class rejuvenation row as a value (Sorceress 40 against SoloLeveling 50, S E10; evidence E10-supply-sheet.md), no card of its own. Freeze text: no new knob, behaviour unchanged; removal line: none, it is a test fixture; P3 (duplicates) starts on top of it in week 2.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 An offline golden table: for every profile and both modes, the value each consumer reads today, under a purpose name (lightning 75/65 on the fighter and guard path, the knobs on the Runner path); an unknown class or profile is an error, no silent Sorceress fallback
- [x] #2 go test passes; a deliberate one-value change fails the golden
- [x] #3 Golden covers two builds (Sorceress and one other class)
- [ ] #4 LIVE: golden used as the proof for the first drink-source change
<!-- AC:END -->
