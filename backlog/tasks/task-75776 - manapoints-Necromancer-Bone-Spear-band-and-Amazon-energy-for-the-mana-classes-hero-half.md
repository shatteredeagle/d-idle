---
id: TASK-75776
title: >-
  manapoints: Necromancer Bone Spear band and Amazon energy for the mana classes
  (hero half)
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-25T01:03:00Z'
updated_date: '2026-12-25T06:23:00Z'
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
lane: parked
lane_note: "owner 2026-12-26 (popup): outcome not measured: reopen when a recipe night or door bench measures its metric (live_check) within the ten-card outcome cap"
ship: on
verify: live
verified: offline
result: "merged, not verified live: open box needs a live or lab run (Live check: earned arm per class: castsPerSec and mana-end fight share from the combat fight lines (lab card)); closed by board-drift-1229d after a git check of the merge. Earlier result: merged, not verified live: bonespear Bone Spear band drops minLevel 18 (the requires gate stays); Amazon unchanged, energy points are a bot-lane plan patch"
evidence: "merge d99887fbca on origin/main changed files under the card owns (git diff --name-only d99887fbca^1 d99887fbca); drift.py code D before; board-drift-1229d"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned arm per class: castsPerSec and mana-end fight share from the combat fight lines (lab card)"
started: 2026-12-24
board_note: "merged despite Deferred; status corrected by board-drift-1229d (git check of the merge)"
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
- [x] #1 Necromancer bonespear band: Bone Spear no longer gated behind minLevel 18 where the study shows 61 percent Attack engages; data in profiles.json
- [x] #2 Amazon: no hero-side profile change is justified (43 mana, 0 energy points, spell mana is not her issue per the study); the energy points are a bot-lane plan-table patch given in the report; Sorceress Nova Static Field out of scope
- [x] #3 Two-build test (Necromancer bonespear and Amazon as unchanged control) in internal/combat/manapoints_test.go
- [ ] #4 Live check: earned arm per class: castsPerSec and mana-end fight share from the combat fight lines (lab card) (live check)
<!-- AC:END -->
