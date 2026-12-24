---
id: TASK-75130
title: 'fkverbfiles: fork verbs live in fork-only files'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-19T18:10:00Z'
labels:
  - d2d
  - d2d-measure
  - lane-lab
milestone: m-8
dependencies:
  - TASK-75128
priority: medium
ordinal: 69057000
card: "fkverbfiles"
branch: agent/fkverbfiles
lane: next
verified: U
partial: true
partial_reason: 'AC2 dxwirelive not run on the commit; verb ctest 19/19 passed'
result: 'partial: verbs moved to fork-only files, one registration call per family, hunks in upstream files 209 to 185 (apps/d2d 85 to 61); ctest 19/19 in the fork build; dxwirelive not run (AC2 open); verified in emulator ctest, not live'
evidence: "docs/probes/dx-fkverbfiles.md; git ls-remote showed b4e94518a on dx-verbfiles; ctest logs build-verbfiles.ctest*.log; merge ca6cdb156a of agent/fkverbfiles on origin/main; moved to Verify by groomapply1224 (TASK-75744, 2026-12-24), live check open"
controls: TODO
live_check: "dxwirelive passes and the fork verb tests pass, wire unchanged (box #2 of the card)"
owns:
  - "docs/probes/dx-fkverbfiles.md"
exclusive:
  - "fork-branch:dx-verbfiles"
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 13, NOW, 6 h. FORK WORK (see fkline): record only in this repo. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 every verb the fork adds is defined in a file upstream does not have, registered through one call per family; the record gives before and after the number of hunks the fork carries in upstream-owned files (git diff --stat against the merge base, counted by script)
- [ ] #2 wire unchanged: dxwirelive passes, fork verb tests pass; no behaviour change
- [x] #3 same-day push to the fork's private remote; commit cited only after git ls-remote
<!-- AC:END -->
