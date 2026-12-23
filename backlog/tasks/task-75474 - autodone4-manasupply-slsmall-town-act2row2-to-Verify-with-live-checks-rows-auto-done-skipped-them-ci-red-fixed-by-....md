---
id: TASK-75474
title: >-
  autodone4: manasupply, slsmall-town, act2row2 to Verify with live-checks rows
  (auto-done skipped them: ci 'red (fixed by ...)')
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T23:45:00Z'
updated_date: '2026-12-23T00:22:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69251000
card: "autodone4"
no_milestone: "coordinator 2026-12-22: 4020 batch auto-done never fired"
branch: agent/autodone4
lane: next
verify: live
verified: offline
result: "TASK-75319, 75351 and 75433 (merged, live box open) set Proposed to Verify with one docs/live-checks.md row each; TASK-75428 (only a live box, nothing ticked) also set to Verify with a row (coordinator 18:45). Cause: their merge heads went red and were fixed forward (queue ci 'red (fixed by 34f10084b)') and mergeq _ci_green does not count that by design (test_superseded_counts_as_green_for_auto_done), so auto-done never ran. Not verified live."
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "hygiene.py verify_all_ticked unchanged and the three cards show Verify on the board"
started: 2026-12-22
owns:
  - "backlog/tasks/"
  - "docs/live-checks.md"
exclusive: []
contracts: []
evidence: queue.jsonl ids 4020/4025/4026/4030 result.ci 'red (fixed by 34f10084b)', auto_done None; tools/backlog/check.py clean
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TASK-75319, 75351, 75433 (merged, live box open, not verified live) are Verify with one docs/live-checks.md row each; TASK-75428 (only a live box, 0 ticked) stays as auto-done leaves it; cause recorded: mergeq _ci_green does not accept ci 'red (fixed by ...)' by design (test_superseded_counts_as_green_for_auto_done)
- [ ] #2 Live check: hygiene.py verify_all_ticked unchanged and the three cards show Verify on the board (live check)
<!-- AC:END -->
