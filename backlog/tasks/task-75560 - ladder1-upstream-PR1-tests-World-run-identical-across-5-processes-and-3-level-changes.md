---
id: TASK-75560
title: >-
  ladder1: upstream PR1 tests, World run identical across 5 processes and 3
  level changes
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T15:51:00Z'
updated_date: '2026-12-23T16:28:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69306000
card: "ladder1"
no_milestone: "docs-only pack, fork branch outside this repo"
branch: agent/ladder1b
lane: next
verified: U
result: "Pack and fork branch ready (not verified live, offline tests): PR1 test_world_determinism_procs on fork branch ladder1/determinism-tests tip 3a31159313302ffd001f3ad5c2ad6bd1dfcbd919 (was ec6fec56db) (upstream main 4c5eb09ce); 5 processes + control, 3 mutants killed (one escapes the maintainers in-process test). PROOF-BAR EXCEPTION (owner 2026-12-23): two-run identity + N=5 parallel + mutation tests instead of a game.exe differential for the 1.5 tooling ladder. Verifier (Opus, verifyl1) GO WITH FIXES, fixes applied: fork tip 3a31159313302ffd001f3ad5c2ad6bd1dfcbd919 (amended, owner identity); Windows path untested."
evidence: "cmake+ninja build in the fork worktree; ctest -R test_world_determinism 2 passed; digests.sh x4 rounds one sha; mutrun.sh a b c; pr_guard 0/0; clang-tidy 0; presubmit --quick 0 FAIL"
owns:
  - "docs/research/pr-ladder1-determinism-tests-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Rung 1 of the upstream 1.5 ladder. Proof bar (owner 2026-12-23): two-run identity + N=5 parallel identical runs + mutation tests instead of a game.exe differential.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Tests-only branch on a private fork from upstream main: test_world_determinism_procs (5 processes, 3 level changes)
- [x] #2 At least 2 mutants killed (wall clock, unseeded RNG), commands and outputs in the pack
- [x] #3 Pack written with PROOF status stated honestly and PR body draft
<!-- AC:END -->
