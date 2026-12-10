---
id: TASK-25737
title: >-
  dp51rev: independent review of the Fallen Shaman raise-reach claim and draft
  patch (decomp49/decomp51)
status: Done
assignee:
  - credit-runner
created_date: '2026-12-09T16:21:00Z'
updated_date: '2026-12-10T13:37:00Z'
labels:
  - docs
  - readonly
dependencies: []
priority: medium
ordinal: 25617000
card: "dp51rev"
no_milestone: "review of a research card"
branch: agent/dp51rev
lane: next
verified: U
result: "Review done (docs only, not live): claim and one-line near_distance patch correct; game.exe and d2d boundary V run 140/140 and 62/62; fit for a local fork branch and an upstream draft; decomp49 walks wording and any-distance wording need correcting."
evidence: "closed by cardclose 2026-12-10 from docs/research/proposed-cards-triage-2026-12-10.md: every acceptance box ticked or cited merge hash is an ancestor of origin/main (git merge-base --is-ancestor)"
owns:
  - "docs/research/decomp51-review-2026-12-09.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Independent d2-reviewer pass on decomp51 (queued #2579) and decomp49 (#2565). Done when the review doc is merged.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Re-derive the game.exe comparison (units, signedness, column, other gates) from the disassembly
- [x] #2 Check the oracle and the d2d harness for circularity
- [x] #3 List what the patch changes beyond the non-unique Fallen Shaman
- [x] #4 Estimate the effect on Act 1 pack fights and give a verdict on local fork branch and upstream draft
<!-- AC:END -->
