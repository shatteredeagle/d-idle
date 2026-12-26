---
id: TASK-75320
title: 'procard: card by construction, new_task --worker and finish.py'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-21T18:44:00Z'
updated_date: '2026-12-21T19:40:00Z'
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
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: new_task.py --worker and finish.py written with tests; verified offline (tests), not live; the live box stays open.
live_check: "the next 5 worker cards created with --worker and closed with finish.py pass cardstate strict with no hand edit of result, evidence, verified or boxes"
owns:
  - "tools/backlog/new_task.py"
  - "tools/backlog/finish.py"
  - "tools/backlog/test_finish.py"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
evidence: "python3 -I tools/backlog/test_finish.py, test_new_task.py, test_cardstate.py: ok"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: R1 #7, the hand edits of result/evidence/boxes/partial fail cardstate and the hygiene ratchet most often. Done when: the tools write what check.py and cardstate already demand.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 new_task.py --worker writes branch, verify live, one live-check box, live_check, partial and a standard result
- [x] #2 finish.py fills result/evidence/verified, ticks non-live boxes only, runs cardstate strict
- [x] #3 tests: worker card passes check and cardstate after finish; all-ticked-no-live refused; live box never ticked; non-worker card unchanged
- [x] #4 docs/backlog-howto.md For agents names the three commands
- [ ] #5 Live check: the next 5 worker cards created with --worker and closed with finish.py pass cardstate strict with no hand edit of result, evidence, verified or boxes (live check)
<!-- AC:END -->
