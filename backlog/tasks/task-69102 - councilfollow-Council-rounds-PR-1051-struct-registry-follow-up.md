---
id: TASK-69102
title: 'councilfollow: Council rounds PR 1051 struct-registry follow-up'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T23:54:00Z'
updated_date: '2026-12-15T21:11:00Z'
labels:
  - d2d
  - upstream-pr
  - lane-lab
milestone: m-18
dependencies: []
priority: medium
ordinal: 68501000
card: "councilfollow"
branch: agent/councilfollow
lane: next
verified: offline
evidence: "merged via queue #3016 (commit 9011c60, 2026-12-12); not verified live. Closed 2026-12-20 (backlog cleanup verify6): decomp/upstream doc with the oracle or emulator run recorded in result; the PR outcome is tracked on the upstream card, not here"
owns:
  - "docs/probes/council-follow-up-2026-12-11.md"
exclusive: []
contracts: []
result: "Follow-up c0b6cfefd pushed to didle/council-rounds-pr5; 211 oracle rows byte-identical, test_council_rounds 211/0, pr_guard 0 FAIL; PR comment posted. Not verified live (no game). Closed Done 2026-12-20 (verify6): verified offline, needs no further live check."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: CodeRabbit nitpick on upstream PR 1051 (bare offsets in the Council oracle). Done when: structs registered, expect rows byte-identical, follow-up pushed and commented.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Oracle expect rows byte-identical before and after
- [x] #2 test_council_rounds 211 rows 0 mismatches, pr_guard 0 FAIL on the new tip
- [x] #3 Follow-up commit pushed to the fork branch and PR comment posted
<!-- AC:END -->
