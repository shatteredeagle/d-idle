---
id: TASK-75583
title: 'verifyl1: independent verifier for upstream ladder PR1 (determinism tests)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T16:17:00Z'
labels:
  - docs
  - upstream-pr
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69307000
card: "verifyl1"
no_milestone: "decomp lane card"
branch: agent/verifyl1
lane: next
verified: U
owns:
  - "docs/upstream/verifier-ladder1-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: contract upstream-pr requires an independent verifier before a go. Done when: report committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 control seed, overlap, pipes and exit codes attacked with own runs
- [ ] #2 at least two new mutant classes run and reported
- [ ] #3 Windows _popen quoting read, 20-run flakiness check
- [ ] #4 verdict GO / GO WITH FIXES / NO-GO with numbered findings in the report
<!-- AC:END -->
