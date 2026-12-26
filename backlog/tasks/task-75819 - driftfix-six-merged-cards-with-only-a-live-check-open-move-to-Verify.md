---
id: TASK-75819
title: 'driftfix: six merged cards with only a live check open move to Verify'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-25T20:45:00Z'
labels:
  - docs
  - chore
dependencies: []
priority: low
ordinal: 69384000
card: "driftfix"
no_milestone: "board hygiene"
branch: agent/driftfix
lane: next
verified: U
result: "merged, board hygiene only: TASK-75793, 75218, 75784, 75760, 75768, 75379 moved Proposed to Verify (not verified live; no code)"
evidence: "python3 -I tools/backlog/drift.py; commits 0c6366a38e 8b39713730 a2204904f8 f2a4046593 416fc622df aedaac55cc on origin/main; tools/preflight-local.sh"
owns:
  - "backlog/tasks"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: drift report D listed merged cards with only a live check open. Done when: the six cards sit in Verify.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 six cards moved to Verify with commit evidence
<!-- AC:END -->
