---
id: TASK-1250
title: 'boardfix2: In Progress means active, 3-day rule, duplicate-key check'
status: Done
assignee:
  - credit-runner
created_date: '2026-11-29T17:29:00Z'
updated_date: '2026-11-29T17:43:00Z'
labels:
  - ops
  - chore
milestone: m-10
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
result: "Not verified live (offline tools). 3-day rule in drift E and reap_stale (To Do for partially merged, else Deferred); check.py fails duplicate frontmatter keys, task-393 repaired; 31 In Progress cards triaged: 1 Done, 26 To Do, 2 Deferred (plus TASK-28 earlier), demo-sorc-scen stays. Table in docs/probes/backlog-inprogress-2026-11-29.md. No build-specific part."
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Size: M

Size: M

Why: backlog board should show only what is in progress. Done when the rule is code, the cards follow it and the howto says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 reap_stale.py and drift E use the 3-day rule; partially merged goes to To Do, else Deferred (tests)
- [x] #2 check.py fails on a duplicate frontmatter key; task-393 repaired (test)
- [x] #3 the 31 In Progress cards triaged with evidence in docs/probes/backlog-inprogress-2026-11-29.md
<!-- AC:END -->
