---
id: TASK-75076
title: 'corpseolder: reset for the dressed body after a second death'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-18T16:41:00Z'
labels:
  - bot
  - bot-fix
  - lane-bot
milestone: m-21
dependencies:
  - TASK-75075
priority: low
ordinal: 69024000
card: "corpseolder"
branch: agent/corpseolder
lane: next
verified: U
owns:
  - "internal/bot/death.go"
  - "internal/bot/death_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
From docs/probes/fable-review-fbrecover-2026-12-18.md (review D) and review E (fblab); owner answer 2026-12-18: coordinator picks. Finding F5 (V): after a second death the gear stays in the field (7 cases per three runs, death.go:527). Acceptance: a naked hero whose newest body is empty and whose death log holds a younger-than-limit unretrieved body with gear resets for it; two-class test; no reset when no such body exists. Same file as corpseorder: land after it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 reset for the dressed older body, two-class test
<!-- AC:END -->
