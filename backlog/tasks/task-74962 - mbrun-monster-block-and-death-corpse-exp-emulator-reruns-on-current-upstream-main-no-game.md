---
id: TASK-74962
title: >-
  mbrun: monster-block and death-corpse-exp emulator reruns on current upstream
  main (no game)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:45:00Z'
updated_date: '2026-12-17T18:46:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68968000
card: "mbrun"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbrun
lane: now
verified: U
result: "V run in the emulator, no live game. monster-block r3 (private remote, tip 0d20df75c on upstream main d4533c915): claim 0 of 2,469, parent 228, control 0; mutants m1..m19 with m14 corrected and m18 inconclusive; look pick 21,750 + 21,750 cases 0 differ. death-corpse r2 (tip 9e10b1df6): seeds 1 and 7 claim 0, parent 31,792 / 31,750; mutants d1..d5. Both packs stay PROOF: incomplete (pr_guard 0/0 clean; presubmit --quick has FAILs recorded in the packs; no verifier report, no full ctest, no det hashes)."
evidence: "monster_block.py gen/game/compare, codes, cap, test_monster_block pins; death_penalty.py gen 120000 SEED/game + test_death_penalty --death-penalty (seeds 1, 7); unit_seed_init.py gen/gen-region 20000 7; mutant runners; pr_guard.py; presubmit.py --quick; ctest -R of the three test targets; all on the worker host through agentrun, nice 19"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/research/pr-death-corpse-evidence-pack.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: standing mode; goal is monster-block at PROOF: complete. Done when: packs updated from real runs; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 monsterblock-rebase: P07 rebased on current upstream main in the fork checkout (private remote, same day), differential re-run in the emulator, counts and mutants m1..m19 recorded in the pack; PROOF line updated honestly
- [x] #2 deathcorpse-rebase and monsterblock-look recorded the same way; every number from a run, with the command
<!-- AC:END -->
