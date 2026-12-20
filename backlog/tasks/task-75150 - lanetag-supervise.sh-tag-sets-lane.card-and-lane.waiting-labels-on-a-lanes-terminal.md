---
id: TASK-75150
title: >-
  lanetag: supervise.sh tag sets lane.card and lane.waiting labels on a lane's
  terminal
status: Done
assignee:
  - credit-runner
created_date: '2026-12-19T19:06:00Z'
updated_date: '2026-12-20T05:42:00Z'
labels:
  - ops
  - feature
  - lane-ops
milestone: m-23
dependencies: []
priority: high
ordinal: 69074000
card: "lanetag"
branch: agent/lanetag
lane: next
verified: U
result: "supervise.sh tag implemented; offline test with stub hc passes; not run against the real app (a live hc label on a lane terminal is still to check)"
evidence: "bash tools/lanes/supervise_test.sh -> supervise_test: ok; bash -n clean"
partial: true
partial_reason: "offline verified only; one live hc label on a real lane terminal is still to check"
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
- [x] #1 supervise.sh tag <lane> card=<id> waiting=<text> sets labels lane.card and lane.waiting on the lane's terminal with hc label; waiting=- clears it
- [x] #2 tag refuses an unknown lane and a lane with no live terminal, and has a --dry-run that prints the hc label calls
- [x] #3 supervise_test.sh covers set, clear, unknown lane and no terminal with a stub hc; docs/process/lane-supervisor.md documents the two labels and who sets them (the lane lead)
<!-- AC:END -->
