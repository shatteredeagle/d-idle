---
id: TASK-75217
title: 'necroband: ratchet test, plan attack equals profile band for all 12 Necromancer tables, fix the summoner bands'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:16:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
milestone: m-14
dependencies: []
priority: medium
ordinal: 69130000
card: "necroband"
branch: agent/board-1220h
lane: next
ship: on
evidence: go test -count=1 -p 1 ./internal/combat ./internal/agency -run NecroBand
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/combat/necroband_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-necromancer-2026-12-20.md card 4 (V: plan-versus-profile disagreement, the planner shadow agree=false shape, on the summoner). Add a Corpse Explosion or corpse band, or lower main_attack to Teeth; the ratchet test covers every Necromancer table so the next table cannot drift.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: for each of the 12 Necromancer tables the plan attack at clvl 1-30 equals the profile band (ratchet, known exceptions listed in the test)
- [ ] #2 Two-build test: Necromancer bonespear and summoner plus the Sorceress
- [ ] #3 LIVE (U): planner shadow agree line true from clvl 15 in the earned run
<!-- AC:END -->
