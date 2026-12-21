---
id: TASK-74964
title: >-
  forkmap: map every fork patch against the maintainer's direction (conflicts,
  fits, lab-only) and the rebase conflicts
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T16:51:00Z'
updated_date: '2026-12-17T17:20:00Z'
labels:
  - docs
  - research
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68970000
card: "forkmap"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/forkmap
lane: now
verified: "offline"
result: "Doc docs/research/priorart/fork-patch-direction-map.md: 173 fork commits over base 4fae3e750 grouped into A (3 conflicts: lockstep clock, combat journal, input/item verbs), B (6 fits, mostly merged upstream) and C (10 lab-only); upstream main has no scenario runner and no devctl CMake option, only the World-tick determinism test and a session game clock; 2,390 commits behind, 3-way merge conflicts in 6 files / 9 hunks; order: merge main in, then re-home lockstep first. Not verified live (read-only git and gh GET, no build). | Closed Done offline 2026-12-20 (bclean-verify8): docs/research/finding card: its output is the named doc or probe, nothing runs live (verify-matrix 2026-12-17 class X/D)"
evidence: "git rev-list --count, git cherry, git diff --shortstat, git merge-tree --write-tree (tip and every tenth prefix), git grep on upstream/main, gh api GET (compare, issues/855, pulls); nothing in the fork changed | closing basis: docs/research/finding card: its output is the named doc or probe, nothing runs live; tests/commits as listed above, not re-run in the cleanup"
owns:
  - "docs/research/priorart/fork-patch-direction-map.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner go 2026-12-17, read-only fork-patch mapping. Done when: doc on branch; no fork changes.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every fork patch classified A conflicts / B fits / C lab-only with files, size, lab dependency, re-home effort; scenario runner / World-tick clock on upstream main checked
- [x] #2 fork base distance and rebase conflicts from a scratch dry run; recommended order (rebase first, then which A patch to re-home first)
<!-- AC:END -->
