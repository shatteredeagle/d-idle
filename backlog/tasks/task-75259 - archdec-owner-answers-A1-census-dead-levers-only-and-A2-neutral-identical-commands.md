---
id: TASK-75259
title: 'archdec: owner answers A1 (census = dead levers only) and A2 (neutral = identical commands)'
status: Done
assignee:
  - credit-runner
created_date: '2026-12-21T03:43:00Z'
labels:
  - docs
  - chore
  - lane-ops
dependencies: []
priority: medium
ordinal: 69146000
card: "archdec"
no_milestone: "architecture review decisions"
branch: agent/board-1220p
lane: next
verified: U
evidence: "owner popup answers 2026-12-20; line appended to docs/decisions.md in this branch"
result: "DECIDED (owner 2026-12-20): A1 dead levers only; A2 neutral = identical commands."
allow-adr: true
owns:
  - "docs/decisions.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner 2026-12-20 (popup, on the coordinator recommendations, architecture review R3): A1 the lever census lists dead (never read), never-varying and duplicate knobs only; A2 a refactor stage is neutral if the bot sends the same game commands in the same order on a replay (the journal may differ). Done when: the decisions.md line exists.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/decisions.md carries the one-line entry (owner 2026-12-20)
<!-- AC:END -->
