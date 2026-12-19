---
id: TASK-75137
title: 'dxhashfirsta: the journal requires the engine hash when the engine has it'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T18:11:00Z'
labels:
  - bot
  - chore
  - lane-core
milestone: m-8
dependencies:
  - TASK-75136
priority: medium
ordinal: 69064000
card: "dxhashfirsta"
branch: agent/dxhashfirsta
lane: next
verified: U
owns:
  - "internal/d2dctl/journal.go"
  - "internal/d2dctl/journal_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Plan item 17 (first half; split by lane, the coordinator may merge), 3 h with its twin. Depends on dxlabcut (and the journalloud card, which owns the same journal.go: sequence them). Off-switch: the optionalVerb entry. Full text: docs/research/devctl-exit-cards-2026-12-19.md (position in docs/research/devctl-exit-plan-2026-12-19.md section 5.1). Records tagged V, S or U.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 when caps lists the hash capability at journal open, a missing or err reply to hash writes a 'C <tick> skipped:hash' record (not a silent drop)
- [ ] #2 without the capability the behaviour is today's (optional verb); test for both
<!-- AC:END -->
