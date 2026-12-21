---
id: TASK-75189
title: 'act2slfloors: drop the invented Act 2 level floors in the admission rows to SoloLeveling (none), keep the life and kit floors'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T22:59:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies: []
priority: high
ordinal: 69103000
card: "act2slfloors"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/plandata ./internal/admit ./internal/bot (act2floors_test golden); live: no 'route guard' refusal naming a level floor on an Act 2 row in an earned Paladin run"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/plandata/admission.json"
  - "internal/plandata/act2floors_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act2-code-vs-sololeveling-2026-12-20.md section 9 card 1 and docs/probes/paladin-act2-build-gates-2026-12-20.md D3, D4, D8 (V: SoloLeveling Scripts/ and Globals.js have no Act 2 level floor; our 14/16/18/20/24/28 are U or 'SME EXP'). No measured failure of SoloLeveling behind the removed number. Owner rule 2026-12-08 and 2026-12-20: align with SoloLeveling unless proven bad in our earned run. Drop only the level floors of the Act 2 rows; the life, potion and merc floors stay as the safety. Floors return as a row only where an earned run measures a death (cite the run). Paladin first; the same rows serve other classes later but Act 2 for them stays frozen until the Paladin is green in Act 2.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: the Act 2 admission rows carry no level floor; the golden in act2floors_test.go is regenerated and the diff shows only removed level numbers
- [ ] #2 Unit: View{Paladin clvl 12, life above the row floor, kit ok} MayEnter true for the Sewers and Halls rows; View with life below the floor stays refused. Two-build test: the rule is read as data and asserted on the Paladin and on one other build (the Sorceress sololeveling_sorceress_start), no class check in Go.
- [ ] #3 Comment on each removed floor names the V-source and 'no measured failure of SoloLeveling'
- [ ] #4 LIVE (U): earned Paladin Act 2 run (card act2quests) logs 'route guard' lines only for life or kit floors; any death on a freed row is recorded as the evidence to bring a floor back
<!-- AC:END -->
