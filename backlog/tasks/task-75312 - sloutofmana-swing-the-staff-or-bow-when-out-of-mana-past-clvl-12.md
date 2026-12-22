---
id: TASK-75312
title: 'sloutofmana: swing the staff or bow when out of mana past clvl 12'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:12:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies:
  - TASK-75310
priority: low
size: S
ordinal: 69184000
card: "sloutofmana"
no_milestone: "SoloLeveling alignment (owner decisions 2026-12-21)"
branch: agent/board-1221k
lane: next
verified: U
result: "not started: card only"
partial: true
partial_reason: 'card filed, work not started'
live_check: "lane-lab: paired arm after the mana arm group reads (one change per arm group)."
owns:
  - "internal/env/tuning_resource.go"
  - "internal/combat/classdata/earlyrules.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/sololeveling-synthesis-2026-12-21.md rank 18; row ids below are from the seven audit docs `docs/probes/sololeveling-rowbyrow-<class>-2026-12-21.md`. Tags: V read in the audit, S secondary, U unverified; nothing here ran.

SoloLeveling vs ours: SoloLeveling attacks with the basic attack when mana is out (SORC and NEC `idleBasic` rule, `Attack.js`); ours backs off to idle after clvl 12 when no mana potion is in the belt (R1: 107 to 185 out-of-mana back-offs per game hour). Set `idleBasicClvl` 28 for caster class rows and drop the 'no mana potion in belt' condition. Existing knob, class row only (freeze rule 3).

Metric: out-of-mana back-offs per game hour, game minutes to clvl 16; same pin.

Lever freeze (R3 5.5, owner 2026-12-20): no new knob; data rows and code changes only; one behaviour change per arm group; no default flip without a reading on the new panel.

Behaviour change: the test runs against two builds (the default Sorceress and one other class), per AGENTS.md build flexibility; builds are data (profile or class rows), no class check in Go.

Review line: 2027-01-04 (14 days after filing): read the metric; if it did not move, revert the row or fold it into a constant.

Worker notes: Files: `internal/env/tuning_resource.go` (knob default stays; do not add a knob), `internal/combat/classdata/earlyrules.json`. Dependency TASK-75310 (one change per arm group: merge after the mana arm group reads).

Done when: the tests above pass and `go vet` of the three packages is clean; the paired arm is the live box.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 `go test -count=1 -p 1 ./internal/env ./internal/resource ./internal/combat` passes with `idleBasicClvl` 28 (default 12, internal/resource/tuning.go:101, `d.IdleBasicClvl`; set in the caster class rows of `internal/combat/classdata/earlyrules.json`) and the 'no mana potion in belt' condition dropped for those rows: a test with an out-of-mana Sorceress at clvl 20 holding a mana potion chooses the basic attack, and with the potion AND mana it casts.
- [ ] #2 The same test for a melee class row shows no change (class row only, no new knob, freeze rule 3).
- [ ] #3 Live check (lane-lab): paired arm after the mana arm group reads (one change per arm group).
<!-- AC:END -->
