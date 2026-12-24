---
id: TASK-75721
title: >-
  pr3pack: ladder PR3 evidence pack (d2d.statehash/1, wider state hash and event
  lines)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T03:52:00Z'
updated_date: '2026-12-24T04:37:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69349000
card: "pr3pack"
no_milestone: "decomp lane doc pack, outside the coordinator queue"
branch: agent/pr3pack
lane: next
verified: U
owns:
  - "docs/research/pr-ladder3-statehash-evidence-pack.md"
exclusive: []
contracts: []
result: "Fork branch ladder3-statehash (one commit 7e4666910 on upstream main 4c5eb09ce) is on the private remote only; test_state_hash 548 mutation cases 0 failures, two-run and 3 rounds of five-process equal; pack written, PROOF incomplete (verifier, pr_guard, full ctest not run). Not verified live (no game); unposted."
evidence: "docs/research/pr-ladder3-statehash-evidence-pack.md: ./test_state_hash, ./test_state_hash_procs x3, ./test_world_determinism in build-l3 (GCC Release, nice 19); git ls-remote of the private remote for ladder3-statehash = 7e46669108f3952dbab9f24d8d6a350307794ba0"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Ladder PR3 of docs/research/upstream-1-5-scenario-runner-plan.md. One claim: d2d.statehash/1. Unposted; nothing goes to GitHub.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Fork branch ladder3-statehash on upstream main 4c5eb09ce, pushed to the private remote only
- [x] #2 Library, mutation test (548 cases), two-run and five-process tests run; numbers in the pack
- [x] #3 Pack with PR body draft, Limits and proof table; PROOF stays incomplete until the Opus verifier
<!-- AC:END -->
