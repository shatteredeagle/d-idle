---
id: TASK-9902
title: 'sliceab2: rerun of the slice A/B on the M4 (TASK-9504 follow-up)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-07T19:03:00Z'
updated_date: '2026-12-10T13:38:00Z'
labels:
  - docs
  - d2d-measure
dependencies: []
priority: medium
ordinal: 6614000
card: "sliceab2"
no_milestone: "follows sliceab"
branch: agent/sliceab2
lane: next
result: "RUN on the M4 2026-12-07, arena direction evidence only (Unverified, writes after start 0 on every run, not verified live as official). Sorceress 12/12 vs 12/12; Paladin A 11/12 vs B 9/12 (seed 9905 VOID in both arms, map cut off); Sorceress B 1.6x slower per kill; no difference beyond noise claimed. Details in docs/probes/slice-ab-2026-12-07.md."
verified: U
controls: "free: status-only close of a card whose work merged earlier; nothing measured here"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/probes/slice-ab-2026-12-07.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 A and B arms run on the M4 with registered seeds; kills of 12 with Wilson intervals in the probe doc
<!-- AC:END -->
