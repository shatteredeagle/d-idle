---
id: TASK-75426
title: 'monasteryfloors: road floors for the Monastery legs (Nova road deaths)'
status: Deferred
assignee:
  - live-agent
created_date: '2026-12-22T18:49:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies: []
priority: low
ordinal: 69234000
card: "monasteryfloors"
no_milestone: "scoped from the lab death-by-area read (act1floors family)"
branch: agent/deathcards
lane: parked
lane_note: "owner-approved defer 2026-12-27 (ready-queue re-rank: player-facing work first)"
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "earned Sorceress Nova arm, zero writes after start: deaths per leg (Cathedral, Barracks, Jail, Catacombs 1-4) by clvl and life fall against the 2026-12-18 lab table"
owns:
  - "internal/plandata/admission.json"
  - "internal/admit/admit_test.go"
  - "docs/probes/deathcards-2026-12-22.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
CFG, lowest priority. Road floors only, no quest gate. Lab-first: the floors are set from the lab table of deaths per leg by clvl and life (card catafarm/cave1 read, docs/probes/deathcards-2026-12-22.md), not guessed. Addresses only the Nova road deaths (QN arms: Cathedral 91, Catacombs 4 62 of 198, V, deaths_by_area.py); Nova is not the reference build yet. Test arm: Nova Sorceress, registered seeds sorc-b-recert 6110 to 6119 (data/seeds/heldout.d/andyrecert.json; base arms SXQN6110-6112), treatment vs control on the same seeds; read deaths per area per arm vs control. Must NOT start code until the CFG chain (manasupply TASK-1792, slsmall-town TASK-75319, census3h TASK-75352, drustartband-hero TASK-75307) has merged. No Andariel gate level, antidote field or andarielGateFromPlan flip.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 One roads row per leg in admission.json (Cathedral 33, Barracks 28, Jail 29, Catacombs 1-4 34-37) with minLevel and minMaxLife per archetype; today act1_cathedral_catacombs has level 11 and no life floor
- [ ] #2 data only (admission.json + internal/admit tests): no code, knob, quest gate level, antidote field, Andariel gate or andarielGateFromPlan flip (slgate-none stays); go test -p 1 ./internal/admit ./internal/plandata pass
- [ ] #3 Live check: earned Sorceress Nova arm, zero writes after start: deaths per leg (Cathedral, Barracks, Jail, Catacombs 1-4) by clvl and life fall against the 2026-12-18 lab table (live check)
<!-- AC:END -->
