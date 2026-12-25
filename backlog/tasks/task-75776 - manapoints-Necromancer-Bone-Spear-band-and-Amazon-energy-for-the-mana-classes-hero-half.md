---
id: TASK-75776
title: 'manapoints: Necromancer Bone Spear band and Amazon energy for the mana classes (hero half)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-25T01:03:00Z'
labels:
  - bot
  - feature
  - lane-hero
dependencies: []
priority: medium
ordinal: 69376000
card: "manapoints"
no_milestone: "owner A6 decision 2026-12-24 relayed by the coordinator, class-survival study item 5 scoped to Necromancer and Amazon"
branch: agent/manapoints
lane: next
ship: on
evidence: castsPerSec and mana-end fight share from the combat fight lines per class arm
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned arm per class: castsPerSec and mana-end fight share from the combat fight lines (lab card)"
started: 2026-12-24
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/manapoints_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Class-survival study item 5 (profile bands, hero half) scoped by the coordinator: Nova Static Field is moot now Fire Ball is the Sorceress reference, so only Necromancer Bone Spear points and Amazon energy. Skill-point allocation lives in plan tables (bot lane): write the patch in the report, do not edit plandata. Defaults-changing: queue alone, after firedefault. Same file as firedefault (profiles.json): start only after firedefault merges.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Necromancer bonespear band: Bone Spear no longer gated behind minLevel 18 where the study shows 61 percent Attack engages; data in profiles.json
- [ ] #2 Amazon profile mana band or energy-aware row as data; Sorceress Nova Static Field is out of scope
- [ ] #3 Two-build test (Necromancer and Amazon) plus an unchanged control class
- [ ] #4 Live check: earned arm per class: castsPerSec and mana-end fight share from the combat fight lines (lab card) (live check)
<!-- AC:END -->
