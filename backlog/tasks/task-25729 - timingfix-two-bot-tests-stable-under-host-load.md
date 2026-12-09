---
id: TASK-25729
title: 'timingfix: two bot tests stable under host load'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-09T06:05:00Z'
labels:
  - bot
  - chore
milestone: m-21
dependencies: []
priority: medium
ordinal: 25613000
card: "timingfix"
branch: agent/timingfix
lane: next
verified: U
result: "Both tests fixed (test-only): refused test polls the world itself in town on a frozen clock, pause test requests the pause before Start. count=50 and -race count=20 pass at nice 19 under load 40; not verified live (not needed)."
owns:
  - "internal/bot/outcome_test.go"
  - "internal/bot/playerpause_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Both raced the step guard / loop start and napped in real time.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 TestRefusedHandledOnceNoStrike and TestPlayerPauseInTownStopsAtOnce pass count=50 and -race count=20 on a loaded host
<!-- AC:END -->
