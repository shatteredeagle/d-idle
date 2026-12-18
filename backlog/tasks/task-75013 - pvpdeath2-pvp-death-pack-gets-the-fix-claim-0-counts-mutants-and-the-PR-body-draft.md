---
id: TASK-75013
title: >-
  pvpdeath2: pvp-death pack gets the fix, claim-0 counts, mutants and the PR
  body draft
status: Done
assignee:
  - credit-runner
created_date: '2026-12-18T01:40:00Z'
updated_date: '2026-12-18T01:51:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 68993000
card: "pvpdeath2"
no_milestone: "decomp standing mode, owner decision 2026-12-17"
branch: agent/pvpdeath2
lane: now
verified: U
result: "pvp-death pack updated from the phase-2 V runs: claim 0 for killer kinds 0..4 on seeds 1 and 7, parent 70,172 for kinds 2..4, six mutants abort the pins, pr_guard 0/0; presubmit, ctest, verifier and the two-player gate still open; PROOF incomplete"
evidence: "fork branch fid/pvp-death-exp-r2 ed5db0bad (private remote); emulator compare per killer kind; tools/preflight-local.sh"
owns:
  - "docs/research/pr-pvp-death-penalty-evidence-pack.md"
  - "docs/upstream/bodies/pvp-death-penalty-body.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: pvpdeath phase 2 (paused for load until the Andariel runs end). Done when: docs on the branch; nothing posted.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 pack records fork branch fid/pvp-death-exp-r2 (ed5db0bad, stacked on #1143's tip), the claim-0 counts for killer kinds 0..4 on seeds 1 and 7, the parent counts, the mutants table, pr_guard, and what is deferred (presubmit, ctest, verifier, two-player gate, rebase after #1143 merges)
- [x] #2 PR body draft in docs/upstream/bodies/pvp-death-penalty-body.md with Limits and the presubmit placeholder marked; PROOF stays incomplete
<!-- AC:END -->
