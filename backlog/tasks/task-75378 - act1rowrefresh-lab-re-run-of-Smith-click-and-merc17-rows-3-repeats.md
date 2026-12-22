---
id: TASK-75378
title: 'act1rowrefresh: lab re-run of Smith click and merc17 rows, 3 repeats'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-22T14:59:00Z'
labels:
  - ops
  - drill
  - lane-lab
milestone: m-22
dependencies: []
priority: medium
ordinal: 69229000
card: "act1rowrefresh"
branch: agent/act1docs
lane: next
epic: epic-act1
verify: live
verified: not run (card for the lab lane)
result: "not started: card filed for the lab lane to run (3 repeats each, current engine)."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "both rows read GREEN 2 of 3 on the current engine"
controls: TODO
owns:
  - "data/stepgrounds/verdicts/step.act1.json"
  - "data/stepgrounds/verdicts/drill.tools.json"
exclusive: []
contracts: []
evidence: card only; lab lane runs it
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 step.act1.smith.stand_click_pickup re-run 3 repeats on the current engine, verdict file committed
- [ ] #2 drill.tools.merc17 re-run 3 repeats on the current engine, verdict file committed; if RED a fix card is filed with the log
- [ ] #3 Live check: both rows read GREEN 2 of 3 on the current engine (live check)
<!-- AC:END -->
