---
id: TASK-1250
title: 'boardfix2: In Progress means active, 3-day rule, duplicate-key check'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-11-29T17:29:00Z'
labels:
  - ops
  - chore
dependencies: []
priority: medium
ordinal: 590000
card: "boardfix2"
branch: agent/boardfix2
lane: next
ship: on
evidence: backlog board In Progress column holds only cards with an unmerged branch commit in 3 days or an open queue entry; tools/backlog tests
owns:
  - "tools/backlog/"
  - "docs/backlog-howto.md"
  - "docs/probes/backlog-inprogress-2026-11-29.md"
  - "backlog/tasks/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M

Why: backlog board should show only what is in progress. Done when the rule is code, the cards follow it and the howto says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 reap_stale.py and drift E use the 3-day rule; partially merged goes to To Do, else Deferred (tests)
- [ ] #2 check.py fails on a duplicate frontmatter key; task-393 repaired (test)
- [ ] #3 the 31 In Progress cards triaged with evidence in docs/probes/backlog-inprogress-2026-11-29.md
<!-- AC:END -->
