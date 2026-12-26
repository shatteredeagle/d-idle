---
id: TASK-75898
title: >-
  snapkeep: the andyrecert wrapper keeps milestone snapshots and promotes Earned
  ones at the end
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T14:52:00Z'
updated_date: '2026-12-26T16:57:00Z'
labels:
  - ops
  - chore
  - lane-lab
dependencies: []
priority: high
ordinal: 69407000
card: "snapkeep"
no_milestone: "lab redesign stage 1"
branch: agent/snapkeep
lane: next
verified: U
partial: true
partial_reason: "box 2 needs one live night: the corpus holds an Earned save per class and milestone an arm reached"
result: "andyrecert.sh keep_snaps: snaps move to a pool ($ANDY_SNAP_POOL, default ~/.cache/andyrecert-snaps/<arm>/snaps) at arm end; a judged run (rc 0 or 3 with results.json, not capped, stalled, ttl or void) promotes up to five (one per milestone, key <cls3>-earned-<milestone>-<seed>) through d2splits promote -ledger; offline test with a fake promote command passes; not verified live (needs a live night)"
evidence: "bash tools/provingground/andyrecert_drain_test.sh: all ok (snaps kept, judged run promotes, unjudged and killed runs do not, refused promote logged)"
owns:
  - "tools/provingground/andyrecert.sh"
  - "tools/provingground/andyrecert_drain_test.sh"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
D.2 row snapkeep, C.2 step 6; today the wrapper deletes the snapshots when the arm ends so Earned saves are lost (6807 lost).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 andyrecert.sh stops deleting snaps at arm end (andyrecert.sh:194), keeps them in a pool and runs d2splits promote -ledger for Earned arms, GREEN or RED, up to five saves per hero
- [ ] #2 after one night the hero corpus holds an Earned save for every class and milestone an arm reached; test covers a stopped (not judged) arm refused as Earned
<!-- AC:END -->
