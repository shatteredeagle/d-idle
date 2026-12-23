---
id: TASK-75583
title: 'verifyl1: independent verifier for upstream ladder PR1 (determinism tests)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-23T16:17:00Z'
updated_date: '2026-12-23T18:55:00Z'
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
result: "verifier verdict GO WITH FIXES for ladder1 PR1 (3 wording fixes: Why overstates, CI limit, coarse-clock blind spot); 9 new mutants, control split, overlap, 20/20 runs; V on the worker host, not verified live (no game)"
evidence: "docs/upstream/verifier-ladder1-2026-12-23.md"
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
- [x] #1 control seed, overlap, pipes and exit codes attacked with own runs
- [x] #2 at least two new mutant classes run and reported
- [x] #3 Windows _popen quoting read, 20-run flakiness check
- [x] #4 verdict GO / GO WITH FIXES / NO-GO with numbered findings in the report
<!-- AC:END -->
