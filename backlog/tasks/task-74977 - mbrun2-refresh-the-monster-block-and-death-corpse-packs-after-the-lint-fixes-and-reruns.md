---
id: TASK-74977
title: >-
  mbrun2: refresh the monster-block and death-corpse packs after the lint fixes
  and reruns
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T18:37:00Z'
updated_date: '2026-12-17T19:19:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68972000
card: "mbrun2"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun2
lane: now
verified: U
result: "V run in the emulator, no live game; docs only. Packs refreshed: monster-block r3 tip 7d3516264 and death-corpse r2 tip 11d2bdc82 on the private remote (lint-only commits, no behaviour change); counts rerun and unchanged (2,469 claim 0 / parent 228 / control 0; seeds 1 and 7 claim 0 / parent 31,792 and 31,750; look 21,750 + 21,750 0 differ); pr_guard 0/0 on both; presubmit --quick 1 FAIL each = the gcc test_d2s error, shown to be the same on a clean main d4533c915; ctest targets pass; whole ctest run once on r3: 950 tests, 20 not passing (test_d2s not built, test_mpq a stale tmp file, 18 application tests not built), baseline on main not run (U). Both packs stay PROOF: incomplete."
evidence: "pr_guard.py, presubmit.py --quick on both branches; gcc compile of test_d2s.cpp with the presubmit flags on a clean d4533c915 worktree; monster_block.py gen/game/compare and death_penalty.py gen/game rerun; unit_seed_init.py; ctest -R of three targets; ninja -j6 -k 0 then ctest -j4 on r3; all on the worker host through agentrun, nice 19"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/research/pr-death-corpse-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode; follow-up to mbrun (interim packs landed). Done when: packs refreshed; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 packs show the lint fixes on the fork branches, rerun counts, pr_guard, presubmit --quick and ctest results; the gcc test_d2s error recorded as pre-existing on clean main
- [x] #2 remaining items for PROOF: complete listed with commands (verifier, L6, L7, det hashes, whole ctest)
<!-- AC:END -->
