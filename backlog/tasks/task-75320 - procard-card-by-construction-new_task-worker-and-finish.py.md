---
id: TASK-75320
title: 'procard: card by construction, new_task --worker and finish.py'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-21T18:44:00Z'
labels:
  - ops
  - chore
  - lane-ops
milestone: m-10
dependencies: []
priority: medium
ordinal: 69192000
card: "procard"
branch: agent/procard
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "the next 5 worker cards created with --worker and closed with finish.py pass cardstate strict with no hand edit of result, evidence, verified or boxes"
owns:
  - "tools/backlog/new_task.py"
  - "tools/backlog/finish.py"
  - "tools/backlog/test_finish.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: R1 #7, the hand edits of result/evidence/boxes/partial fail cardstate and the hygiene ratchet most often. Done when: the tools write what check.py and cardstate already demand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 new_task.py --worker writes branch, verify live, one live-check box, live_check, partial and a standard result
- [ ] #2 finish.py fills result/evidence/verified, ticks non-live boxes only, runs cardstate strict
- [ ] #3 tests: worker card passes check and cardstate after finish; all-ticked-no-live refused; live box never ticked; non-worker card unchanged
- [ ] #4 docs/backlog-howto.md For agents names the three commands
- [ ] #5 Live check: the next 5 worker cards created with --worker and closed with finish.py pass cardstate strict with no hand edit of result, evidence, verified or boxes (live check)
<!-- AC:END -->
