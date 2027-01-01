---
id: TASK-76286
title: 'verifyby: verify_by and proof keys, WARN stage'
status: Done
assignee:
  - credit-runner
created_date: '2027-01-01T17:47:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69561000
card: "verifyby"
serves: "infra"
no_milestone: "owner verification protocol"
branch: agent/verifyby
lane: next
verified: offline
result: "stage 1 done: protocol doc, verify_by/proof keys, new_task --verify-by, WARN in check.py and cardstate; tooling only, tests green, not verified live (n/a)"
evidence: "python3 -I tools/backlog/test_check.py, test_new_task.py, test_cardstate.py, test_finish.py OK"
owns:
  - "tools/backlog"
  - "docs/process"
  - "docs/backlog-howto.md"
exclusive: []
contracts: []
updated_date: '2027-01-01 18:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner verification protocol stage 1: doc, optional verify_by and proof keys, WARN for Verify and play-path cards without verify_by. No existing card is tagged here.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/process/verify-methods.md records the protocol and the five owner decisions
- [x] #2 check.py and new_task.py accept verify_by and proof; unknown values fail; missing verify_by on Verify or play-path cards WARNs
- [x] #3 tests for valid, missing, unknown and two values
<!-- AC:END -->
