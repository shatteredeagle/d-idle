---
id: TASK-75102
title: 'tapgate: the stand-in player re-taps start andariel only after a level-up, a filled body slot or a living merc'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T00:42:00Z'
labels:
  - bot
  - bot-fix
  - lane-lab
milestone: m-22
dependencies: []
priority: high
ordinal: 69031000
card: "tapgate"
branch: agent/tapgate
lane: next
verified: U
owns:
  - "cmd/d2scenario/tap.go"
  - "cmd/d2scenario/tap_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/andariel-retry-2026-12-18.md (card andyretry, branch agent/andyretry, lane-bot analysis of the guard-mode arms, seed 6187): the Andariel retry loop is the SCENARIO HARNESS, not the bot. cmd/d2scenario/tap.go (the stand-in player) re-taps 'start andariel': GB had 15 'tap start andariel' lines; start taps skip the act gate, so the hero is sent in at clvl 11-17 although the Sorceress gate wants 18; the tapper re-arms after a level-up OR after 3600 virtual seconds (tap.go:206-237), so at the same clvl it just taps again (3 portal trips inside each start); Andariel is still at 95% or more life in 21 of 33 retreats (GB), 35 of 47 (GC), 10 of 14 (GA): 0 kills in 86 visits over the three arms (22 at clvl 18) against 2 kills in 8 visits in the controls. Change (lab lane, scenario data/harness, NOT bot code): re-tap a stopped boss chunk only after a level-up, a filled body slot or a living merc, not on the bare 3600 s re-arm; do not tap Start while the act gate level is unmet when the row's gate is on (rows with the gate at none, owner decision 2026-12-18, are unaffected); keep a hard cap of attempts per hour as a safety. Defaults per row via scenario data so existing recert rows are unchanged unless they opt in; note in the card that changing the tapper changes the arm: it must not change under a running arm; the recert pass rule and seed spending rules stay (docs/probes/andyrecert-runbook.md). Do not change the bot's retreat numbers. Result: merged, not verified live.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 re-tap gated on level-up, filled slot or living merc; start tap respects an active gate; opt-in per row; test with a fake clock
<!-- AC:END -->
