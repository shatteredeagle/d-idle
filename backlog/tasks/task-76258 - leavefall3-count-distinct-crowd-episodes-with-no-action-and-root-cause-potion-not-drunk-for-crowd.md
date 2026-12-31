---
id: TASK-76258
title: 'leavefall3: count distinct crowd episodes with no action, and root-cause potion-not-drunk-for-crowd'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-31T22:32:00Z'
labels:
  - bot
  - bot-fix
  - lane-hero
dependencies: []
priority: medium
ordinal: 69552000
card: "leavefall3"
serves: "player:the hero acts on a leave verdict instead of repeating it"
no_milestone: "fabletrack TASK-75278 gate 2 stays open after leavefall2 (log throttle only)"
branch: agent/leavefall3
lane: next
verify: live
verified: U
result: "merged, not verified live: leave-episode counter (one line per crowd episode) and drink-first below the drink line in crowdDecide; lab read on a sorc-b group is the live check"
evidence: "go test (on the worker host) -p 1 ./internal/combat ok; docs/leavefall3.md"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "lab read on a sorc-b group: distinct crowd episodes with no action per vh at least 80 percent below the old pin, and potion-not-drunk-for-crowd lines per vh back near 2.4 to 4.6"
started: 2026-12-31
owns:
  - "internal/combat/safety.go"
  - "internal/combat/crowd.go"
  - "internal/combat/leavefalllog_test.go"
  - "docs/leavefall3.md"
exclusive: []
contracts: []
updated_date: '2026-12-31 23:18'
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Owner/coordinator decision 2026-12-31: leavefall2 (TASK-76233, a43affb472 then d6715083a0) only throttled the to=none log line and did NOT pass gate 2. Read the leavefall2 result and ~/.cache/tick/lab-fabletrack-read.md. Fabletrack gate 2 stays open until a real lab read passes. fighter.go is a busy file: keep at most one open branch on it.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 The gate counter is distinct crowd episodes with no action (one per episode, not raw leave-fall lines); a log or read tool emits it
- [x] #2 potion-not-drunk-for-crowd lines (11-22 vs 2.4-4.6 per vh) get a root cause and a fix or a written reason
- [x] #3 Two-build test (Sorceress plus one other class); no class check in Go
- [ ] #4 Live check: lab read on a sorc-b group: distinct crowd episodes with no action per vh at least 80 percent below the old pin, and potion-not-drunk-for-crowd lines per vh back near 2.4 to 4.6 (live check)
<!-- AC:END -->
