---
id: TASK-69117
title: 'apisse: SSE topics on change and engine state field'
status: Proposed
assignee:
  - credit-runner
created_date: '2026-12-12T00:22:00Z'
labels:
  - watch
  - feature
dependencies:
  - TASK-69109
priority: medium
ordinal: 68711000
card: "apisse"
no_milestone: "owner decided Flutter 2026-12-10; native app UI week one, parallel to release work"
branch: agent/apisse
lane: next
verified: U
owns:
  - "internal/watch/http_view.go"
  - "internal/watch/charactersapi.go"
  - "internal/watch/http_view_test.go"
exclusive: []
contracts: []
---

## Description

<!-- SECTION:DESCRIPTION:BEGIN -->
Week-one card 9 of 10 (A3 and A10 of the API gaps doc). Go only, the small box. Additive.
<!-- SECTION:DESCRIPTION:END -->

## Acceptance Criteria
<!-- AC:BEGIN -->
- [ ] #1 event change gains optional topics (hero, glance, quests, vault, orders, alerts); seq unchanged; glance bumped when needs[] changes; transcript test; old clients ignore it
- [ ] #2 optional engine block {restarting, reason, since} on /api/characters and /api/config during a switch or create; absent when running
- [ ] #3 go test ./internal/watch -p 1 passes; result states ship-digest effect
<!-- AC:END -->
