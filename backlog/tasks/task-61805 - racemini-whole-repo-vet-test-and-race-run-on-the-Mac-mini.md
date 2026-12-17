---
id: TASK-61805
title: 'racemini: whole-repo vet, test and race run on the Mac mini'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-11T16:30:00Z'
labels:
  - docs
  - probe
  - lane-lab
dependencies: []
priority: medium
ordinal: 59505000
card: "racemini"
no_milestone: "one-off verification"
branch: agent/racemini
lane: next
verified: U
controls: TODO
owns:
  - "docs/probes/main-race-mini-2026-12-11.md"
exclusive: []
contracts: []
result: "Run on the Mac mini at a4f4b739: no data race; vet and tests fail only on linux-only code (platform); pacing test flaky under load. Not verified live. docs/probes/main-race-mini-2026-12-11.md"
evidence: "merged to main, merge commit fbd2cc1a1 (board-close sweep 2026-12-17: status from the card and git, no new run)"
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: TODO. Done when: TODO.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 vet, test and race results recorded with sha
<!-- AC:END -->
