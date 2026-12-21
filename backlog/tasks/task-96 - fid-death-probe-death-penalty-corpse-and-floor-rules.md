---
id: TASK-96
title: 'fid-death: probe: death penalty, corpse and floor rules'
status: Deferred
assignee:
  - live-agent
created_date: '2026-11-07T18:04:00Z'
updated_date: '2026-11-07T21:55:00Z'
labels:
  - d2d
  - d2d-measure
  - d2d-combat
  - d2d-items
  - fidelity
  - parked
  - lane-decomp
milestone: m-2
dependencies: []
priority: low
ordinal: 94000
card: "fid-death"
owns:
  - "docs/probes/fid/fid-death.md"
exclusive: []
contracts: []
result: "paused by direction review D1/D4/D5, 2026-11-07 (docs/research/direction-review.md section 6)"
lane: parked
lane_note: "backlog cleanup 2026-12-20: kept Deferred: death gold toll, floor and corpse rules still matter for softcore; the player-kill case is TASK-74987 (pvpdeath). Run it as a per-rule differential, not the live clvl 6 death of the old AC. Unfreeze: the decomp lane takes it into its own queue (ADR 0023 per-rule differential), or an earned run shows a deviation in this rule."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Fidelity matrix rows: PR08. Method/kind: d2d-measure. Live game (host time): yes (needs input on a throwaway character; game.exe never run for the rule). Size: M. Fix: upstream PR if the corpse list or floor differs (d2d many bodies, original one); needs the proof standard docs (differential vs original code) before any upstream PR. Dependencies: user answer to matrix open question 4. Source: docs/research/fidelity-matrix.md; map docs/research/fidelity-cards.md.

Done when: Die once on a clvl 6 throwaway on game.exe: gold toll min(clvl,20) %, floor clvl x 500, XP loss 0 % in...; Corpse count and item loss listed; tolerance exact (acceptance criteria below).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Die once on a clvl 6 throwaway on game.exe: gold toll min(clvl,20) %, floor clvl x 500, XP loss 0 % in Normal, one corpse; compare d2d 120/120 doc rule
- [ ] #2 Corpse count and item loss listed; tolerance exact
<!-- AC:END -->
