---
id: TASK-75561
title: 'ladder2: upstream PR2 frame clock source + stepping pack, #855 draft'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T15:51:00Z'
updated_date: '2026-12-23T17:45:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69306000
card: "ladder2"
no_milestone: "decomp lane, outside the coordinator queue"
branch: agent/ladder2b
lane: next
verified: U
owns:
  - "docs/research/pr-ladder2-frame-clock-evidence-pack.md"
exclusive: []
contracts: []
result: 'Fork branch ladder2-frame-clock amended to 524e2d0f0b after the independent Opus verifier (GO WITH FIXES, all fixes applied, report docs/upstream/verifier-ladder2-2026-12-23.md); private forge only, nothing posted. Proof-bar EXCEPTION (owner 2026-12-23): two-run identity + N=5 parallel identical + mutation tests instead of a game.exe differential, so PROOF is complete only under that bar. Not run: whole ctest, presubmit end. Not verified live (offline tests plus a headless d2d with dummy audio).'
evidence: 'docs/research/pr-ladder2-frame-clock-evidence-pack.md section 4; evidence scripts on fork branch ladder2-evidence'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner decision 2026-12-23: proof bar for the 1.5 ladder is two-run identity + N=5 parallel identical runs + mutation tests instead of a game.exe differential.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 private fork branch with the injectable frame clock and 40 ms stepping, pushed to the private remote
- [x] #2 two-run identity, N=5 parallel identity, >=2 mutants, upstream tests, pr_guard, tidy, default-path equivalence run
- [x] #3 evidence pack with the #855 draft comment (not posted)
<!-- AC:END -->
