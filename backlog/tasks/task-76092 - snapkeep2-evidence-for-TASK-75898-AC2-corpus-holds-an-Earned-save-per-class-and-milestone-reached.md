---
id: TASK-76092
title: 'snapkeep2: evidence for TASK-75898 AC2 (corpus holds an Earned save per class and milestone reached)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-28T20:07:00Z'
labels:
  - docs
  - probe
  - lane-lab
milestone: m-23
dependencies: []
priority: medium
ordinal: 69488000
card: "snapkeep2"
serves: "evidence"
branch: agent/snapkeep2
lane: next
verified: offline
controls: 'free: read-only analysis'
partial: true
partial_reason: "AC 2 of TASK-75898 is partly met: corpus holds Earned saves for all 7 classes, but Druid has no before-andariel save and several milestones reached have fewer saves than arms; see the probe"
result: "merged, offline deliverable on main, no open box; closed by board-drift-1229d after a git check of the merge. Earlier result: docs/probes/snapkeep-corpus-2026-12-28.md: class x milestone table, gaps listed, drain test all ok (stopped arm not promoted), verdict AC2 partly met; read-only, not a live run"
evidence: "merge 4eaecf4890 on origin/main changed files under the card owns (git diff --name-only 4eaecf4890^1 4eaecf4890); drift.py code D before; board-drift-1229d"
owns:
  - "docs/probes/snapkeep-corpus-2026-12-28.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/probes/snapkeep-corpus-2026-12-28.md: table of Earned saves in the hero corpus per class and milestone reached by the G1 arms, andyrecert_drain_test.sh result (stopped arm refused as Earned), verdict on AC2 of TASK-75898
<!-- AC:END -->
