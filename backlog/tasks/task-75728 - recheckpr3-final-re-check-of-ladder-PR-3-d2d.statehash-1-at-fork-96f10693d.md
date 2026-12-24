---
id: TASK-75728
title: 'recheckpr3: final re-check of ladder PR 3 (d2d.statehash/1) at fork 96f10693d'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-24T07:39:00Z'
updated_date: '2026-12-24T07:55:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69353000
card: "recheckpr3"
no_milestone: "decomp lane, outside the coordinator queue"
branch: agent/recheckpr3
lane: next
verified: U
owns:
  - "docs/upstream/recheck-pr3-statehash-2026-12-24.md"
exclusive: []
contracts: []
result: 'verdict INCOMPLETE for ladder PR 3 at fork 96f10693d: no code line changed since ea0a243dc (behaviour-neutral holds), pr_guard 0/0, full ctest 1041 of 1043 (test_mpq, test_outdoor: environment and data failures; base comparison not shown, the earlier run was a branch build); open: 12 members of the nine claimed structs neither hashed nor listed (Monster path_type/path_steps, Hero landing_mark, Missile row/look/sound, Fight hooks and told, Spawning each_unit) plus reached nested-struct gaps (Pet gear, SkillMove, Striker, Loot blessing, ...); pack gates stale; siblings tag names #1238 host code that does not exist. Docs only, not live.'
evidence: 'git diff ea0a243dc 96f10693d (comment lines only); own member-sweep script over 8 headers at 96f10693d (1486 members, per-variable match against state_hash.cpp and the NOT COVERED block); tools/pr_guard.py 4c5eb09ce HEAD in wt-ladder3 (0 FAIL, 0 WARN); night logs step2, step3d, step4-2 read; gh api pulls/1238 files (read-only); doc docs/upstream/recheck-pr3-statehash-2026-12-24.md'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Opus final re-check of fork branch ladder3-statehash 96f10693d and the pack at agent/pr3fix3 5dbcdf380a. Done when the doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Code unchanged since the re-verifier confirmed (diff ea0a243dc..96f10693d)
- [x] #2 H1 sweep of every struct the hash reaches against the hash and the NOT COVERED list, gaps listed exactly
- [x] #3 Body sentences (siblings, World::cues, data-gating) checked; evidence (ctest, presubmit, pr_guard) checked; verdict
<!-- AC:END -->
