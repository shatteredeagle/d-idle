---
id: TASK-76005
title: 'playcapunlock: design the unlock rows that raise the play-time cap (rungs undecided)'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-27T20:53:00Z'
labels:
  - docs
  - research
  - lane-bot
milestone: m-22
dependencies: []
priority: medium
ordinal: 69448000
card: "playcapunlock"
branch: agent/playcapunlock
lane: next
verified: U
partial: true
result: "card only, nothing built; not verified live"
partial_reason: "card only; the design doc is the next step, started after playcap30 merges"
owns:
  - "docs/design/playcap-unlock-rows-2026-12-27.md"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Audit: raising the cap by unlocks is NOT in code (U; docs/playcap.md lists it as not built). Design only: the unlock row shape (data/unlocks, auto_* ids, features.json), where internal/playcap.Minutes reads the raised value, per-hero vs account. Rungs and amounts stay UNDECIDED: the parked unlock ladder, owner decides. No code. Depends on playcap30 (TASK-76004).
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 design doc with row shape and wiring points, rungs marked owner decision
<!-- AC:END -->
