---
id: TASK-75340
title: 'pvpdeath3: pvp-death pack on upstream main (r3), presubmit and ctest'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-22T02:29:00Z'
updated_date: '2026-12-22T04:18:00Z'
labels:
  - docs
  - upstream-pr
  - lane-decomp
milestone: m-18
dependencies: []
priority: medium
ordinal: 69206000
card: "pvpdeath3"
branch: agent/pvpdeath3
lane: next
verified: U
result: "pack and body updated for fork branch fid/pvp-death-exp-r3 on upstream main: claim 0 for kinds 0..4 on seeds 1 and 7, parent 70,172 for kinds 2..4, pr_guard 0/0, presubmit 1 FAIL baseline, ctest passes; verifier and two-player gate open; PROOF incomplete"
evidence: "emulator compare; presubmit --quick; ctest -R test_death_penalty; tools/preflight-local.sh"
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
- [x] #1 pack records fork branch fid/pvp-death-exp-r3 (rebased on upstream main), counts, presubmit and ctest lines
- [x] #2 body PRESUBMIT_PLACEHOLDER filled
<!-- AC:END -->
