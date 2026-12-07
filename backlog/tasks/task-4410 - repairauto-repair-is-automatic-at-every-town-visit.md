---
id: TASK-4410
title: 'repairauto: repair is automatic at every town visit (default mode always)'
status: In Progress
assignee:
  - credit-runner
created_date: '2026-12-06T20:00:00Z'
updated_date: '2026-12-06T20:00:00Z'
labels:
  - bot
  - bug
dependencies: []
priority: high
ordinal: 744100
card: "repairauto"
no_milestone: "owner decision 2026-12-06 after the earned Paladin run defence collapse"
branch: agent/repairauto
lane: next
verified: U
allow-adr: true
owns:
  - "internal/repair/"
  - "internal/decide/policy_chores.json"
  - "internal/watch/repairapi_test.go"
  - "data/unlocks/ladder.json"
  - "docs/repair.md"
  - "docs/decisions.md"
evidence: ""
result: ""
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: owner popup 2026-12-06 "Always automatic" supersedes the 2026-11-09 player-gated repair; the earned Paladin run never repaired (76 visits, defence 58 to 5). Done when: the default repair mode is always, manual stays a free option, repair_always is retired from the ladder, tests on two classes pass, decisions.md Current truth says so.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 default mode always; manual does not repair on its own (Paladin and Sorceress tests)
- [ ] #2 gold-short visit skips without blocking; old saves with repair_always still load
- [ ] #3 docs/decisions.md Current truth and docs/repair.md updated
<!-- AC:END -->
