---
id: TASK-74964
title: 'forkmap: map every fork patch against the maintainer''s direction (conflicts, fits, lab-only) and the rebase conflicts'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-17T16:51:00Z'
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
verified: U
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
- [ ] #1 every fork patch classified A conflicts / B fits / C lab-only with files, size, lab dependency, re-home effort; scenario runner / World-tick clock on upstream main checked
- [ ] #2 fork base distance and rebase conflicts from a scratch dry run; recommended order (rebase first, then which A patch to re-home first)
<!-- AC:END -->
