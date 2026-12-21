---
id: TASK-75255
title: 'g1rule: G1 counts earned kills on the current engine only, one attempt per code version'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T02:07:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: high
ordinal: 69135000
card: "g1rule"
no_milestone: "owner decision card, no initiative"
branch: agent/board-1220m
lane: next
verified: U
evidence: "owner approval in chat 2026-12-20; line appended to docs/decisions.md in this branch"
result: "DECIDED (owner 2026-12-20, chat). G1 = earned kills on the current engine, one attempt per code version; line added to docs/decisions.md in this branch."
allow-adr: true
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the 29 earned Andariel kills (27 Paladin) span all code versions; G1 records show 1; E7 found 10 earned Paladin runs before arm F killed 1 of 10. Owner approved 2026-12-20 (chat, on the coordinator recommendation): G1 = earned Andariel kills on the current shipping engine, one attempt per code version, runner-judged (testing rule 2026-12-04); older kills are mechanics evidence only. Done when: the decisions.md line exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md carries the one-line entry (owner 2026-12-20)
<!-- AC:END -->
