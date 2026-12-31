---
id: TASK-9504
title: 'sliceab: A/B of the boss slice cadence fix (#2376) on Andariel kill rates'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T18:22:00Z'
labels:
  - bot
  - d2d-measure
  - lane-lab
dependencies: []
priority: medium
ordinal: 6613000
card: "sliceab"
no_milestone: "follows gameclock probe"
branch: agent/sliceab
lane: next
verified: U
controls: "free: this card never ran; the measured runs and their controls are on TASK-9902 and TASK-10501"
evidence: "docs/probes/slice-ab2-2026-12-07.md (TASK-10501 Done)"
partial: true
partial_reason: "closed Done by the 2026-12-20 backlog cleanup on the evidence recorded in result: and evidence:; the unticked acceptance boxes were not individually verified"
owns:
  - "docs/probes/slice-ab-2026-12-07.md"
  - "data/seeds/heldout.d/sliceab.json"
result: "obsolete: the A/B was run by the follow-ups TASK-9902 (sliceab2, Sorceress 12/12 vs 12/12, Paladin 11/12 vs 9/12) and TASK-10501 (sliceab3, pooled Paladin 32 of 36 vs 32 of 36, no difference), docs/probes/slice-ab-2026-12-07.md and slice-ab2-2026-12-07.md. This card itself ran nothing (disk full). Closed by backlog cleanup 2026-12-20."
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: does game-time boss slicing (gameclock) change Andariel kill rates. Done when: A vs B per class reported.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Seeds registered and arms A (aea09fcd3) and B (dc731ef37) run on one Mac host (obsolete: the A/B was run by the follow-ups TASK-9902 (sliceab2, Sorceress 12/12 vs 12/12, Paladin 11/12 vs 9/12) and TASK-10501 (sliceab3, pooled Paladin 32 of 36 vs 32 of 36, no difference), docs/probes/slice-ab-2026-12-07.md and ...)
- [x] #2 Kills of 12 per class and arm with Wilson intervals in the probe doc (obsolete: the A/B was run by the follow-ups TASK-9902 (sliceab2, Sorceress 12/12 vs 12/12, Paladin 11/12 vs 9/12) and TASK-10501 (sliceab3, pooled Paladin 32 of 36 vs 32 of 36, no difference), docs/probes/slice-ab-2026-12-07.md and ...)
<!-- AC:END -->
