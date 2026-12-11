---
id: TASK-45400
title: 'parkfind: park findings, hint truncation and chores while parked'
status: In Progress
assignee:
  - live-agent
created_date: '2026-12-10T23:00:00Z'
labels:
  - bot
  - probe
dependencies: []
priority: medium
ordinal: 45400000
card: "parkfind"
no_milestone: "owner request 2026-12-10, one-off research"
branch: agent/parkfind
lane: next
verified: U
controls: none (docs only)
owns:
  - "docs/research/park-findings-2026-12-10.md"
exclusive: []
result: "Docs only, not run live. Hint cut: 29 of 31 quest hints exceed 120, titles survive, tap instruction cut for about 8; chores while parked: ambiguous, owner decision on queued vault errands (fix at goal.go:763)."
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Answer the two parksynth findings from code and ADR 0036.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 Hint truncation analysed over all quests
- [x] #2 Chores-while-parked verdict with file:line
<!-- AC:END -->
