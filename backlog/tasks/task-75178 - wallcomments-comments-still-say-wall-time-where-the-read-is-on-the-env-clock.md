---
id: TASK-75178
title: 'wallcomments: comments still say wall time where the read is on the env clock'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-20T16:29:00Z'
labels:
  - bot
  - chore
  - lane-bot
milestone: m-14
dependencies: []
priority: low
ordinal: 69096000
card: "wallcomments"
branch: agent/board-1220b
lane: later
verified: U
partial: true
partial_reason: "card filed, work not started (board batch only adds the card)"
result: "not started: card only"
owns:
  - "internal/d2denv/env.go"
  - "internal/d2denv/linkguard.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Review F5: tipMaxAge, LinkWait/LinkIdle and the link-guard reads are on the env clock on main, only comments say wall time. Comment-only change, no behaviour. (tooltips.go is core: put its comment fix in the report as a patch.)
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 Comments match the code; go vet and the package tests pass
<!-- AC:END -->
