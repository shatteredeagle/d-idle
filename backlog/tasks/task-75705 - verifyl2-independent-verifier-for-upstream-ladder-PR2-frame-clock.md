---
id: TASK-75705
title: 'verifyl2: independent verifier for upstream ladder PR2 (frame clock)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-23T17:39:00Z'
labels:
  - docs
  - readonly
  - lane-decomp
dependencies: []
priority: medium
ordinal: 69343000
card: "verifyl2"
no_milestone: "decomp lane card"
branch: agent/verifyl2
lane: next
verified: U
result: "in progress"
evidence: "docs/upstream/verifier-ladder2-2026-12-23.md"
owns:
  - "docs/upstream/verifier-ladder2-2026-12-23.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: contract upstream-pr requires an independent verifier before a go. Done when: report committed.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 default path vs old expression attacked with own runs (incl. a default-path end-to-end)
- [ ] #2 stepping read against the real loop; d2d end-to-end re-run with dummy audio
- [ ] #3 at least three new mutant classes run and reported
- [ ] #4 blast radius, pr_guard and clang-tidy claims re-checked
- [ ] #5 verdict GO / GO WITH FIXES / NO-GO with numbered findings in the report
<!-- AC:END -->
