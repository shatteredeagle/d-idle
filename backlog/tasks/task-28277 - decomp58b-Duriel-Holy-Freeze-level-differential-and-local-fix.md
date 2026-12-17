---
id: TASK-28277
title: 'decomp58b: Duriel Holy Freeze level, behavioural differential and local fix'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-10T15:30:00Z'
updated_date: '2026-12-10T15:30:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 28277000
card: "decomp58b"
branch: agent/decomp58b
lane: next
verified: offline
controls: "free: docs and a private fork branch; unit test on real tables, no game run"
result: "Built the differential for decomp58 D1: fork test_duriel_aura_level runs d2d's real Duriel think; 3 of 3 difficulties differ before (aura level 5/5/6), 0 after the one-line fix (1/4/8 = game.exe FUN_005701b0 stat 0x15f, V run by decomp58). Fork branch didle/duriel-hf-level 97f17f906 pushed to the private remote. PR candidate pending independent verifier, rebase onto upstream main, and owner go; nothing posted. Offline, not verified live."
owns:
  - "docs/research/decomp58b-duriel-hf-differential-2026-12-10.md"
  - "docs/upstream/drafts/duriel-hf-level.md"
  - "tools/emu/d58b_*"
exclusive:
  - "fork-branch:didle/duriel-hf-level"
contracts: []
evidence: "merged on origin/main, commit 95cea1d87 (Merge agent/decomp58b: Merge branch 'main' into 28277); closed by the stale-claim sweep, nothing re-run"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: decomp58 found D1 (Duriel aura level) but had no differential. Done when: a before/after run on d2d's real think matches game.exe's 1/4/8 and the draft text is in the repo.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fork test and one-line fix, before 3 of 3 differ, after 0, pushed to the private fork remote
- [x] #2 trace doc and PR draft text in the repo, nothing posted
<!-- AC:END -->
