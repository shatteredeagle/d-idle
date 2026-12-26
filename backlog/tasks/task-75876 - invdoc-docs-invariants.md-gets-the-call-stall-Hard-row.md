---
id: TASK-75876
title: 'invdoc: docs/invariants.md gets the call-stall Hard row'
status: Verify
assignee:
  - credit-runner
created_date: '2026-12-26T04:45:00Z'
updated_date: '2026-12-26T06:24:00Z'
labels:
  - docs
  - chore
  - lane-bot
dependencies: []
priority: low
ordinal: 69401000
card: "invdoc"
no_milestone: "follows invwatch 75872"
branch: agent/invdoc
lane: next
verify: live
verified: offline
result: "docs/invariants.md: call-stall row added after build-drift and named in the Hard counters list, matching invwatch 75872 (Secs 600, one hit per gap). Docs only, no live check."
live_check: "none: docs only; the row text matches the code of invwatch (internal/bot/invariants.go call-stall)"
started: 2026-12-25
owns:
  - "docs/invariants.md"
exclusive: []
contracts: []
evidence: git diff docs/invariants.md; row text read against internal/bot/invariants.go of agent/invwall b5c0c62bf5
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Coordinator 2026-12-25: the invwatch worker could not edit docs/invariants.md (outside its owns). Add the call-stall row after build-drift and add it to the Hard counters list. Docs only.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [x] #1 docs/invariants.md has a call-stall row in the table and the Hard counters list names it, matching the Hard row of invwatch 75872 (Secs 600, once per gap)
- [ ] #2 Live check: none: docs only; the row text matches the code of invwatch (internal/bot/invariants.go call-stall) (live check)
<!-- AC:END -->
