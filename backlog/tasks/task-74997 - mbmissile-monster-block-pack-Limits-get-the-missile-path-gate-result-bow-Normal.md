---
id: TASK-74997
title: >-
  mbmissile: monster-block pack Limits get the missile-path gate result (bow,
  Normal)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-17T22:54:00Z'
updated_date: '2026-12-18T01:32:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68987000
card: "mbmissile"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/mbmissile
lane: now
verified: U
result: "Docs only; nothing on GitHub touched. Pack section 14.5 and the body draft Limits now carry the lab's missile-path gate (sr-next, gate2-mb-r4 d359db441 on gate2-base 02536a4e3): bow GO at Normal with the lab's numbers (first changed state tick 28, first changed block outcome tick 337, pl.unit from 338), Fire Bolt identical, death files unchanged; melee plus bow covered at Normal; the not-covered list updated. All numbers quoted from the lab record (not rerun here)."
evidence: "read of docs/probes/sr-next.md (agent/sr-next) in full; no run by this card"
owns:
  - "docs/research/pr-monster-block-evidence-pack.md"
  - "docs/upstream/bodies/monster-block-body.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: lab result for the missile path (agent/sr-next 5042d3c42, fork gate2-mb-r4 d359db441). Done when: docs updated; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack records the runner missile gate (docs/probes/sr-next.md): bow GO, fire bolt identical, controls identical, what is still not covered
- [x] #2 body draft Limits updated (missile path covered for the bow at Normal); no GitHub edit made, the PR body edit is left to the owner/standing go
<!-- AC:END -->
