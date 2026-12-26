---
id: TASK-75427
title: 'startstamp2: finish.py compares a result''s date with the branch''s first commit and the evidence dates'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T19:09:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: low
ordinal: 69239000
card: "startstamp2"
no_milestone: "follow-up of startstamp (TASK-75410), coordinator 2026-12-22"
branch: agent/startstamp2
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (next lab arm group or worker card) shows the line in its log"
verified: offline
live_check: "next worker card finishes with the new finish.py refusal active"
owns:
  - "tools/backlog/finish.py"
  - "tools/backlog/test_new_task.py"
exclusive: []
contracts: []
result: "finish.py refuses results/evidence dated before started: or the branch's first commit unless --note; offline, not live"
evidence: "python3 -I tools/backlog/test_new_task.py; python3 -I tools/backlog/test_finish.py; merge aa8ef8936e of agent/startstamp2 on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
TASK-75410 only refuses a started: date in the future. This is the stronger reading the coordinator asked for: compare dates of the result and evidence lines against the branch's first commit and started:. Needs TASK-75410 merged first.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 finish.py refuses (exit 2, nothing written) a result or evidence that predates the card's started: date or the first commit of its branch, unless --note is given; test for both cases
- [ ] #2 Live check: next worker card finishes with the new refusal active (live check)
<!-- AC:END -->
