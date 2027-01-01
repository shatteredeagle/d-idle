---
id: TASK-76073
title: 'autopayerwire: cmd/d2bot sets ServeOptions.AutomationPayer so POST /api/automation/buy stops answering 503'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-28T16:28:00Z'
labels:
  - bot
  - feature
  - lane-bot
dependencies: []
priority: medium
ordinal: 69475000
card: "autopayerwire"
serves: "player:buy an unlock tree node"
no_milestone: "follow-up of unlocktreeapi (TASK-76041)"
branch: agent/autopayerwire
lane: next
verify: live
verified: U
result: "not started: card only"
partial: true
partial_reason: "worker card created, job not finished: non-live boxes open until finish.py runs; the live check stays open after merge"
live_check: "POST /api/automation/buy on a running bot answers 200/402/409, not 503"
started: 2026-12-28
owns:
  - "cmd/d2bot/ladder.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Card unlocktreeapi (queued #4571) adds ServeOptions.AutomationPayer in internal/watch/serve.go and POST /api/automation/buy; until cmd/d2bot sets it every buy answers 503. Same pattern as funwire.go cfg.Spend. Start after unlocktreeapi is on main. Done when go build ./cmd/d2bot and go vet pass.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 ServeOptions in cmd/d2bot/ladder.go sets AutomationPayer with a nil-safe wrapper over activeBuyPayer.Load() (a nil pointer must return a nil interface); build and vet prove it
- [ ] #2 Live check: POST /api/automation/buy on a running bot answers 200/402/409, not 503 (live check)
<!-- AC:END -->
