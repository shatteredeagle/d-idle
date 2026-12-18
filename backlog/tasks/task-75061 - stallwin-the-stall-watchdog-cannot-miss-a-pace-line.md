---
id: TASK-75061
title: 'stallwin: the stall watchdog cannot miss a pace line'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-18T14:59:00Z'
updated_date: '2026-12-18T16:18:00Z'
labels:
  - bot
  - bug
  - lane-lab
milestone: m-23
dependencies: []
priority: high
ordinal: 69014000
card: "stallwin"
branch: agent/stallwin
lane: now
verified: U
owns:
  - "tools/provingground/stallwatch.sh"
  - "tools/provingground/stallwatch_test.sh"
exclusive: []
contracts: []
result: "merged, not verified live: window widens 1 M, 8 M, 64 M; NO-PACE count in state line 2 and RUN.txt after 10 polls"
evidence: "bash tools/provingground/stallwatch_test.sh: all ok (2.5 M gap frozen returns 75, NO-PACE at poll 10, 2 G poll by ratio)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fblab-2026-12-18.md (review E, branch agent/fblab). Finding 2 (V): stallwatch.sh:12 reads tail -c 400000, but 0.7-1.3 MB is written between pace lines, so 35-52% of polls see no pace line and pass silently: a frozen run can go unnoticed. Acceptance: (1) the window is at least 8 M or the search runs backwards to the first pace line; (2) a test log with 2.5 M between pace lines and a frozen value returns 75; (3) a bot.log that grew since the last poll with no pace line found is counted in the state file and reported as NO-PACE in RUN.txt after 10 polls (not a kill); (4) one poll on a 2 G file takes under 1 s (ratio test, no wall ceiling).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 window or backward search, frozen-run test returns 75, NO-PACE count, poll on 2 G file under 1 s by ratio
<!-- AC:END -->
