---
id: TASK-10501
title: 'sliceab3: clock check and 36-seed Paladin slice A/B'
status: Done
assignee:
  - live-agent
created_date: '2026-12-07T19:42:00Z'
updated_date: '2026-12-10T13:36:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: low
ordinal: 6615000
card: "sliceab3"
no_milestone: "follow-up of the sliceab probe, no initiative"
branch: agent/sliceab3
lane: next
verified: U
result: "docs/probes/slice-ab2-2026-12-07.md: clock check (arena 20 min and Andariel 12 min script timeout are game time, the 16 min wall net is never reached, B misses are not a budget artifact; a portal-return failure after a chicken hits both arms) and 24 more Paladin seeds per arm (9730-9753, pooled 32 of 36 vs 32 of 36, no difference). Run on the M4, label Unverified, not verified on the game host."
controls: "free: status-only close of a card whose work merged earlier; nothing measured here"
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/probes/slice-ab2-2026-12-07.md"
  - "data/seeds/heldout.d/sliceab2.json"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the slice A/B left a 2 seed Paladin gap. Done when: the doc reports the clock check and the pooled kills.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 clock check of the boss path budgets
- [x] #2 24 more Paladin seeds per arm run and pooled with the first 12
<!-- AC:END -->
