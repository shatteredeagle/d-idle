---
id: TASK-75548
title: 'darkonecrowd: outer clear with the kite on at the Catacombs lair door'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T13:01:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
dependencies:
  - TASK-75543
priority: medium
ordinal: 69301000
card: "darkonecrowd"
no_milestone: "follow-up cards of the amazonboss2 study (TASK-75542)"
branch: agent/amazoncards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Amazon arm has fewer Catacombs 4 door deaths than the 9 of seed 6212"
started: 2026-12-23
owns:
  - "internal/boss/encounters.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: docs/probes/amazonboss2-cause-2026-12-23.md finding 4 (9 of 15 deaths at board-run ends in Catacombs 4, Dark One 7). Crowd fields in the Amazon row; tested against two classes. Same file as amazonrowline: do after it, alone if the hash moves.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Amazon row crowd fields changed with evidence_ref; tests on two classes
- [ ] #2 config_hash effect stated
- [ ] #3 Live check: an earned Amazon arm has fewer Catacombs 4 door deaths than the 9 of seed 6212 (live check)
<!-- AC:END -->
