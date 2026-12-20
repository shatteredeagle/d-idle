---
id: TASK-75150
title: 'lanetag: supervise.sh tag sets lane.card and lane.waiting labels on a lane''s terminal'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-19T19:06:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 69074000
card: "lanetag"
branch: agent/board-1219f
lane: next
verified: U
result: "filed, not started; nothing verified live"
partial: true
partial_reason: "filed by the board batch; the work happens on its own branch"
owns:
  - "tools/lanes/supervise.sh"
  - "tools/lanes/supervise_test.sh"
  - "docs/process/lane-supervisor.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Why: the owner's d.idle column and sidebar can show each lane's card and what it waits on from terminal labels (read from every window), but nothing sets them. Done when a lane lead can run one command and the labels show on the lane row. Not in this card: the mod that draws them (a separate repo).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 supervise.sh tag <lane> card=<id> waiting=<text> sets labels lane.card and lane.waiting on the lane's terminal with hc label; waiting=- clears it
- [ ] #2 tag refuses an unknown lane and a lane with no live terminal, and has a --dry-run that prints the hc label calls
- [ ] #3 supervise_test.sh covers set, clear, unknown lane and no terminal with a stub hc; docs/process/lane-supervisor.md documents the two labels and who sets them (the lane lead)
<!-- AC:END -->
