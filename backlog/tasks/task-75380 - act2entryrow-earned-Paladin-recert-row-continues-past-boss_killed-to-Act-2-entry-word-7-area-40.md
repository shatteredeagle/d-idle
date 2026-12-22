---
id: TASK-75380
title: 'act2entryrow: earned Paladin recert row continues past boss_killed to Act 2 entry (word 7, area 40)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T15:05:00Z'
labels:
  - bot
  - drill
  - lane-lab
dependencies: []
priority: medium
ordinal: 69228000
card: "act2entryrow"
no_milestone: "worker card: no initiative milestone fits the branch prefix"
branch: agent/act2entry
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "an earned Paladin run shows the Act 2 entry assert GREEN with writes after start: 0"
controls: TODO
owns:
  - "tools/provingground/scenarios/levelfresh.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: no earned row records Act 2 entry (rows stop at boss_killed + 90 s), so epic box 3 of TASK-936 cannot tick (docs/probes/act1-plan-2026-12-22.md; data/questboard/act1-earned.json needed_assert, card TASK-75376). Done when: the row asserts it and an earned run proves it. Coordinator briefs the worker; the scenario row is lab/commons: set the real owns path (python3 -I tools/lanes/check.py --lane-of <path>) before work starts.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 the earned Paladin row (level.fresh-andariel-b-recert) keeps running after boss_killed and asserts quest word 7 and area 40 (Act 2 entry), zero writes after start
- [ ] #2 Live check: an earned Paladin run shows the Act 2 entry assert GREEN with writes after start: 0 (live check)
<!-- AC:END -->
