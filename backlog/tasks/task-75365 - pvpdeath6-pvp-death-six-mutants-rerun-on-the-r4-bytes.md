---
id: TASK-75365
title: 'pvpdeath6: pvp-death six mutants rerun on the r4 bytes'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T14:02:00Z'
updated_date: '2026-12-22T17:03:00Z'
labels:
  - docs
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69212000
card: "pvpdeath6"
no_milestone: "decomp lane card"
branch: agent/pvpdeath6
lane: next
verified: U
result: "six mutants mA..mF all abort the pins on the r4 bytes (counts equal phase 2), claim 0 seeds 1 and 7 = 0, pr_guard 0/0, ctest passed; PROOF complete; V run in the emulator, not verified live"
evidence: "docs/research/pr-pvp-death-penalty-evidence-pack.md phase 6"
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
  - "docs/upstream/bodies/pvp-death-penalty-body.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 six mutants mA..mF run on fid/pvp-death-exp-r4 bytes, each aborts the pins
- [x] #2 claim 0 and pr_guard rerun on the r4 bytes
- [x] #3 pack updated, PROOF verdict stated
<!-- AC:END -->
