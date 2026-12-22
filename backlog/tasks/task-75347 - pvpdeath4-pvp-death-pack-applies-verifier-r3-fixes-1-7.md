---
id: TASK-75347
title: 'pvpdeath4: pvp-death pack applies verifier r3 fixes 1-7'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-22T05:35:00Z'
updated_date: '2026-12-22T06:07:00Z'
labels:
  - docs
  - upstream-pr
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 69210000
card: "pvpdeath4"
branch: agent/pvpdeath4
lane: next
result: "verifier r3 fixes 1-7 applied: fork fid/pvp-death-exp-r4 (docstring commit ffd5ffccf, private remote), body and pack corrected, fix 6 minimal form run (scenario runner, 5 files base vs fix identical); two-player gate and PR slot open; PROOF incomplete; mutants UNVERIFIED on r4 bytes"
evidence: "scenario-run base vs fix, gate-pvp-r4 42e30a772; tools/preflight-local.sh"
verified: U
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
  - "docs/upstream/bodies/pvp-death-penalty-body.md"
  - "docs/research/pr-pvp-death-penalty-verifier-r3.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 fixes 1-5 and 7 applied to body and pack; fork r4 pushed private
- [x] #2 fix 6 recorded (run or left open with the load reason)
<!-- AC:END -->
