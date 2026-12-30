---
id: TASK-76190
title: 'scenrunext: scenario runner JSONPath filter, falls-over-range assertion, senses tier 3 pre'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-30T14:30:00Z'
labels:
  - bot
  - feature
  - lane-lab
dependencies: []
priority: medium
ordinal: 69532000
card: "scenrunext"
serves: "infra"
no_milestone: "scenario runner epic TASK-74968"
branch: agent/board-1230a
lane: next
verified: U
partial: true
partial_reason: "card only, not started"
result: 'not started: card only'
owns:
  - "internal/scenario/"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Asked by lane-bot 2026-12-30: TASK-186 live check (docs/live-checks.md line 24) cannot be written as a scenario row until the runner expresses these three things. Done when a TASK-186 row runs.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 units[target=true].lifePct style filter in scenario asserts
- [ ] #2 cross-poll assertion: value falls over a range of api_reply indices
- [ ] #3 scenario pre can open senses tier 3 and seed the Codex
<!-- AC:END -->
