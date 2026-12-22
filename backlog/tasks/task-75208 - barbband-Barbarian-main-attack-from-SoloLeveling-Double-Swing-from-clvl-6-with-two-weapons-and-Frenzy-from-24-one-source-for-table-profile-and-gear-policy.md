---
id: TASK-75208
title: 'barbband: Barbarian main attack from SoloLeveling, Double Swing from clvl 6 with two weapons and Frenzy from 24, one source for table, profile and gear policy'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T23:13:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-14
dependencies:
  - TASK-75203
priority: high
ordinal: 69121000
card: "barbband"
branch: agent/board-1220h
lane: next
ship: on
evidence: "go test -count=1 -p 1 ./internal/combat ./internal/agency; live: 'cast Double Swing' from clvl 6"
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/combat/classdata/profiles.json"
  - "internal/plandata/build-barbarian_melee_normal30.json"
  - "internal/combat/barbband_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/act1-ready-barbarian-2026-12-20.md check (a) and card 3; owner decision 2026-12-20: follow SoloLeveling, Double Swing from clvl 6 with two weapons, Frenzy from 24, which supersedes the 2026-12-10 decision (shield plus Bash). Align table, profile and the planner shadow to that one rule and add the plan-versus-profile test. The second weapon policy for the leveling hero (docs card barbduals, BA4) is a gear change and stays a separate follow-up; until it lands the band must degrade to Bash with one weapon, with the reason in a log line. Class-specific data lives in the two files named.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Unit: attack skill per clvl equals Double Swing from 6 with two weapons, Frenzy from 24; with one weapon the profile falls back to Bash
- [ ] #2 Two-build test: Barbarian melee table and the Paladin Start table, plan attack equals profile band
- [ ] #3 Planner shadow agree line true at clvl 6, 12, 24
- [ ] #4 LIVE (U): earned Barbarian logs Double Swing casts from clvl 6
<!-- AC:END -->
