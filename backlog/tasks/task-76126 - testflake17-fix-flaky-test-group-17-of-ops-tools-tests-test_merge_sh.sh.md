---
id: TASK-76126
title: 'testflake17: fix flaky test group 17 of ops tools/tests/test_merge_sh.sh'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T23:39:00Z'
labels:
  - ops
  - bug
  - lane-ops
dependencies: []
priority: low
ordinal: 69505000
card: "testflake17"
serves: "infra"
no_milestone: "tooling improvements 2026-12-28"
branch: agent/testflake17
lane: later
verified: U
owns:
  - "backlog/tasks/"
exclusive: []
contracts: []
result: "Likely root cause (by code reading, flake not reproduced): merge.sh tmp guard (MERGE_TMP_MIN_GB default 3 GB free on /tmp) exits 8 and runs the real tmpjanitor when the shared tmpfs runs low under load; test now hermetic (MERGE_TMP_MIN_GB=0, MERGE_TMP_DIR scratch, worker env pinned). Ops repo commit d8347f2cc on agent/testflake17-ops, hand merge by owner. Not a game change."
evidence: "tools/tests/test_merge_sh.sh with the fix, all 103 ok and 0 FAIL each, box load average 45 to 60: 1 solo run with hostile env MERGE_TMP_MIN_GB=9999; 3 concurrent copies; 8 more as 2 rounds of 4 concurrent copies plus 3 CPU burners (agentrun.sh); 12 runs total as reported by the worker. Re-checked by lane lead: 4 concurrent copies with hostile env MERGE_TMP_MIN_GB=9999 on the ops branch tip d8347f2cc, each 103 passed 0 failed. The original 3 FAIL was never reproduced; root cause is by code reading."
updated_date: '2026-12-29 15:26'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Problem (2026-12-28): group 17 of tools/tests/test_merge_sh.sh in the ops repo passes alone but gave 3 FAIL in a second run under load: docs-only exit, C++ full path, shell-only skip text. Fix: find the load or ordering dependence (shared temp state, timing, ports) and make it deterministic. Done proves: 10 consecutive runs under artificial load pass. Code lives in the PRIVATE ops repo (~/code/d2lod-ops); it merges there by the owner as a hand merge, like earlier ops cards (TASK-75895 labscope, TASK-76027 redimpl). The public card only tracks it (owns backlog/tasks/).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Root cause of the group 17 flake identified and fixed (ops repo)
- [x] #2 10 consecutive runs under load pass
<!-- AC:END -->
