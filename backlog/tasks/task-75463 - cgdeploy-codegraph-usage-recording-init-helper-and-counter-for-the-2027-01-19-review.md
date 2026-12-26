---
id: TASK-75463
title: 'cgdeploy: codegraph usage recording, init helper and counter for the 2027-01-19 review'
status: Deferred
assignee:
  - credit-runner
created_date: '2026-12-22T22:56:00Z'
labels:
  - ops
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69248000
card: "cgdeploy"
no_milestone: "owner decision 2026-12-22: keep codegraph as optional helper (TASK-75419), deploy for usage data"
branch: agent/cgdeploy
lane: parked
lane_note: "owner 2026-12-26 (popup): never closable by oracle or arm, left Verify; process: reopen when the observed practice (the next worker cards or queue adds named in live_check) shows the line in the queue log"
verify: live
verified: offline
result: init helper, counter and doc lines merged, offline shell tests pass; not verified live
live_check: "a lane lead runs tools/codegraph-init.sh in its worktree, uses codegraph on a real card and tools/codegraph-count.sh reports the line"
started: 2026-12-22
owns:
  - "docs/agents/brief-template.md"
  - "docs/agents/codegraph.md"
  - "tools/codegraph-init.sh"
  - "tools/codegraph-init_test.sh"
  - "tools/codegraph-count.sh"
  - "tools/codegraph-count_test.sh"
exclusive: []
contracts: []
evidence: "bash tools/codegraph-init_test.sh; bash tools/codegraph-count_test.sh; merge 307ef90c37 of agent/cgdeploy on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/agents/brief-template.md and docs/agents/codegraph.md carry the line: a lead/worker that used codegraph writes 'codegraph: <query> -> <answer> -> matched grep? y/n' in its card result or report
- [x] #2 tools/codegraph-init.sh runs codegraph-d2 init at nice 19, skips when load1 >= 40 or free disk < 10 GB, says how much it indexed; shell test with fake load and df
- [x] #3 tools/codegraph-count.sh greps backlog/tasks and docs/probes for the lines and prints counts (total, matched y, matched n); shell test
- [x] #4 docs/agents/codegraph.md status line updated: owner keep decision 2026-12-22, review-by 2027-01-19
- [ ] #5 Live check: a lane lead runs tools/codegraph-init.sh in its worktree, uses codegraph on a real card and tools/codegraph-count.sh reports the line (live check)
<!-- AC:END -->
