---
id: TASK-75352
title: 'census3h: census pass P3 hero: one source for each quantity held twice'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T13:55:00Z'
labels:
  - bot
  - chore
  - lane-hero
dependencies:
  - TASK-75269
priority: medium
ordinal: 69211000
card: "census3h"
no_milestone: "Fable gap closure 2026-12-22 (owner order: every review recommendation implemented); tracker TASK-75278"
branch: agent/census3h
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "commands-only pair (tools/d2ddet/pair.sh --compare) identical before and after on the same seed"
owns:
  - "internal/env/tuning_combat.go"
  - "internal/env/tuning_town.go"
  - "internal/env/tuning_resource.go"
  - "docs/knobs.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
R3 4.1 item 8 pass P3 (duplicates), owner order 2026-12-21 via TASK-75278. A1 answer: only no-reader, never-varies and held-twice knobs are deleted (TASK-75259); nothing is deleted for being cold in Act 1. Done when the hero duplicates are one source each.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 List every hero-lane quantity held by two knobs or constants (the drink thresholds are done by sldrink; find the rest from the linesgold golden and docs/knobs.md) with file and line, in the card result
- [ ] #2 Each duplicate is reduced to one source and the other knob is deleted in the same card; the count in docs/knobs.md falls and is printed on the card
- [ ] #3 go test of the touched packages passes; a unit test on the Sorceress and one other build reads the surviving source
- [ ] #4 Live check: commands-only pair (tools/d2ddet/pair.sh --compare) identical before and after on the same seed (live check)
<!-- AC:END -->
