---
id: TASK-75536
title: 'gsarmlog: a per-decision gear score log line with both scores (weights and derived) and gear_score as an int in the run record'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T11:01:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69294000
card: "gsarmlog"
no_milestone: "tooling gap of the gswire study, for gsarm 75505"
branch: agent/gsderivecards
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "a gsarm arm with leveler.gearScore=2 logs one line per gear decision with both scores and the run record tells arm 1 from arm 2"
started: 2026-12-23
owns:
  - "internal/scenario/runlabel.go"
  - "internal/scenario/runlabel_gearscore_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Source: docs/probes/gswire-study-2026-12-23.md (agent/gswire 6eaf228868, V file:line in the doc). Coordinator order 2026-12-23: the bot lead cuts the card, the coordinator briefs the worker; gswire (TASK-75533) implementation waits for gscombine and amazonrebuybot on main. Owner decision 2026-12-23: derived gear scores must MATCH SoloLeveling first, diverge only where earned runs show ours does better. The run record field GearScore bool (internal/scenario/runlabel.go:38) cannot tell leveler.gearScore arms 1 and 2 apart. Lane note: internal/scenario is a lab-lane path: the lab lead's worker runs it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 internal/scenario/runlabel.go: gear_score becomes an int (0, 1, 2) in the run record, old records with a bool still parse (true -> 1) and the label logic keeps working; test
- [ ] #2 a per-gear-decision log line with the weights score and the derived score is named (the leveler line lives in internal/leveler/gearscore.go: a bot-lane follow-up card gswire step two adds it; this card only names the field and fixes the record)
- [ ] #3 Live check: a gsarm arm with leveler.gearScore=2 logs one line per gear decision with both scores and the run record tells arm 1 from arm 2 (live check)
<!-- AC:END -->
